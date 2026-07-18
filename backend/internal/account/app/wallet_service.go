package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/windborne/backend/internal/account/domain"
	"github.com/windborne/backend/internal/shared/events"
)

// Release cause closed sets: the event cause is {forge_fail, ttl_sweep}
// (event_wire_spec §5.1 E6); the metric cause adds abandon|operator
// (observability_spec §1.2).
const (
	ReleaseCauseForgeFail = "forge_fail"
	ReleaseCauseTTLSweep  = "ttl_sweep"
	ReleaseCauseOperator  = "operator"
)

// WalletService implements the Wallet aggregate use-cases on top of the
// Store port. Every write runs as one serializable tx with its outbox
// rows (api_spec §1.2).
type WalletService struct {
	store          Store
	metrics        *Metrics
	logger         *slog.Logger
	reservationTTL time.Duration
	now            func() time.Time
	newID          func() string
}

func NewWalletService(store Store, m *Metrics, logger *slog.Logger, reservationTTL time.Duration) *WalletService {
	if m == nil {
		m = NewTestMetrics()
	}
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	if reservationTTL <= 0 {
		reservationTTL = 15 * time.Minute
	}
	return &WalletService{
		store:          store,
		metrics:        m,
		logger:         logger,
		reservationTTL: reservationTTL,
		now:            func() time.Time { return time.Now().UTC() },
		newID:          newUUID,
	}
}

func (s *WalletService) Balance(ctx context.Context, accountID string) (domain.Wallet, error) {
	return s.store.GetWallet(ctx, accountID)
}

// ReservePaid holds amount credits for a paid forge; idempotent by
// (account_id, ref_no): a replay returns the prior reservation.
func (s *WalletService) ReservePaid(ctx context.Context, accountID string, amount int64, refNo string) (domain.Reservation, bool, error) {
	if accountID == "" || refNo == "" || amount <= 0 {
		return domain.Reservation{}, false, ErrValidation
	}
	var (
		res      domain.Reservation
		replayed bool
	)
	err := s.store.InTx(ctx, func(tx Tx) error {
		if existing, err := tx.FindReservationByRef(ctx, accountID, refNo); err == nil {
			if existing.Kind != domain.ReservationKindPaid || existing.Amount != amount {
				return ErrValidation
			}
			if existing.State != domain.ReservationStateReleased {
				res, replayed = existing, true
				return nil
			}

			// Retrying an all-or-nothing multi-unit hold uses the same ref. A
			// released reservation must be held again atomically, never replayed
			// as if it were still chargeable.
			now := s.now()
			if err := tx.EnsureWallet(ctx, accountID, 1, now); err != nil {
				return err
			}
			wallet, err := tx.GetWallet(ctx, accountID)
			if err != nil {
				return err
			}
			if err := wallet.ReservePaid(amount); err != nil {
				return err
			}
			if err := tx.SaveWallet(ctx, wallet); err != nil {
				return err
			}
			existing.State = domain.ReservationStateHeld
			existing.ExpiresAt = now.Add(s.reservationTTL)
			existing.UpdatedAt = now
			if err := tx.UpdateReservation(ctx, existing); err != nil {
				return err
			}
			res, replayed = existing, false
			return tx.AppendOutbox(ctx, s.newID(), accountID, events.EventCreditsReserved, events.CreditsReserved{
				AccountID:     accountID,
				ReservationID: res.ID,
				Amount:        amount,
				RefNo:         refNo,
				Kind:          string(domain.ReservationKindPaid),
			}, now)
		} else if !errors.Is(err, ErrNotFound) {
			return err
		}
		now := s.now()
		if err := tx.EnsureWallet(ctx, accountID, 1, now); err != nil {
			return err
		}
		wallet, err := tx.GetWallet(ctx, accountID)
		if err != nil {
			return err
		}
		if err := wallet.ReservePaid(amount); err != nil {
			return err
		}
		if err := tx.SaveWallet(ctx, wallet); err != nil {
			return err
		}
		res = domain.Reservation{
			ID:        s.newID(),
			AccountID: accountID,
			Amount:    amount,
			Kind:      domain.ReservationKindPaid,
			RefNo:     refNo,
			State:     domain.ReservationStateHeld,
			ExpiresAt: now.Add(s.reservationTTL),
			UpdatedAt: now,
		}
		if err := tx.InsertReservation(ctx, res); err != nil {
			return err
		}
		return tx.AppendOutbox(ctx, s.newID(), accountID, events.EventCreditsReserved, events.CreditsReserved{
			AccountID:     accountID,
			ReservationID: res.ID,
			Amount:        amount,
			RefNo:         refNo,
			Kind:          string(domain.ReservationKindPaid),
		}, now)
	})
	switch {
	case err == nil && replayed:
		s.metrics.IdempotentReplay("/internal/wallet/reserve")
	case err == nil:
		s.metrics.Reservations.WithLabelValues("paid", "reserved").Inc()
		s.logWalletTransition("reserve", res)
	case errors.Is(err, domain.ErrInsufficient):
		s.metrics.Reservations.WithLabelValues("paid", "insufficient").Inc()
	}
	return res, replayed, err
}

