package domain

import (
	"errors"
	"testing"
)

func TestPaidReservationCommitIsTerminal(t *testing.T) {
	w := Wallet{Balance: 1000, FreeForgeQuota: 1}
	if err := w.ReservePaid(500); err != nil {
		t.Fatalf("reserve paid: %v", err)
	}

	res := Reservation{Kind: ReservationKindPaid, Amount: 500, State: ReservationStateHeld}
	if err := res.Commit(&w); err != nil {
		t.Fatalf("commit paid: %v", err)
	}
	if w.Balance != 500 || w.Reserved != 0 || w.Available() != 500 {
		t.Fatalf("wallet after commit = balance:%d reserved:%d available:%d", w.Balance, w.Reserved, w.Available())
	}
	if err := res.Release(&w); !errors.Is(err, ErrResNotHeld) {
		t.Fatalf("release after commit = %v, want ErrResNotHeld", err)
	}
}

func TestPaidReserveRejectsInsufficientCredits(t *testing.T) {
	w := Wallet{Balance: 499}
	if err := w.ReservePaid(500); !errors.Is(err, ErrInsufficient) {
		t.Fatalf("reserve paid = %v, want ErrInsufficient", err)
	}
}

func TestFreeReservationReleaseDoesNotConsumeQuota(t *testing.T) {
	w := Wallet{FreeForgeQuota: 1}
	res := Reservation{Kind: ReservationKindFree, State: ReservationStateHeld}
	if err := res.Release(&w); err != nil {
		t.Fatalf("release free: %v", err)
	}
	if w.FreeForgeQuota != 1 {
		t.Fatalf("free quota after release = %d, want 1", w.FreeForgeQuota)
	}
}

func TestFreeReservationCommitConsumesQuotaOnce(t *testing.T) {
	w := Wallet{FreeForgeQuota: 1}
	res := Reservation{Kind: ReservationKindFree, State: ReservationStateHeld}
	if err := res.Commit(&w); err != nil {
		t.Fatalf("commit free: %v", err)
	}
	if w.FreeForgeQuota != 0 {
		t.Fatalf("free quota after commit = %d, want 0", w.FreeForgeQuota)
	}
	if err := res.Commit(&w); !errors.Is(err, ErrResNotHeld) {
		t.Fatalf("second commit = %v, want ErrResNotHeld", err)
	}
}
