package account

import (
	"errors"
	"testing"
)

func TestWalletPaidReserveCommitRelease(t *testing.T) {
	w := Wallet{Balance: 1000, Reserved: 0, FreeForgeQuota: 1}
	if err := w.ReservePaid(500); err != nil {
		t.Fatalf("reserve paid: %v", err)
	}
	if w.Available() != 500 || w.Reserved != 500 || w.Balance != 1000 {
		t.Fatalf("unexpected hold state: balance=%d reserved=%d available=%d", w.Balance, w.Reserved, w.Available())
	}

	res := Reservation{Kind: ReservationKindPaid, Amount: 500, State: ReservationStateHeld}
	if err := res.Commit(&w); err != nil {
		t.Fatalf("commit paid: %v", err)
	}
	if res.State != ReservationStateCommitted {
		t.Fatalf("reservation state = %s", res.State)
	}
	if w.Balance != 500 || w.Reserved != 0 || w.Available() != 500 {
		t.Fatalf("unexpected committed wallet: balance=%d reserved=%d available=%d", w.Balance, w.Reserved, w.Available())
	}
	if err := res.Release(&w); !errors.Is(err, ErrResNotHeld) {
		t.Fatalf("release after commit error = %v, want ErrResNotHeld", err)
	}
}

func TestWalletPaidReserveInsufficient(t *testing.T) {
	w := Wallet{Balance: 499}
	if err := w.ReservePaid(500); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("reserve error = %v, want ErrInsufficient", err)
	}
}

func TestWalletFreeForgeCommitAndRelease(t *testing.T) {
	w := Wallet{Balance: 0, Reserved: 0, FreeForgeQuota: 1}
	free := Reservation{Kind: ReservationKindFree, State: ReservationStateHeld}
	if err := free.Release(&w); err != nil {
		t.Fatalf("release free: %v", err)
	}
	if w.FreeForgeQuota != 1 {
		t.Fatalf("release-free consumed quota: %d", w.FreeForgeQuota)
	}

	free = Reservation{Kind: ReservationKindFree, State: ReservationStateHeld}
	if err := free.Commit(&w); err != nil {
		t.Fatalf("commit free: %v", err)
	}
	if w.FreeForgeQuota != 0 {
		t.Fatalf("commit-free quota = %d, want 0", w.FreeForgeQuota)
	}
	if err := free.Commit(&w); !errors.Is(err, ErrResNotHeld) {
		t.Fatalf("second free commit error = %v, want ErrResNotHeld", err)
	}
}
