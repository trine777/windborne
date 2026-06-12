// Package repository defines the Commerce persistence port. Each method
// is one atomic unit of work: state change + outbox event commit in the
// same transaction (migration_plan §2, event_wire_spec §3).
package repository

import (
	"context"
	"time"

	"github.com/windborne/backend/internal/commerce/domain"
	"github.com/windborne/backend/internal/shared/httpapi"
)

type ListQuery struct {
	AccountID string
	Status    string
	Cursor    *httpapi.Cursor
	Limit     int // implementations return up to Limit+1 rows for paging
}

type MarkPaidResult struct {
	Order        domain.Order
	PaidNow      bool
	FulfilledNow bool
}

type Repository interface {
	// SeedProducts idempotently inserts the fixed v0.2 catalogue.
	SeedProducts(ctx context.Context, products []domain.Product) error
	Product(ctx context.Context, id string) (domain.Product, error)

	// InsertPlacedOrder is tx1 of the order chain: the bare placed row
	// (no pay_info, no event) so a provider failure leaves a sweepable
	// placed order (payment_integration_spec P5).
	InsertPlacedOrder(ctx context.Context, order domain.Order) error
	// AttachPayInfo is tx2: pay_info + intent linkage + OrderPlaced outbox.
	AttachPayInfo(ctx context.Context, orderNo, intentID string, payInfo domain.PayInfo, now time.Time) (domain.Order, error)

	Order(ctx context.Context, orderNo string) (domain.Order, error)

	// MarkPaidFulfilled runs mark-paid + fulfill-once in one tx,
	// emitting OrderFulfilled (D7 shape) exactly once per order.
	MarkPaidFulfilled(ctx context.Context, orderNo string, now time.Time) (MarkPaidResult, error)

	// ExpireOrder flips placed -> expired (PaymentIntentExpired consumer).
	ExpireOrder(ctx context.Context, orderNo string, now time.Time) (domain.Order, bool, error)
	// SweepExpired is the backstop sweep: placed orders older than
	// `before` flip to expired; returns how many flipped.
	SweepExpired(ctx context.Context, before, now time.Time, limit int) (int, error)

	PaidOrderByAsset(ctx context.Context, accountID, assetRef string) (domain.Order, error)
	ListOrders(ctx context.Context, q ListQuery) ([]domain.Order, error)
}
