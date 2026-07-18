// Package usecase orchestrates the Commerce order chain: place ->
// sync payment intent (outside tx) -> pay_info write-back, the
// PaymentSettled/PaymentIntentExpired consumers, fulfil-once, and the
// backstop expire sweep (api_spec §2, payment_integration_spec P5).
package usecase

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/windborne/backend/internal/commerce/domain"
	"github.com/windborne/backend/internal/commerce/repository"
	"github.com/windborne/backend/internal/shared/pricing"
)

// IntentResult is what payment POST /internal/intents 201 carries back.
type IntentResult struct {
	IntentID  string
	PayInfo   domain.PayInfo
	ExpiresAt time.Time
}

// IntentCreateError classifies the P5 failure path for the
// intent_create_errors_total{reason} metric.
type IntentCreateError struct {
	Reason string // slot_exhausted | provider_unavailable
	Cause  error
}

func (e *IntentCreateError) Error() string {
	return fmt.Sprintf("create intent failed (%s): %v", e.Reason, e.Cause)
}

func (e *IntentCreateError) Unwrap() error { return e.Cause }

// PaymentIntents is the sync Commerce->Payment port (internalclient REST).
type PaymentIntents interface {
	CreateIntent(ctx context.Context, orderNo, expectedAmount, provider string) (IntentResult, error)
}

type Service struct {
	repo        repository.Repository
	payments    PaymentIntents
	metrics     *Metrics
	now         func() time.Time
	expireAfter time.Duration // placed-order max age before backstop expiry
}

const (
	// DefaultExpireSlack is added on top of the intent TTL upper bound
	// before the backstop sweep expires a placed order.
	DefaultExpireSlack = 5 * time.Minute
	sweepBatchSize     = 200
)

func New(repo repository.Repository, payments PaymentIntents, metrics *Metrics, expireAfter time.Duration) *Service {
	if expireAfter <= 0 {
		expireAfter = 30*time.Minute + DefaultExpireSlack
	}
	return &Service{repo: repo, payments: payments, metrics: metrics, now: time.Now, expireAfter: expireAfter}
}

func (s *Service) WithClock(now func() time.Time) *Service {
	s.now = now
	return s
}

type CreateOrderInput struct {
	AccountID string
	ProductID string
	Provider  string
	// Amount is an optional user-chosen recharge amount (decimal RMB
	// string). It is honoured only for credits_pack products: the order
	// is priced at this amount instead of the product's fixed price, and
	// the settle-time credit ladder (shared/pricing) computes credits
	// authoritatively from it. Empty = use the product's fixed price
	// (backward-compatible with the fixed-tier SKUs). For any non
	// credits_pack product a non-empty Amount is rejected (tamper guard).
	Amount string
}

// PreviewRecharge returns the authoritative quote (credits, discount
// label, forge count) for a custom recharge amount without placing an
// order. It is the single source the wallet UI reads so the discount
// economics never live in two places.
func (s *Service) PreviewRecharge(amountRMB string) (pricing.Quote, error) {
	return pricing.PreviewRecharge(amountRMB)
}

func (s *Service) Product(ctx context.Context, id string) (domain.Product, error) {
	if id == "" {
		return domain.Product{}, domain.ErrValidation
	}
	product, err := s.repo.Product(ctx, id)
	if err != nil {
		return domain.Product{}, err
	}
	if !product.Purchasable {
		// Delisted products are indistinguishable from missing (api_spec O4).
		return domain.Product{}, domain.ErrProductDelisted
	}
	return product, nil
}

// CreateOrder runs the order chain. tx1 persists the bare placed order,
// the payment intent call happens outside any tx, and tx2 attaches
// pay_info + intent_id and emits OrderPlaced. A provider failure leaves
// the placed order for the expire sweep and surfaces 503 (P5).
func (s *Service) CreateOrder(ctx context.Context, input CreateOrderInput) (domain.Order, error) {
	if input.AccountID == "" || input.ProductID == "" || !domain.ValidProvider(input.Provider) {
		return domain.Order{}, domain.ErrValidation
	}
	product, err := s.Product(ctx, input.ProductID)
	if err != nil {
		return domain.Order{}, err
	}
	// Resolve the order amount: a custom amount is allowed only for the
	// credits_pack recharge SKU and is server-validated against the
	// pricing bounds. The discount/credits are never client-supplied —
	// they are derived from this amount at settle time (shared/pricing).
	amount := domain.NormalizeAmount(product.Price)
	// TEST HOOK (revertable, default-off): override the nail-pack CHARGE amount
	// for an end-to-end payment walkthrough without touching the catalogue
	// price or the grant (Snapshot keeps the full product, so the buyer still
	// receives the real pack). Inert unless PAYMENT_TEST_NAILPACK_PRICE_RMB is
	// set (e.g. "5.00"); unset = real ¥5000 price. Only the nail_pack SKU,
	// and only in the explicit dev environment. Unknown or misspelled
	// environments fail closed at the catalogue price.
	if product.Kind == domain.ProductKindNailPack &&
		strings.EqualFold(strings.TrimSpace(os.Getenv("ENV")), "dev") {
		if tp := strings.TrimSpace(os.Getenv("PAYMENT_TEST_NAILPACK_PRICE_RMB")); tp != "" {
			amount = domain.NormalizeAmount(tp)
		}
	}
	if input.Amount != "" {
		if product.Kind != domain.ProductKindCreditsPack {
			return domain.Order{}, domain.ErrValidation
		}
		fen, verr := pricing.ValidateRechargeAmountFen(input.Amount)
		if verr != nil {
			return domain.Order{}, domain.ErrValidation
		}
		amount = domain.NormalizeAmount(fmt.Sprintf("%d.%02d", fen/100, fen%100))
	}
	now := s.now().UTC()
	order := domain.Order{
		OrderNo:   domain.NewOrderNo(),
		AccountID: input.AccountID,
		ProductID: product.ID,
		Kind:      product.Kind,
		Status:    domain.OrderStatusPlaced,
		Amount:    amount,
		Currency:  product.Currency,
		Snapshot:  product,
		CreatedAt: now,
	}
	if err := s.repo.InsertPlacedOrder(ctx, order); err != nil {
		return domain.Order{}, err
	}

	result, err := s.payments.CreateIntent(ctx, order.OrderNo, order.Amount, input.Provider)
	if err != nil {
		reason := "provider_unavailable"
		var intentErr *IntentCreateError
		if errors.As(err, &intentErr) {
			reason = intentErr.Reason
		}
		s.metrics.IntentCreateError(reason)
		return domain.Order{}, fmt.Errorf("%w: %v", domain.ErrProviderUnavailable, err)
	}

	order, err = s.repo.AttachPayInfo(ctx, order.OrderNo, result.IntentID, result.PayInfo, s.now().UTC())
	if err != nil {
		return domain.Order{}, err
	}
	s.metrics.OrderPlaced(order.Kind)
	return order, nil
}

