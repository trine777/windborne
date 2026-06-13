// Package usecase orchestrates the Payment BC: the CreateIntent chain
// (tx1 -> provider call outside tx -> tx2 write-back, P5), the single
// settle-once convergence point shared by webhooks and the poller, the
// intent TTL sweep, and the payout P1 state machine.
package usecase

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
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
	// Self-hosted BSC rail (BEP-20 USDT): static deposit-address pool and
	// the finality threshold for the watcher. The rail is enabled only
	// when a chain client is wired via WithBSC and the pool is non-empty.
	BSCAddresses     []string
	BSCConfirmations int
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
	if c.BSCConfirmations <= 0 {
		c.BSCConfirmations = 15 // ~45s on BSC (3s blocks), effectively final
	}
}

// BSCChain is the read-only chain port the usdt_bsc watcher needs
// (implemented by provider.BSC; mocked in tests).
type BSCChain interface {
	BlockNumber(ctx context.Context) (uint64, error)
	USDTTransfersTo(ctx context.Context, addr string, fromBlock, toBlock uint64) ([]provider.ERC20Transfer, error)
}

type Service struct {
	repo    repository.Repository
	adapter provider.Adapter
	bsc     BSCChain // nil = usdt_bsc rail disabled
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

// WithBSC enables the self-hosted BSC rail (chain client + non-empty
// cfg.BSCAddresses pool required; otherwise CreateIntent answers 503).
func (s *Service) WithBSC(chain BSCChain) *Service {
	s.bsc = chain
	return s
}

// BSCEnabled reports whether the usdt_bsc rail can provision intents.
func (s *Service) BSCEnabled() bool {
	return s.bsc != nil && len(s.cfg.BSCAddresses) > 0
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

	switch input.Provider {
	case domain.ProviderWechatVMQ:
		return s.createCNYIntent(ctx, input)
	case domain.ProviderUSDTBSC:
		return s.createBSCIntent(ctx, input)
	default:
		return s.createUSDTIntent(ctx, input)
	}
}

// createCNYIntent: tx1 inserts created (no lock — expected is decided by
// the provider's reallyPrice), createOrder runs outside any tx with the
// payId retry discipline, tx2 registers reallyPrice + event and, on the
// V免签 rail only, the CNY amount lock (the official 微信支付 Native rail
// disambiguates orders by out_trade_no and skips it, so concurrent
// same-amount intents never collide).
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
	payID := cnyPayID(intent.IntentID, attempt)
	result, err := s.adapter.CreateOrder(ctx, payID, input.ExpectedAmount)
	if err != nil && provider.IsRetryable(err) {
		attempt++
		payID = cnyPayID(intent.IntentID, attempt)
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
		InsertCNYLock: s.cnyRailNeedsLock(),
	}, s.now().UTC())
	if err != nil {
		return domain.PaymentIntent{}, s.failProvision(ctx, intent, attempt, err)
	}
	s.metrics.IntentCreated(domain.ProviderWechatVMQ)
	return finished, nil
}

// cnyRailNeedsLock reports whether the wired CNY adapter requires the
// (currency, locked_amount) held lock. V免签 (VMQ) does; the official
// 微信支付 Native rail does not. Adapters that do not declare the
// capability default to needing it (the historical CNY behaviour).
func (s *Service) cnyRailNeedsLock() bool {
	if r, ok := s.adapter.(provider.CNYAmountLocker); ok {
		return r.NeedsCNYAmountLock()
	}
	return true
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

// createBSCIntent: self-hosted BSC rail (no external invoicing). tx1
// allocates the same δ slot plus an exclusive pool deposit address;
// the only external call is eth_blockNumber to pin the watcher's scan
// floor (failure follows the P5 failed_provision path); tx2 finalises
// pay_info {pay_amount, address, chain, from_block}. provider_ref =
// intent_id (the settle-once lookup key — there is no provider-side id).
func (s *Service) createBSCIntent(ctx context.Context, input CreateIntentInput) (domain.PaymentIntent, error) {
	if !s.BSCEnabled() {
		return domain.PaymentIntent{}, fmt.Errorf("%w: bsc rail not configured", domain.ErrProviderUnavailable)
	}
	base, err := domain.USDTBase(input.ExpectedAmount, s.cfg.FXUSDTCNY)
	if err != nil {
		return domain.PaymentIntent{}, domain.ErrValidation
	}
	now := s.now().UTC()
	intent := domain.PaymentIntent{
		IntentID:  uuid.NewString(),
		OrderNo:   input.OrderNo,
		Provider:  domain.ProviderUSDTBSC,
		State:     domain.IntentStateCreated,
		ExpiresAt: now.Add(s.cfg.IntentTTLUSDT),
		CreatedAt: now,
	}
	intent, address, err := s.repo.InsertIntentWithBSCAddress(ctx, intent, base, s.cfg.AmountLockGrace, s.cfg.BSCAddresses)
	if err != nil {
		if errors.Is(err, repository.ErrDuplicate) {
			return s.repo.IntentByOrderNo(ctx, input.OrderNo)
		}
		if errors.Is(err, domain.ErrAmountSlotExhausted) {
			s.metrics.SlotExhausted()
		}
		return domain.PaymentIntent{}, err
	}

	// Outside-tx chain read: scan floor for the watcher. A payment can
	// only arrive after the user sees the address, so the current tip is
	// a safe lower bound (minus a small reorg cushion).
	tip, err := s.bsc.BlockNumber(ctx)
	if err != nil {
		return domain.PaymentIntent{}, s.failProvision(ctx, intent, 1, err)
	}
	fromBlock := uint64(0)
	if tip > bscScanCushion {
		fromBlock = tip - bscScanCushion
	}
	finished, err := s.repo.FinishProvision(ctx, intent.IntentID, repository.ProvisionUpdate{
		ProviderRef: intent.IntentID,
		ExpiresAt:   intent.ExpiresAt,
		PayInfo: domain.PayInfo{
			PayAmount: intent.ExpectedAmount,
			Address:   address,
			Chain:     "bsc",
			FromBlock: fromBlock,
			ExpiresAt: intent.ExpiresAt,
		},
		Attempts: 1,
	}, s.now().UTC())
	if err != nil {
		return domain.PaymentIntent{}, s.failProvision(ctx, intent, 1, err)
	}
	s.metrics.IntentCreated(domain.ProviderUSDTBSC)
	return finished, nil
}

// bscScanCushion absorbs minor tip drift between RPC nodes so a payment
// broadcast seconds after provisioning is never below the scan floor.
const bscScanCushion = uint64(10)

// cnyPayID derives the CNY-rail merchant order id (VMQ payId / 微信支付
// out_trade_no) from the intent uuid + attempt. The official rail caps
// out_trade_no at 32 chars with charset [0-9A-Za-z_\-|*], so the uuid is
// base64url-flattened (22 chars) instead of hex-with-dashes (36).
func cnyPayID(intentID string, attempt int) string {
	id, err := uuid.Parse(intentID)
	if err != nil {
		return fmt.Sprintf("%s-%d", intentID, attempt)
	}
	return base64.RawURLEncoding.EncodeToString(id[:]) + "-" + strconv.Itoa(attempt)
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
