package forgeworker

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strconv"
	"sync"
	"time"
)

// Key-removal cooldowns (payment_integration_spec §3.5): 401 marks the key
// unusable, 402 removes it until the account is topped up. Both recover by
// cooldown expiry instead of requiring a process restart, so an operator
// fixing the upstream account brings the key back automatically.
const (
	keyCooldown401 = 15 * time.Minute
	keyCooldown402 = 10 * time.Minute
)

// ErrAllKeysUnavailable is the "全池不可用" terminal from the §3.5 matrix:
// every key is currently removed (401/402 cooldown). The pipeline surfaces
// it as a normal LLM-phase failure (escalate llm_unavailable semantics).
var ErrAllKeysUnavailable = errors.New("deepseek: all api keys unavailable")

// poolKey is one DEEPSEEK_KEYS entry plus its scheduling state. The metrics
// labels expose only the pool index and a short SHA-256 prefix -- never the
// key material (observability_spec PII red line #5).
type poolKey struct {
	idx  int
	key  string
	hash string

	inflight      int
	disabledUntil time.Time
	disabledCode  int
}

func (k *poolKey) idxLabel() string { return strconv.Itoa(k.idx) }

// keyPool is the §3.4 relay scheduler: a per-key semaphore of maxInflight
// slots (RELAY_MAX_INFLIGHT_PER_KEY, a local conservative gate -- not a
// mirror of the upstream account-level limit) with least-loaded selection,
// plus per-key cooldown removal for 401/402.
type keyPool struct {
	mu          sync.Mutex
	cond        *sync.Cond
	keys        []*poolKey
	maxInflight int
	now         func() time.Time
}

func newKeyPool(keys []string, maxInflight int, now func() time.Time) *keyPool {
	if maxInflight <= 0 {
		maxInflight = 4
	}
	if now == nil {
		now = time.Now
	}
	p := &keyPool{maxInflight: maxInflight, now: now}
	p.cond = sync.NewCond(&p.mu)
	for i, k := range keys {
		sum := sha256.Sum256([]byte(k))
		p.keys = append(p.keys, &poolKey{idx: i, key: k, hash: hex.EncodeToString(sum[:4])})
	}
	return p
}

// acquire blocks until a key with a free semaphore slot is available and
// returns it with one inflight slot held (release must be called). exclude
// deprioritizes the key that just returned 429 (换 key); it degrades to a
// preference when no other key qualifies, so a single-key pool still works.
// If every key is in cooldown removal it fails fast with
// ErrAllKeysUnavailable instead of waiting on a wakeup that cannot come.
func (p *keyPool) acquire(ctx context.Context, exclude *poolKey) (*poolKey, error) {
	stop := context.AfterFunc(ctx, func() {
		p.mu.Lock()
		p.cond.Broadcast()
		p.mu.Unlock()
	})
	defer stop()

	p.mu.Lock()
	defer p.mu.Unlock()
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		now := p.now()
		anyEnabled := false
		var best, bestFallback *poolKey
		for _, k := range p.keys {
			if k.disabledUntil.After(now) {
				continue
			}
			anyEnabled = true
			if k.inflight >= p.maxInflight {
				continue
			}
			if k == exclude {
				bestFallback = k
				continue
			}
			if best == nil || k.inflight < best.inflight {
				best = k
			}
		}
		if best == nil {
			best = bestFallback
		}
		if best != nil {
			best.inflight++
			return best, nil
		}
		if !anyEnabled {
			return nil, ErrAllKeysUnavailable
		}
		p.cond.Wait()
	}
}

func (p *keyPool) release(k *poolKey) {
	p.mu.Lock()
	k.inflight--
	p.cond.Broadcast()
	p.mu.Unlock()
}

// disable removes the key from rotation until the cooldown expires.
func (p *keyPool) disable(k *poolKey, code int, cooldown time.Duration) {
	p.mu.Lock()
	k.disabledUntil = p.now().Add(cooldown)
	k.disabledCode = code
	p.mu.Unlock()
}