func (s *Service) Order(ctx context.Context, accountID, orderNo string) (domain.Order, error) {
	if accountID == "" || orderNo == "" {
		return domain.Order{}, domain.ErrValidation
	}
	order, err := s.repo.Order(ctx, orderNo)
	if err != nil {
		return domain.Order{}, err
	}
	if order.AccountID != accountID {
		return domain.Order{}, domain.ErrNotFound
	}
	if order.Status != domain.OrderStatusPlaced {
		order.PayInfo = nil // pay_info only surfaces while placed (B1)
	}
	return order, nil
}

// MarkPaid is the settle entrypoint (PaymentSettled consumer and the
// internal mark-paid endpoint): mark-paid + fulfil-once in one tx.
// paidAmount is accepted for audit logging only; for the USDT rail it is
// denominated in USDT and cannot be compared to the CNY order amount.
func (s *Service) MarkPaid(ctx context.Context, orderNo, paidAmount string) (domain.Order, error) {
	if orderNo == "" {
		return domain.Order{}, domain.ErrValidation
	}
	_ = paidAmount
	result, err := s.repo.MarkPaidFulfilled(ctx, orderNo, s.now().UTC())
	if err != nil {
		return domain.Order{}, err
	}
	if result.PaidNow {
		s.metrics.OrderPaid()
	}
	if result.FulfilledNow {
		exitKind := domain.FulfilKindCredits
		if result.Order.Kind == domain.ProductKindNailPack {
			exitKind = domain.FulfilKindFile
		}
		s.metrics.OrderFulfilled(exitKind)
		if result.Order.PaidAt != nil && result.Order.FulfilledAt != nil {
			s.metrics.ObserveFulfillLag(result.Order.FulfilledAt.Sub(*result.Order.PaidAt))
		}
	}
	return result.Order, nil
}

// Expire handles PaymentIntentExpired: placed -> expired, anything else
// is a no-op (paid orders are never rolled back).
func (s *Service) Expire(ctx context.Context, orderNo string) (domain.Order, error) {
	if orderNo == "" {
		return domain.Order{}, domain.ErrValidation
	}
	order, changed, err := s.repo.ExpireOrder(ctx, orderNo, s.now().UTC())
	if err != nil {
		return domain.Order{}, err
	}
	if changed {
		s.metrics.OrderExpired(1)
	}
	return order, nil
}

// SweepExpiredOnce expires placed orders older than the intent TTL upper
// bound (backstop when PaymentIntentExpired was never observed).
func (s *Service) SweepExpiredOnce(ctx context.Context) (int, error) {
	now := s.now().UTC()
	count, err := s.repo.SweepExpired(ctx, now.Add(-s.expireAfter), now, sweepBatchSize)
	if err != nil {
		return 0, err
	}
	s.metrics.OrderExpired(count)
	return count, nil
}

func (s *Service) PaidOrderByAsset(ctx context.Context, accountID, assetRef string) (domain.AssetOrder, error) {
	if accountID == "" || assetRef == "" {
		return domain.AssetOrder{}, domain.ErrValidation
	}
	order, err := s.repo.PaidOrderByAsset(ctx, accountID, assetRef)
	if err != nil {
		return domain.AssetOrder{}, err
	}
	return domain.AssetOrder{OrderNo: order.OrderNo, Status: order.Status, PaidAt: order.PaidAt}, nil
}

func (s *Service) ListOrders(ctx context.Context, q repository.ListQuery) ([]domain.Order, error) {
	if q.Limit <= 0 {
		q.Limit = 20
	}
	orders, err := s.repo.ListOrders(ctx, q)
	if err != nil {
		return nil, err
	}
	for i := range orders {
		orders[i].Snapshot = domain.Product{}
		orders[i].PayInfo = nil
	}
	return orders, nil
}
