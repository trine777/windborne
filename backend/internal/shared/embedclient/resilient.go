package embedclient

import (
	"container/list"
	"context"
	"crypto/sha256"
	"errors"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// ErrBreakerOpen is returned without touching the upstream while the
// circuit is open. Callers already own the degradation posture (§9.3:
// every embed error downgrades retrieval to pure FTS), so an open
// breaker simply makes that fallback instantaneous instead of waiting
// out a timeout on every query.
var ErrBreakerOpen = errors.New("embedding circuit breaker open")

// Breaker states (embed_breaker_state gauge values).
const (
	breakerClosed   = 0
	breakerOpen     = 1
	breakerHalfOpen = 2
)

// ResilientOpts tunes the Resilient decorator; zero values pick the
// defaults noted on each field.
type ResilientOpts struct {
	// FailureThreshold trips the breaker after N consecutive failures
	// (default 3 -- mirrors the keypool cooldown-removal pattern).
	FailureThreshold int
	// Cooldown is how long the breaker stays open before one half-open
	// probe is allowed through (default 30s).
	Cooldown time.Duration
	// CacheSize is the LRU capacity for single-text query vectors
	// (default 1024; ~4MB at 1024 float32 dims). 0 keeps the default;
	// negative disables caching.
	CacheSize int
	// CacheMaxTextBytes caps cacheable text length (default 8192) so
	// ingest-sized payloads never enter the cache.
	CacheMaxTextBytes int
	// Now is a test hook (default time.Now).
	Now func() time.Time
}

// Resilient wraps a Client with a consecutive-failure circuit breaker
// and a query-vector LRU cache (robustness review 2026-06-12):
//
//   - breaker: N consecutive failures open the circuit; while open every
//     call fast-fails with ErrBreakerOpen (no network wait), after the
//     cooldown a single probe is let through (half-open) and its result
//     closes or re-opens the circuit;
//   - cache: embeddings are deterministic per (model, text), so exact
//     single-text requests (the retrieval query path; wind's
//     material_query strings are highly templated) are served from an
//     in-process LRU keyed by sha256(model|text). The cache sits in
//     front of the breaker, so cached queries keep their semantic
//     channel even while the breaker is open. Multi-text (ingest-side)
//     requests bypass the cache. A PG-persistent layer was evaluated
//     and skipped: single-instance deployment, ~100ms recompute cost,
//     and a write per miss are a bad trade -- revisit if the stack goes
//     multi-instance (T2) or measured hit rates justify it.
//
// Concurrency: a single mutex guards breaker state + LRU; no
// singleflight (duplicate concurrent misses may embed twice -- harmless
// and rare at this QPS).
type Resilient struct {
	inner Client
	opts  ResilientOpts

	mu       sync.Mutex
	fails    int
	state    int
	openedAt time.Time
	probing  bool
	lru      *lruCache

	requests     *prometheus.CounterVec
	breakerState prometheus.Gauge
	cacheHits    prometheus.Counter
	cacheMisses  prometheus.Counter
}

func NewResilient(inner Client, opts ResilientOpts) *Resilient {
	if opts.FailureThreshold <= 0 {
		opts.FailureThreshold = 3
	}
	if opts.Cooldown <= 0 {
		opts.Cooldown = 30 * time.Second
	}
	if opts.CacheSize == 0 {
		opts.CacheSize = 1024
	}
	if opts.CacheMaxTextBytes <= 0 {
		opts.CacheMaxTextBytes = 8192
	}
	if opts.Now == nil {
		opts.Now = time.Now
	}
	r := &Resilient{
		inner: inner,
		opts:  opts,
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{
			Name: "embed_requests_total",
			Help: "Embed calls by outcome (ok|error|breaker_open|cache_hit).",
		}, []string{"outcome"}),
		breakerState: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "embed_breaker_state",
			Help: "Embedding circuit breaker state (0 closed, 1 open, 2 half-open).",
		}),
		cacheHits: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "embed_cache_hits_total", Help: "Query-vector cache hits.",
		}),
		cacheMisses: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "embed_cache_misses_total", Help: "Query-vector cache misses.",
		}),
	}
	if opts.CacheSize > 0 {
		r.lru = newLRUCache(opts.CacheSize)
	}
	return r
}

