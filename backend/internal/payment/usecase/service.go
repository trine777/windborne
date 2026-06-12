// Package usecase orchestrates the Payment BC: the CreateIntent chain
// (tx1 -> provider call outside tx -> tx2 write-back, P5), the single
// settle-once convergence point shared by webhooks and the poller, the
// intent TTL sweep, and the payout P1 state machine.
package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/payment/provider"
	"github.com/windborne/backend/internal/payment/repository"
)

type Config struct {
	IntentTTLCNY    time.Duration
	IntentTTLUSDT   time.Duration
	FXUSDTCNY       int
	AmountLockGrace time.Duration
	SpeedPolicy     string
}

func (c *Config) defaults() {
	if c.IntentTTLCNY <= 0 {
		c.IntentTTLCNY = 5 * time.Minute
	}
	if c.IntentTTLUSDT <= 0 {
		c.IntentTTLUSDT = 30 * time.Minute
	}
	if c.FXUSDTCNY <= 0 {
		c.FXUSDTCNY = 6
	}
	if c.AmountLockGrace <= 0 {
		c.AmountLockGrace = 24 * time.Hour
	}
}

type Service struct {
	repo    repository.Repository
	adapter provider.Adapter
	metrics *Metrics
	cfg     Config
	now     func() time.Time
}

func New(repo repository.Repository, adapter provider.Adapter, metrics *Metrics, cfg Config) *Service {
	cfg.defaults()
	return &Service{repo: repo, adapter: adapter, metrics: metrics, cfg: cfg, now: time.Now}
}

func (s *Service) WithClock(now func() time.Time) *Service {
	s.now = now
	return s
}

// Metrics exposes the metric set to the HTTP layer (webhook sig counter).
func (s *Service) Metrics() *Metrics { return s.metrics }

type CreateIntentInput struct {
	OrderNo        string
	ExpectedAmount string
	Provider       string
}

// CreateIntent is idempotent by order_no (uq_intent_order): a replay
// returns the current intent unchanged.
func (s *Service) CreateIntent(ctx context.Context, input CreateIntentInput) (domain.PaymentIntent, error) {
	if input.OrderNo == "" || input.ExpectedAmount == "" || !domain.ValidProvider(input.Provider) {
		return domain.PaymentIntent{}, domain.ErrValidation
	}
	if _, ok := domain.ParseDecimal(input.ExpectedAmount); !ok {
		return domain.PaymentIntent{}, domain.ErrValidation
	}
	if existing, err := s.repo.IntentByOrderNo(ctx, input.OrderNo); err == nil {
		return existing, nil
	} else if !errors.Is(err, domain.ErrNotFound) {
		return domain.PaymentIntent{}, err
	}

	if input.Provider == domain.ProviderWechatVMQ {
		return s.createCNYIntent(ctx, input)
	}
	return s.createUSDTIntent(ctx, input)
}

// createCNYIntent: tx1 inserts created (no lock — expected is decided by
// the provider's reallyPrice), createOrder runs outside any tx with the
// payId retry discipline, tx2 registers reallyPrice + CNY lock + event.
func (s *Service) createCNYIntent(ctx context.Context, input CreateIntentInput) (domain.PaymentIntent, error) {
	now := s.now().UTC()
	intent := domain.PaymentIntent{
		IntentID:       uuid.NewString(),
		OrderNo:        input.OrderNo,
		Provider:       domain.ProviderWechatVMQ,
		ExpectedAmount: input.ExpectedAmount,
		State:          domain.IntentStateCreated,
		ExpiresAt:      now.Add(s.cfg.IntentTTLCNY),
		CreatedAt:      now,
	}
	if err := s.repo.InsertIntent(ctx, intent); err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return s.repo.IntentByOrderNo(ctx, input.OrderNo)
		}
		return domain.PaymentIntent{}, err
	}

	// Outside-tx provider call; retries never reuse a payId (§1.7 (b)).
	attempt := 1
	payID := fmt.Sprintf("%s-%d", intent.IntentID, attempt)
	result, err := s.adapter.CreateOrder(ctx, payID, input.ExpectedAmount)
	if err != nil && provider.IsRetryable(err) {
		attempt++
		payID = fmt.Sprintf("%s-%d", intent.IntentID, attempt)
		result, err = s.adapter.CreateOrder(ctx, payID, input.ExpectedAmount)
	}
	if err != nil {
		return domain.PaymentIntent{}, s.failProvision(ctx, intent, attempt, err)
	}

	expiresAt := result.ExpiresAt
	if expiresAt.IsZero() {
		expiresAt = now.Add(s.cfg.IntentTTLCNY)
	}
	finished, err := s.repo.FinishProvision(ctx, intent.IntentID, repository.ProvisionUpdate{
		ProviderRef:     payID,
		ProviderOrderID: result.ProviderOrderID,
		ExpectedAmount:  result.ReallyPrice,
		ExpiresAt:       expiresAt,
		PayInfo: domain.PayInfo{
			PayAmount: result.ReallyPrice,
			QR:        result.PayURL,
			IsAuto:    result.IsAuto,
			ExpiresAt: expiresAt,
		},
		Attempts:      attempt,
		InsertCNYLock: true,
	}, s.now().UTC())
	if err != nil {
		return domain.PaymentIntent{}, s.failProvision(ctx, intent, attempt, err)
	}
	s.metrics.IntentCreated(domain.ProviderWechatVMQ)
	return finished, nil
}

