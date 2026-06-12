package usecase

import (
	"context"
	"strings"

	"github.com/windborne/backend/internal/payment/domain"
)

type CreatePayoutInput struct {
	AccountID string
	PayoutNo  string
	ToAddress string
	Amount    string
}

// CreatePayout (P1): preflight against the hot wallet ledger minus
// in-flight payouts in the same serializable tx; idempotent by
// payout_no (replay returns the existing payout).
func (s *Service) CreatePayout(ctx context.Context, input CreatePayoutInput) (domain.Payout, bool, error) {
	if input.AccountID == "" || input.PayoutNo == "" || strings.TrimSpace(input.ToAddress) == "" {
		return domain.Payout{}, false, domain.ErrValidation
	}
	amount, ok := domain.ParseDecimal(input.Amount)
	if !ok || amount.Sign() <= 0 {
		return domain.Payout{}, false, domain.ErrValidation
	}
	payout, created, err := s.repo.InsertPayout(ctx, domain.Payout{
		PayoutNo:  input.PayoutNo,
		AccountID: input.AccountID,
		ToAddress: strings.TrimSpace(input.ToAddress),
		Amount:    input.Amount,
		State:     domain.PayoutStateRequested,
	}, s.now().UTC())
	if err != nil {
		return domain.Payout{}, false, err
	}
	if created {
		s.metrics.PayoutState(domain.PayoutStateRequested)
	}
	// TRON broadcast is mocked in v0.2: the payout stays `requested`
	// until the (operator-run) confirmation poller calls confirm.
	return payout, created, nil
}

// PayoutFor reads a payout with the owner check (jwt+owner).
func (s *Service) PayoutFor(ctx context.Context, accountID, payoutNo string) (domain.Payout, error) {
	if accountID == "" || payoutNo == "" {
		return domain.Payout{}, domain.ErrValidation
	}
	payout, err := s.repo.Payout(ctx, payoutNo)
	if err != nil {
		return domain.Payout{}, err
	}
	if payout.AccountID != accountID {
		return domain.Payout{}, domain.ErrNotFound
	}
	return payout, nil
}

// ConfirmPayout: confirmed payouts debit the hot wallet ledger in the
// same tx (uq_hotwallet_ref makes the debit idempotent).
func (s *Service) ConfirmPayout(ctx context.Context, payoutNo string, confirmations int) (domain.Payout, error) {
	if payoutNo == "" {
		return domain.Payout{}, domain.ErrValidation
	}
	payout, changed, err := s.repo.ConfirmPayout(ctx, payoutNo, confirmations, s.now().UTC())
	if err != nil {
		return domain.Payout{}, err
	}
	if changed {
		s.metrics.PayoutState(domain.PayoutStateConfirmed)
		s.metrics.HotWalletDebit()
	}
	return payout, nil
}

func (s *Service) FreezePayout(ctx context.Context, payoutNo string) (domain.Payout, error) {
	if payoutNo == "" {
		return domain.Payout{}, domain.ErrValidation
	}
	payout, err := s.repo.FreezePayout(ctx, payoutNo, "address_flagged", s.now().UTC())
	if err != nil {
		return domain.Payout{}, err
	}
	s.metrics.PayoutState(domain.PayoutStateFrozen)
	return payout, nil
}

func (s *Service) FailPayout(ctx context.Context, payoutNo, reason string) (domain.Payout, error) {
	if payoutNo == "" {
		return domain.Payout{}, domain.ErrValidation
	}
	if reason == "" {
		reason = "broadcast_failed"
	}
	payout, err := s.repo.FailPayout(ctx, payoutNo, reason, s.now().UTC())
	if err != nil {
		return domain.Payout{}, err
	}
	s.metrics.PayoutState(domain.PayoutStateFailed)
	return payout, nil
}

func (s *Service) ListPayouts(ctx context.Context, q ListQuery) ([]domain.Payout, error) {
	if q.Limit <= 0 {
		q.Limit = 20
	}
	return s.repo.ListPayouts(ctx, q.State, q.Cursor, q.Limit)
}

// RefreshHotWalletGauge updates hot_wallet_balance_usdt (60s cycle).
func (s *Service) RefreshHotWalletGauge(ctx context.Context) error {
	balance, err := s.repo.HotWalletAvailable(ctx)
	if err != nil {
		return err
	}
	s.metrics.SetHotWalletBalance(balance)
	return nil
}