// Collectors exposes the decorator's metrics for registry registration.
func (r *Resilient) Collectors() []prometheus.Collector {
	return []prometheus.Collector{r.requests, r.breakerState, r.cacheHits, r.cacheMisses}
}

func (r *Resilient) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	var key [32]byte
	cacheable := r.lru != nil && len(texts) == 1 && len(texts[0]) <= r.opts.CacheMaxTextBytes
	if cacheable {
		key = cacheKey(r.inner, texts[0])
		r.mu.Lock()
		vec, ok := r.lru.get(key)
		r.mu.Unlock()
		if ok {
			r.cacheHits.Inc()
			r.requests.WithLabelValues("cache_hit").Inc()
			return [][]float32{vec}, nil
		}
		r.cacheMisses.Inc()
	}

	if err := r.admit(); err != nil {
		r.requests.WithLabelValues("breaker_open").Inc()
		return nil, err
	}

	vecs, err := r.inner.Embed(ctx, texts)
	r.settle(err)
	if err != nil {
		r.requests.WithLabelValues("error").Inc()
		return nil, err
	}
	r.requests.WithLabelValues("ok").Inc()
	if cacheable && len(vecs) == 1 {
		r.mu.Lock()
		r.lru.put(key, vecs[0])
		r.mu.Unlock()
	}
	return vecs, nil
}

// admit gates one call through the breaker; ErrBreakerOpen = fast-fail.
func (r *Resilient) admit() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	switch r.state {
	case breakerClosed:
		return nil
	case breakerOpen:
		if r.opts.Now().Sub(r.openedAt) < r.opts.Cooldown {
			return ErrBreakerOpen
		}
		// Cooldown elapsed: this caller becomes the half-open probe.
		r.state = breakerHalfOpen
		r.probing = true
		r.breakerState.Set(breakerHalfOpen)
		return nil
	default: // half-open
		if r.probing {
			return ErrBreakerOpen // someone else is probing
		}
		r.probing = true
		return nil
	}
}

// settle records the call result into the breaker state machine.
func (r *Resilient) settle(callErr error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.state == breakerHalfOpen {
		r.probing = false
	}
	if callErr == nil {
		r.fails = 0
		if r.state != breakerClosed {
			r.state = breakerClosed
			r.breakerState.Set(breakerClosed)
		}
		return
	}
	r.fails++
	if r.state == breakerHalfOpen || r.fails >= r.opts.FailureThreshold {
		r.state = breakerOpen
		r.openedAt = r.opts.Now()
		r.breakerState.Set(breakerOpen)
	}
}

func cacheKey(inner Client, text string) [32]byte {
	model := ""
	if h, ok := inner.(*HTTP); ok {
		model = h.Model
	}
	return sha256.Sum256([]byte(model + "\x00" + text))
}

// lruCache is a minimal mutex-external LRU (caller holds Resilient.mu).
type lruCache struct {
	cap   int
	ll    *list.List
	items map[[32]byte]*list.Element
}

type lruEntry struct {
	key [32]byte
	vec []float32
}

func newLRUCache(capacity int) *lruCache {
	return &lruCache{cap: capacity, ll: list.New(), items: make(map[[32]byte]*list.Element)}
}

func (c *lruCache) get(key [32]byte) ([]float32, bool) {
	el, ok := c.items[key]
	if !ok {
		return nil, false
	}
	c.ll.MoveToFront(el)
	return el.Value.(*lruEntry).vec, true
}

func (c *lruCache) put(key [32]byte, vec []float32) {
	if el, ok := c.items[key]; ok {
		c.ll.MoveToFront(el)
		el.Value.(*lruEntry).vec = vec
		return
	}
	c.items[key] = c.ll.PushFront(&lruEntry{key: key, vec: vec})
	if c.ll.Len() > c.cap {
		oldest := c.ll.Back()
		c.ll.Remove(oldest)
		delete(c.items, oldest.Value.(*lruEntry).key)
	}
}
