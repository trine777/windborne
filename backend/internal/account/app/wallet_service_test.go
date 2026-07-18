package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/windborne/backend/internal/account/domain"
)

func TestReserveInsufficientAndNoFreeQuota(t *testing.T) {
	store := NewMemStore()
	svc := NewWalletService(store, nil, nil, 15*time.Minute)
	ctx := context.Background()

	if _, _, err := svc.ReservePaid(ctx, "acct", 100, "f1"); !errors.Is(err, domain.ErrInsufficient) {
		t.Fatalf("reserve on empty wallet = %v, want ErrInsufficient", err)
	}

	if _, _, _, err := svc.Credit(ctx, "acct", 100, "o1"); err != nil {
		t.Fatalf("credit: %v", err)
	}
	if _, _, err := svc.ReservePaid(ctx, "acct", 100, "f1"); err != nil {
		t.Fatalf("reserve: %v", err)
	}

	if _, _, err := svc.ReserveFree(ctx, "acct", "free1"); err != nil {
		t.Fatalf("reserve free: %v", err)
	}
	if _, _, err := svc.ReserveFree(ctx, "acct", "free2"); !errors.Is(err, domain.ErrNoFreeQuota) {
		t.Fatalf("second free reserve = %v, want ErrNoFreeQuota", err)
	}
}

func TestCommitGuardsAndEvents(t *testing.T) {
	store := NewMemStore()
	svc := NewWalletService(store, nil, nil, 15*time.Minute)
	ctx := context.Background()

	_, _, _, _ = svc.Credit(ctx, "acct", 1000, "o1")
	res, _, err := svc.ReservePaid(ctx, "acct", 400, "f1")
	if err != nil {
		t.Fatalf("reserve: %v", err)
	}

	if _, _, err := svc.Commit(ctx, res.ID, domain.ReservationKindFree); !errors.Is(err, domain.ErrResNotHeld) {
		t.Fatalf("commit with wrong kind = %v, want ErrResNotHeld", err)
	}
	if _, _, err := svc.Commit(ctx, "missing", domain.ReservationKindPaid); !errors.Is(err, ErrUnknownRes) {
		t.Fatalf("commit unknown = %v, want ErrUnknownRes", err)
	}
	if _, _, err := svc.Commit(ctx, res.ID, domain.ReservationKindPaid); err != nil {
		t.Fatalf("commit: %v", err)
	}
	// Idempotent replay on committed.
	if _, replayed, err := svc.Commit(ctx, res.ID, domain.ReservationKindPaid); err != nil || !replayed {
		t.Fatalf("commit replay = %v replayed=%v", err, replayed)
	}
	// Terminal-state guard for release after commit.
	if _, _, err := svc.Release(ctx, res.ID, nil, ReleaseCauseForgeFail, ReleaseCauseForgeFail); !errors.Is(err, domain.ErrResNotHeld) {
		t.Fatalf("release after commit = %v, want ErrResNotHeld", err)
	}

	types := store.OutboxEventTypes()
	want := []string{"WalletCredited", "CreditsReserved", "CreditsCommitted"}
	if len(types) != len(want) {
		t.Fatalf("outbox = %v, want %v", types, want)
	}
	for i := range want {
		if types[i] != want[i] {
			t.Fatalf("outbox = %v, want %v", types, want)
		}
	}

	w, _ := store.GetWallet(ctx, "acct")
	if w.Balance != 600 || w.Reserved != 0 {
		t.Fatalf("wallet = %+v", w)
	}

	entry, err := store.RecentLedger(ctx, "acct", 10)
	if err != nil || len(entry) != 2 {
		t.Fatalf("ledger = %v err=%v", entry, err)
	}
}