// createUSDTIntent: tx1 allocates the δ slot (base = round(rmb/fx, 6dp),
// δ ∈ 1..999 µUSDT with 24h release grace) together with the intent and
// held lock; BTCPay invoicing runs outside the tx.
func (s *Service) createUSDTIntent(ctx context.Context, input CreateIntentInput) (domain.PaymentIntent, error) {
	base, err := domain.USDTBase(input.ExpectedAmount, s.cfg.FXUSDTCNY)
	if err != nil {
		return domain.PaymentIntent{}, domain.ErrValidation
	}
	now := s.now().UTC()
	intent := domain.PaymentIntent{
		IntentID:  uuid.NewString(),
		OrderNo:   input.OrderNo,
		Provider:  domain.ProviderUSDTBTCPay,
		State:     domain.IntentStateCreated,
		ExpiresAt: now.Add(s.cfg.IntentTTLUSDT),
		CreatedAt: now,
	}
	intent, err = s.repo.InsertIntentWithUSDTLock(ctx, intent, base, s.cfg.AmountLockGrace)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return s.repo.IntentByOrderNo(ctx, input.OrderNo)
		}
		if errors.Is(err, domain.ErrAmountSlotExhausted) {
			s.metrics.SlotExhausted()
		}
		return domain.PaymentIntent{}, err
	}

	result, err := s.adapter.CreateInvoice(ctx, provider.CreateInvoiceRequest{
		IntentID:          intent.IntentID,
		OrderNo:           intent.OrderNo,
		Amount:            intent.ExpectedAmount,
		ExpirationMinutes: int(s.cfg.IntentTTLUSDT.Minutes()),
		SpeedPolicy:       s.cfg.SpeedPolicy,
	})
	if err != nil {
		return domain.PaymentIntent{}, s.failProvision(ctx, intent, 1, err)
	}
	expiresAt := result.ExpiresAt
	if expiresAt.IsZero() {
		expiresAt = intent.ExpiresAt
	}
	finished, err := s.repo.FinishProvision(ctx, intent.IntentID, repository.ProvisionUpdate{
		ProviderRef: result.InvoiceID,
		ExpiresAt:   expiresAt,
		PayInfo: domain.PayInfo{
			PayAmount:    intent.ExpectedAmount,
			CheckoutLink: result.CheckoutLink,
			ExpiresAt:    expiresAt,
		},
		Attempts: 1,
	}, s.now().UTC())
	if err != nil {
		return domain.PaymentIntent{}, s.failProvision(ctx, intent, 1, err)
	}
	s.metrics.IntentCreated(domain.ProviderUSDTBTCPay)
	return finished, nil
}

// failProvision is the P5 failure path: failed_provision + lock release;
// no PaymentIntentExpired (commerce's own sweep closes the order).
func (s *Service) failProvision(ctx context.Context, intent domain.PaymentIntent, attempts int, cause error) error {
	if err := s.repo.FailProvision(ctx, intent.IntentID, attempts, s.now().UTC()); err != nil {
		return err
	}
	s.metrics.FailedProvision(intent.Provider)
	return fmt.Errorf("%w: %v", domain.ErrProviderUnavailable, cause)
}

func (s *Service) Intent(ctx context.Context, intentID string) (domain.PaymentIntent, error) {
	if intentID == "" {
		return domain.PaymentIntent{}, domain.ErrValidation
	}
	return s.repo.IntentByID(ctx, intentID)
}

func (s *Service) IntentLock(ctx context.Context, intentID string) (*repository.AmountLockView, error) {
	return s.repo.IntentLock(ctx, intentID)
}

// ApplyProviderPaid is the metric-instrumented settle-once entrypoint.
func (s *Service) ApplyProviderPaid(ctx context.Context, providerName, providerRef, paid, source, rawHash string) (repository.ApplyResult, error) {
	result, err := s.repo.ApplyProviderPaid(ctx, providerName, providerRef, paid, source, rawHash, s.now().UTC())
	if err != nil {
		return result, err
	}
	switch result.Decision.Outcome {
	case domain.OutcomeSettled:
		s.metrics.Settled(providerName)
		if source == "poll" {
			s.metrics.PollSettled(providerName)
		}
	case domain.OutcomeQuarantined:
		s.metrics.Quarantined(providerName, result.Decision.MismatchKind)
		if source == "poll" {
			s.metrics.PollQuarantined(providerName, result.Decision.MismatchKind)
		}
	}
	return result, nil
}

// SweepIntentsOnce expires created/processing intents past expires_at,
// releasing locks and emitting PaymentIntentExpired per intent.
func (s *Service) SweepIntentsOnce(ctx context.Context) (int, error) {
	now := s.now().UTC()
	ids, err := s.repo.DueIntentIDs(ctx, now, 100)
	if err != nil {
		return 0, err
	}
	count := 0
	for _, id := range ids {
		if _, changed, err := s.repo.ExpireIntent(ctx, id, now); err == nil && changed {
			count++
		}
	}
	s.metrics.IntentExpired(count)
	return count, nil
}

func (s *Service) ListQuarantine(ctx context.Context, q ListQuery) ([]domain.PaymentIntent, error) {
	if q.Limit <= 0 {
		q.Limit = 20
	}
	return s.repo.ListQuarantine(ctx, q.Cursor, q.Limit)
}

func (s *Service) MarkReviewed(ctx context.Context, intentID string) (domain.PaymentIntent, error) {
	if intentID == "" {
		return domain.PaymentIntent{}, domain.ErrValidation
	}
	return s.repo.MarkReviewed(ctx, intentID, s.now().UTC())
}
