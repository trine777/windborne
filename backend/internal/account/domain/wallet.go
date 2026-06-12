package domain

import (
	"errors"
	"time"
)

type ReservationKind string

const (
	ReservationKindPaid ReservationKind = "paid"
	ReservationKindFree ReservationKind = "free"
)

type ReservationState string

const (
	ReservationStateHeld      ReservationState = "held"
	ReservationStateCommitted ReservationState = "committed"
	ReservationStateReleased  ReservationState = "released"
)

var (
	ErrInsufficient = errors.New("insufficient credits")
	ErrNoFreeQuota  = errors.New("no free forge quota")
	ErrResNotHeld   = errors.New("reservation is not held")
)

type Wallet struct {
	AccountID      string
	Balance        int64
	Reserved       int64
	FreeForgeQuota int
	UpdatedAt      time.Time
}

func (w *Wallet) Available() int64 {
	return w.Balance - w.Reserved
}

func (w *Wallet) ApplyCredit(amount int64) error {
	if amount < 0 {
		return errors.New("credit amount must be non-negative")
	}
	w.Balance += amount
	w.touch()
	return nil
}

func (w *Wallet) ReservePaid(amount int64) error {
	if amount <= 0 {
		return errors.New("reservation amount must be positive")
	}
	if w.Available() < amount {
		return ErrInsufficient
	}
	w.Reserved += amount
	w.touch()
	return nil
}

func (w *Wallet) CommitPaid(amount int64) error {
	if amount < 0 {
		return errors.New("commit amount must be non-negative")
	}
	if w.Reserved < amount || w.Balance < amount {
		return ErrResNotHeld
	}
	w.Reserved -= amount
	w.Balance -= amount
	w.touch()
	return nil
}

func (w *Wallet) ReleasePaid(amount int64) error {
	if amount < 0 {
		return errors.New("release amount must be non-negative")
	}
	if w.Reserved < amount {
		return ErrResNotHeld
	}
	w.Reserved -= amount
	w.touch()
	return nil
}

func (w *Wallet) CommitFree() error {
	if w.FreeForgeQuota <= 0 {
		return ErrNoFreeQuota
	}
	w.FreeForgeQuota--
	w.touch()
	return nil
}

func (w *Wallet) touch() {
	w.UpdatedAt = time.Now().UTC()
}

type Reservation struct {
	ID        string
	AccountID string
	Amount    int64
	Kind      ReservationKind
	RefNo     string
	State     ReservationState
	ExpiresAt time.Time
	UpdatedAt time.Time
}

func (r *Reservation) Commit(wallet *Wallet) error {
	if r.State != ReservationStateHeld {
		return ErrResNotHeld
	}
	switch r.Kind {
	case ReservationKindPaid:
		if err := wallet.CommitPaid(r.Amount); err != nil {
			return err
		}
	case ReservationKindFree:
		if err := wallet.CommitFree(); err != nil {
			return err
		}
	default:
		return errors.New("unknown reservation kind")
	}
	r.State = ReservationStateCommitted
	r.UpdatedAt = time.Now().UTC()
	return nil
}

func (r *Reservation) Release(wallet *Wallet) error {
	if r.State != ReservationStateHeld {
		return ErrResNotHeld
	}
	if r.Kind == ReservationKindPaid {
		if err := wallet.ReleasePaid(r.Amount); err != nil {
			return err
		}
	}
	r.State = ReservationStateReleased
	r.UpdatedAt = time.Now().UTC()
	return nil
}
