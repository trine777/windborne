package embedclient

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"
)

type fakeClient struct {
	mu    sync.Mutex
	calls int
	fail  bool
	vec   []float32
}

func (f *fakeClient) Embed(_ context.Context, texts []string) ([][]float32, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.fail {
		return nil, errors.New("boom")
	}
	out := make([][]float32, len(texts))
	for i := range texts {
		out[i] = f.vec
	}
	return out, nil
}

func (f *fakeClient) callCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

func (f *fakeClient) setFail(v bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.fail = v
}

func newTestResilient(inner Client, now *time.Time) *Resilient {
	return NewResilient(inner, ResilientOpts{
		FailureThreshold: 3,
		Cooldown:         30 * time.Second,
		CacheSize:        2,
		Now:              func() time.Time { return *now },
	})
}

// Consecutive failures trip the breaker; while open, calls fast-fail
// with ErrBreakerOpen and never reach the upstream.
func TestBreakerTripsAndFastFails(t *testing.T) {
	now := time.Unix(0, 0)
	inner := &fakeClient{fail: true, vec: []float32{1}}
	r := newTestResilient(inner, &now)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		if _, err := r.Embed(ctx, []string{fmt.Sprintf("q%d", i)}); err == nil {
			t.Fatal("expected upstream error")
		}
	}
	calls := inner.callCount()
	if calls != 3 {
		t.Fatalf("upstream calls before trip = %d, want 3", calls)
	}
	if _, err := r.Embed(ctx, []string{"q-open"}); !errors.Is(err, ErrBreakerOpen) {
		t.Fatalf("open breaker error = %v, want ErrBreakerOpen", err)
	}
	if inner.callCount() != calls {
		t.Fatal("open breaker must not call upstream")
	}
}

// After the cooldown one probe goes through; success closes the circuit.
func TestBreakerHalfOpenRecovery(t *testing.T) {
	now := time.Unix(0, 0)
	inner := &fakeClient{fail: true, vec: []float32{1}}
	r := newTestResilient(inner, &now)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		_, _ = r.Embed(ctx, []string{fmt.Sprintf("q%d", i)})
	}
	now = now.Add(31 * time.Second)
	inner.setFail(false)
	if _, err := r.Embed(ctx, []string{"probe"}); err != nil {
		t.Fatalf("half-open probe should pass: %v", err)
	}
	if _, err := r.Embed(ctx, []string{"after-recovery"}); err != nil {
		t.Fatalf("closed circuit should pass: %v", err)
	}
}

// A failing half-open probe re-opens the circuit immediately.
func TestBreakerHalfOpenReopens(t *testing.T) {
	now := time.Unix(0, 0)
	inner := &fakeClient{fail: true, vec: []float32{1}}
	r := newTestResilient(inner, &now)
	ctx := context.Background()

	for i := 0; i < 3; i++ {
		_, _ = r.Embed(ctx, []string{fmt.Sprintf("q%d", i)})
	}
	now = now.Add(31 * time.Second)
	if _, err := r.Embed(ctx, []string{"probe"}); err == nil {
		t.Fatal("probe should fail")
	}
	before := inner.callCount()
	if _, err := r.Embed(ctx, []string{"q-reopen"}); !errors.Is(err, ErrBreakerOpen) {
		t.Fatalf("re-opened breaker error = %v, want ErrBreakerOpen", err)
	}
	if inner.callCount() != before {
		t.Fatal("re-opened breaker must not call upstream")
	}
}

// Single-text requests are cached; repeats skip the upstream entirely,
// and cached entries keep serving while the breaker is open.
func TestCacheHitAndServeWhileOpen(t *testing.T) {
	now := time.Unix(0, 0)
	inner := &fakeClient{vec: []float32{0.5, 0.25}}
	r := newTestResilient(inner, &now)
	ctx := context.Background()

	if _, err := r.Embed(ctx, []string{"query-a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := r.Embed(ctx, []string{"query-a"}); err != nil {
		t.Fatal(err)
	}
	if inner.callCount() != 1 {
		t.Fatalf("upstream calls = %d, want 1 (second was a cache hit)", inner.callCount())
	}

	inner.setFail(true)
	for i := 0; i < 3; i++ {
		_, _ = r.Embed(ctx, []string{fmt.Sprintf("trip%d", i)})
	}
	vecs, err := r.Embed(ctx, []string{"query-a"})
	if err != nil || len(vecs) != 1 {
		t.Fatalf("cached query must survive an open breaker: %v", err)
	}
}

// LRU capacity 2: oldest entry is evicted, re-requesting it hits upstream.
func TestCacheEviction(t *testing.T) {
	now := time.Unix(0, 0)
	inner := &fakeClient{vec: []float32{1}}
	r := newTestResilient(inner, &now)
	ctx := context.Background()

	_, _ = r.Embed(ctx, []string{"a"}) // cache: a
	_, _ = r.Embed(ctx, []string{"b"}) // cache: b a
	_, _ = r.Embed(ctx, []string{"a"}) // hit  -> a b
	_, _ = r.Embed(ctx, []string{"c"}) // evicts b -> c a
	calls := inner.callCount()
	if calls != 3 {
		t.Fatalf("upstream calls = %d, want 3", calls)
	}
	_, _ = r.Embed(ctx, []string{"b"}) // miss (evicted)
	if inner.callCount() != 4 {
		t.Fatalf("evicted entry must miss; calls = %d, want 4", inner.callCount())
	}
	_, _ = r.Embed(ctx, []string{"a"}) // still cached
	if inner.callCount() != 5 {
		// "a" was evicted by "b" (cap 2: b c) -> miss is correct LRU order
		t.Fatalf("calls = %d, want 5 (a evicted by b)", inner.callCount())
	}
}

// Multi-text (ingest-side) requests bypass the cache.
func TestCacheBypassForBatches(t *testing.T) {
	now := time.Unix(0, 0)
	inner := &fakeClient{vec: []float32{1}}
	r := newTestResilient(inner, &now)
	ctx := context.Background()

	_, _ = r.Embed(ctx, []string{"x", "y"})
	_, _ = r.Embed(ctx, []string{"x", "y"})
	if inner.callCount() != 2 {
		t.Fatalf("batch requests must not cache; calls = %d, want 2", inner.callCount())
	}
}

// Concurrent mixed hits/misses must be race-free (run with -race).
func TestCacheConcurrency(t *testing.T) {
	now := time.Unix(0, 0)
	inner := &fakeClient{vec: []float32{1}}
	r := NewResilient(inner, ResilientOpts{CacheSize: 8, Now: func() time.Time { return now }})
	ctx := context.Background()

	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			if _, err := r.Embed(ctx, []string{fmt.Sprintf("q%d", i%4)}); err != nil {
				t.Errorf("embed: %v", err)
			}
		}(i)
	}
	wg.Wait()
}