func TestSweepExpiredReleasesAndEmitsTTLCause(t *testing.T) {
	store := NewMemStore()
	svc := NewWalletService(store, nil, nil, time.Minute)
	ctx := context.Background()

	_, _, _, _ = svc.Credit(ctx, "acct", 1000, "o1")
	res, _, err := svc.ReservePaid(ctx, "acct", 500, "f1")
	if err != nil {
		t.Fatalf("reserve: %v", err)
	}

	// Not expired yet: nothing released.
	if scanned, released, _ := svc.SweepExpired(ctx, 100); scanned != 0 || released != 0 {
		t.Fatalf("early sweep = scanned:%d released:%d", scanned, released)
	}

	svc.now = func() time.Time { return time.Now().UTC().Add(2 * time.Minute) }
	scanned, released, failed := svc.SweepExpired(ctx, 100)
	if scanned != 1 || released != 1 || failed != 0 {
		t.Fatalf("sweep = scanned:%d released:%d failed:%d", scanned, released, failed)
	}

	got, err := store.GetWallet(ctx, "acct")
	if err != nil || got.Reserved != 0 || got.Balance != 1000 {
		t.Fatalf("wallet after sweep = %+v err=%v", got, err)
	}

	rows := store.OutboxRows()
	last := rows[len(rows)-1]
	if last.EventType != "CreditsReleased" {
		t.Fatalf("last event = %s", last.EventType)
	}
	if want := `"cause":"ttl_sweep"`; !strings.Contains(string(last.Payload), want) {
		t.Fatalf("payload %s missing %s", last.Payload, want)
	}
	_ = res
}

func TestCreditIdempotencyReturnsPriorFact(t *testing.T) {
	store := NewMemStore()
	svc := NewWalletService(store, nil, nil, time.Minute)
	ctx := context.Background()

	w1, e1, replayed, err := svc.Credit(ctx, "acct", 700, "order_7")
	if err != nil || replayed {
		t.Fatalf("first credit = %v replayed=%v", err, replayed)
	}
	w2, e2, replayed, err := svc.Credit(ctx, "acct", 700, "order_7")
	if err != nil || !replayed {
		t.Fatalf("second credit = %v replayed=%v", err, replayed)
	}
	if w1.Balance != 700 || w2.Balance != 700 || e1.ID != e2.ID {
		t.Fatalf("credit replay drifted: w1=%+v w2=%+v e1=%s e2=%s", w1, w2, e1.ID, e2.ID)
	}
}

func TestReservePaidReholdsReleasedReference(t *testing.T) {
	store := NewMemStore()
	svc := NewWalletService(store, nil, nil, 15*time.Minute)
	ctx := context.Background()

	_, _, _, _ = svc.Credit(ctx, "acct", 1000, "order-1")
	first, replayed, err := svc.ReservePaid(ctx, "acct", 500, "forge-1:extra:2")
	if err != nil || replayed {
		t.Fatalf("first reserve: res=%+v replayed=%v err=%v", first, replayed, err)
	}
	if _, _, err := svc.Release(ctx, first.ID, nil, ReleaseCauseForgeFail, ReleaseCauseForgeFail); err != nil {
		t.Fatalf("release: %v", err)
	}

	reheld, replayed, err := svc.ReservePaid(ctx, "acct", 500, "forge-1:extra:2")
	if err != nil || replayed {
		t.Fatalf("rehold: res=%+v replayed=%v err=%v", reheld, replayed, err)
	}
	if reheld.ID != first.ID || reheld.State != domain.ReservationStateHeld {
		t.Fatalf("reheld=%+v, want same id in held state", reheld)
	}
	if _, _, err := svc.Commit(ctx, reheld.ID, domain.ReservationKindPaid); err != nil {
		t.Fatalf("commit reheld reservation: %v", err)
	}
	wallet, _ := store.GetWallet(ctx, "acct")
	if wallet.Balance != 500 || wallet.Reserved != 0 {
		t.Fatalf("wallet after reheld commit=%+v", wallet)
	}
}

func TestReservePaidRejectsIdempotencyFactMismatch(t *testing.T) {
	store := NewMemStore()
	svc := NewWalletService(store, nil, nil, 15*time.Minute)
	ctx := context.Background()
	_, _, _, _ = svc.Credit(ctx, "acct", 1000, "order-1")
	if _, _, err := svc.ReservePaid(ctx, "acct", 500, "same-ref"); err != nil {
		t.Fatalf("reserve: %v", err)
	}
	if _, _, err := svc.ReservePaid(ctx, "acct", 600, "same-ref"); !errors.Is(err, ErrValidation) {
		t.Fatalf("mismatched replay err=%v, want ErrValidation", err)
	}
}
