package forgeworker

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestKeyPoolLeastLoaded(t *testing.T) {
	p := newKeyPool([]string{"a", "b"}, 4, nil)
	ctx := context.Background()

	k1, err := p.acquire(ctx, nil)
	if err != nil {
		t.Fatalf("acquire 1: %v", err)
	}
	k2, err := p.acquire(ctx, nil)
	if err != nil {
		t.Fatalf("acquire 2: %v", err)
	}
	if k1.idx == k2.idx {
		t.Fatalf("least-loaded must spread: both went to key %d", k1.idx)
	}
	// Release one slot on k1: the next acquire must prefer it (0 < 1).
	p.release(k1)
	k3, err := p.acquire(ctx, nil)
	if err != nil {
		t.Fatalf("acquire 3: %v", err)
	}
	if k3.idx != k1.idx {
		t.Fatalf("acquire = key %d, want least-loaded key %d", k3.idx, k1.idx)
	}
}

func TestKeyPoolSemaphoreBlocksUntilRelease(t *testing.T) {
	p := newKeyPool([]string{"a"}, 1, nil)
	ctx := context.Background()

	k, err := p.acquire(ctx, nil)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	got := make(chan *poolKey)
	go func() {
		k2, err := p.acquire(ctx, nil)
		if err != nil {
			t.Errorf("blocked acquire: %v", err)
		}
		got <- k2
	}()
	select {
	case <-got:
		t.Fatalf("second acquire must block while slot is held")
	case <-time.After(50 * time.Millisecond):
	}
	p.release(k)
	select {
	case <-got:
	case <-time.After(2 * time.Second):
		t.Fatalf("release must wake the waiter")
	}
}

func TestKeyPoolAcquireHonorsContextCancel(t *testing.T) {
	p := newKeyPool([]string{"a"}, 1, nil)
	if _, err := p.acquire(context.Background(), nil); err != nil {
		t.Fatalf("acquire: %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() {
		_, err := p.acquire(ctx, nil)
		errc <- err
	}()
	cancel()
	select {
	case err := <-errc:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("err = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("cancel must unblock acquire")
	}
}

func TestKeyPoolDisableAndCooldownRecovery(t *testing.T) {
	now := time.Unix(1000, 0)
	clock := func() time.Time { return now }
	p := newKeyPool([]string{"a", "b"}, 4, clock)
	ctx := context.Background()

	bad := p.keys[0]
	p.disable(bad, 401, keyCooldown401)

	for i := 0; i < 4; i++ {
		k, err := p.acquire(ctx, nil)
		if err != nil {
			t.Fatalf("acquire %d: %v", i, err)
		}
		if k.idx == bad.idx {
			t.Fatalf("disabled key must be out of rotation")
		}
		p.release(k)
	}

	// All keys disabled -> fail fast, no hang.
	p.disable(p.keys[1], 402, keyCooldown402)
	if _, err := p.acquire(ctx, nil); !errors.Is(err, ErrAllKeysUnavailable) {
		t.Fatalf("err = %v, want ErrAllKeysUnavailable", err)
	}

	// Cooldown expiry restores the key.
	now = now.Add(keyCooldown401 + time.Second)
	k, err := p.acquire(ctx, nil)
	if err != nil {
		t.Fatalf("acquire after cooldown: %v", err)
	}
	if k.disabledUntil.After(now) {
		t.Fatalf("recovered key must be enabled")
	}
}

func TestKeyPoolExcludeIsSoftPreference(t *testing.T) {
	p := newKeyPool([]string{"only"}, 4, nil)
	k, err := p.acquire(context.Background(), nil)
	if err != nil {
		t.Fatalf("acquire: %v", err)
	}
	p.release(k)
	// Single-key pool: excluding the only key must still return it.
	k2, err := p.acquire(context.Background(), k)
	if err != nil {
		t.Fatalf("acquire with exclude: %v", err)
	}
	if k2 != k {
		t.Fatalf("exclude must degrade to a preference for single-key pools")
	}
}

func TestKeyPoolHashNeverContainsKey(t *testing.T) {
	p := newKeyPool([]string{"sk-supersecret"}, 4, nil)
	k := p.keys[0]
	if k.hash == "" || len(k.hash) != 8 {
		t.Fatalf("hash = %q, want 8 hex chars", k.hash)
	}
	if k.hash == k.key || k.idxLabel() != "0" {
		t.Fatalf("metrics labels must not leak key material")
	}
}