// ReserveFree holds one free-forge quota slot; quota and held free
// reservations never touch balance/reserved.
func (s *WalletService) ReserveFree(ctx context.Context, accountID, refNo string) (domain.Reservation, bool, error) {
	if accountID == "" || refNo == "" {
		return domain.Reservation{}, false, ErrValidation
	}
	var (
		res      domain.Reservation
		replayed bool
	)
	err := s.store.InTx(ctx, func(tx Tx) error {
		if existing, err := tx.FindReservationByRef(ctx, accountID, refNo); err == nil {
			res, replayed = existing, true
			return nil
		} else if !errors.Is(err, ErrNotFound) {
			return err
		}
		now := s.now()
		if err := tx.EnsureWallet(ctx, accountID, 1, now); err != nil {
			return err
		}
		wallet, err := tx.GetWallet(ctx, accountID)
		if err != nil {
			return err
		}
		held, err := tx.CountHeldFreeReservations(ctx, accountID)
		if err != nil {
			return err
		}
		if wallet.FreeForgeQuota-held <= 0 {
			return domain.ErrNoFreeQuota
		}
		res = domain.Reservation{
			ID:        s.newID(),
			AccountID: accountID,
			Amount:    0,
			Kind:      domain.ReservationKindFree,
			RefNo:     refNo,
			State:     domain.ReservationStateHeld,
			ExpiresAt: now.Add(s.reservationTTL),
			UpdatedAt: now,
		}
		if err := tx.InsertReservation(ctx, res); err != nil {
			return err
		}
		return tx.AppendOutbox(ctx, s.newID(), accountID, events.EventCreditsReserved, events.CreditsReserved{
			AccountID:     accountID,
			ReservationID: res.ID,
			Amount:        0,
			RefNo:         refNo,
			Kind:          string(domain.ReservationKindFree),
		}, now)
	})
	switch {
	case err == nil && replayed:
		s.metrics.IdempotentReplay("/internal/wallet/reserve-free")
	case err == nil:
		s.metrics.Reservations.WithLabelValues("free", "reserved").Inc()
		s.logWalletTransition("reserve", res)
	case errors.Is(err, domain.ErrNoFreeQuota):
		s.metrics.Reservations.WithLabelValues("free", "no_free_quota").Inc()
	}
	return res, replayed, err
}

// Commit debits a held reservation. Terminal-state guard: commit on a
// released reservation -> ErrResNotHeld; replay on a committed one is
// idempotent (INV-W4/W5).
func (s *WalletService) Commit(ctx context.Context, reservationID string, wantKind domain.ReservationKind) (domain.Reservation, bool, error) {
	if reservationID == "" {
		return domain.Reservation{}, false, ErrValidation
	}
	var (
		res      domain.Reservation
		replayed bool
	)
	err := s.store.InTx(ctx, func(tx Tx) error {
		found, err := tx.GetReservation(ctx, reservationID)
		if errors.Is(err, ErrNotFound) {
			return ErrUnknownRes
		} else if err != nil {
			return err
		}
		if found.Kind != wantKind {
			return domain.ErrResNotHeld
		}
		if found.State == domain.ReservationStateCommitted {
			res, replayed = found, true
			return nil
		}
		if found.State != domain.ReservationStateHeld {
			return domain.ErrResNotHeld
		}
		wallet, err := tx.GetWallet(ctx, found.AccountID)
		if err != nil {
			return err
		}
		if err := found.Commit(&wallet); err != nil {
			return err
		}
		now := s.now()
		found.UpdatedAt = now
		if err := tx.SaveWallet(ctx, wallet); err != nil {
			return err
		}
		if err := tx.UpdateReservation(ctx, found); err != nil {
			return err
		}
		if found.Kind == domain.ReservationKindPaid {
			if err := tx.InsertLedger(ctx, domain.LedgerEntry{
				ID:        s.newID(),
				AccountID: found.AccountID,
				Delta:     -found.Amount,
				Reason:    domain.LedgerReasonForgeCommit,
				RefNo:     found.RefNo,
				CreatedAt: now,
			}); err != nil {
				return err
			}
		}
		res = found
		return tx.AppendOutbox(ctx, s.newID(), found.AccountID, events.EventCreditsCommitted, events.CreditsCommitted{
			AccountID:     found.AccountID,
			ReservationID: found.ID,
			Kind:          string(found.Kind),
		}, now)
	})
	kind := string(wantKind)
	switch {
	case err == nil && replayed:
		s.metrics.IdempotentReplay("/internal/wallet/commit")
	case err == nil:
		s.metrics.Commits.WithLabelValues(kind, "committed").Inc()
		s.logWalletTransition("commit", res)
	case errors.Is(err, domain.ErrResNotHeld):
		s.metrics.Commits.WithLabelValues(kind, "not_held").Inc()
		s.metrics.LateCommitRejected.Inc()
	case errors.Is(err, ErrUnknownRes):
		s.metrics.Commits.WithLabelValues(kind, "unknown").Inc()
	}
	return res, replayed, err
}

// Release returns a held reservation. wantKind nil accepts any kind
// (operator force-release / TTL sweeper). eventCause must be in the E6
// closed set {forge_fail, ttl_sweep}; metricCause may add operator.
func (s *WalletService) Release(ctx context.Context, reservationID string, wantKind *domain.ReservationKind, eventCause, metricCause string) (domain.Reservation, bool, error) {
	if reservationID == "" {
		return domain.Reservation{}, false, ErrValidation
	}
	var (
		res      domain.Reservation
		replayed bool
	)
	err := s.store.InTx(ctx, func(tx Tx) error {
		found, err := tx.GetReservation(ctx, reservationID)
		if errors.Is(err, ErrNotFound) {
			return ErrUnknownRes
		} else if err != nil {
			return err
		}
		if wantKind != nil && found.Kind != *wantKind {
			return domain.ErrResNotHeld
		}
		if found.State == domain.ReservationStateReleased {
			res, replayed = found, true
			return nil
		}
		if found.State != domain.ReservationStateHeld {
			return domain.ErrResNotHeld
		}
		wallet, err := tx.GetWallet(ctx, found.AccountID)
		if err != nil {
			return err
		}
		if err := found.Release(&wallet); err != nil {
			return err
		}
		now := s.now()
		found.UpdatedAt = now
		if err := tx.SaveWallet(ctx, wallet); err != nil {
			return err
		}
		if err := tx.UpdateReservation(ctx, found); err != nil {
			return err
		}
		res = found
		return tx.AppendOutbox(ctx, s.newID(), found.AccountID, events.EventCreditsReleased, events.CreditsReleased{
			AccountID:     found.AccountID,
			ReservationID: found.ID,
			Cause:         eventCause,
			Kind:          string(found.Kind),
		}, now)
	})
	switch {
	case err == nil && replayed:
		s.metrics.IdempotentReplay("/internal/wallet/release")
	case err == nil:
		s.metrics.Releases.WithLabelValues(string(res.Kind), metricCause).Inc()
		s.logWalletTransition("release", res)
	}
	return res, replayed, err
}

// Credit applies a fulfilment credit; the uq_ledger_acct_ref floor makes
// a duplicate ref_no a no-op returning the prior fact.
func (s *WalletService) Credit(ctx context.Context, accountID string, amount int64, refNo string) (domain.Wallet, domain.LedgerEntry, bool, error) {
	if accountID == "" || refNo == "" || amount < 0 {
		return domain.Wallet{}, domain.LedgerEntry{}, false, ErrValidation
	}
	var (
		wallet   domain.Wallet
		entry    domain.LedgerEntry
		replayed bool
	)
	err := s.store.InTx(ctx, func(tx Tx) error {
		if existing, err := tx.FindLedgerByRef(ctx, accountID, refNo); err == nil {
			entry, replayed = existing, true
			wallet, err = tx.GetWallet(ctx, accountID)
			return err
		} else if !errors.Is(err, ErrNotFound) {
			return err
		}
		now := s.now()
		if err := tx.EnsureWallet(ctx, accountID, 1, now); err != nil {
			return err
		}
		w, err := tx.GetWallet(ctx, accountID)
		if err != nil {
			return err
		}
		if err := w.ApplyCredit(amount); err != nil {
			return err
		}
		if err := tx.SaveWallet(ctx, w); err != nil {
			return err
		}
		entry = domain.LedgerEntry{
			ID:        s.newID(),
			AccountID: accountID,
			Delta:     amount,
			Reason:    domain.LedgerReasonRecharge,
			RefNo:     refNo,
			CreatedAt: now,
		}
		if err := tx.InsertLedger(ctx, entry); err != nil {
			return err
		}
		wallet = w
		return tx.AppendOutbox(ctx, s.newID(), accountID, events.EventWalletCredited, events.WalletCredited{
			AccountID: accountID,
			Amount:    amount,
			RefNo:     refNo,
		}, now)
	})
	switch {
	case err == nil && replayed:
		s.metrics.IdempotentReplay("/internal/wallet/credit")
	case err == nil:
		s.metrics.CreditTotal.Inc()
	}
	return wallet, entry, replayed, err
}

// SweepExpired releases expired held reservations and emits
// CreditsReleased{cause=ttl_sweep} per row (one tx per reservation).
func (s *WalletService) SweepExpired(ctx context.Context, batch int) (scanned, released, failed int) {
	expired, err := s.store.ExpiredHeldReservations(ctx, s.now(), batch)
	if err != nil {
		s.logger.ErrorContext(ctx, "ttl sweep scan failed", slog.String("error", err.Error()))
		return 0, 0, 1
	}
	for _, r := range expired {
		scanned++
		_, replayed, err := s.Release(ctx, r.ID, nil, ReleaseCauseTTLSweep, ReleaseCauseTTLSweep)
		switch {
		case err == nil && !replayed:
			released++
		case err != nil && !errors.Is(err, domain.ErrResNotHeld) && !errors.Is(err, ErrUnknownRes):
			failed++
			s.logger.ErrorContext(ctx, "ttl sweep release failed",
				slog.String("reservation_id", r.ID), slog.String("error", err.Error()))
		}
	}
	return scanned, released, failed
}

func (s *WalletService) logWalletTransition(action string, res domain.Reservation) {
	s.logger.Info("wallet transition",
		slog.String("action", action),
		slog.String("reservation_id", res.ID),
		slog.String("kind", string(res.Kind)),
		slog.String("ref_no", res.RefNo),
		slog.String("state", string(res.State)))
}
