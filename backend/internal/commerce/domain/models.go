// Package domain holds the Commerce BC aggregates and the pure pieces of
// the order state machine: placed -> paid -> fulfilled, placed -> expired
// (api_spec §2). Persistence and event wiring live in repository/usecase.
package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/windborne/backend/internal/shared/events"
)

const (
	ProductKindCreditsPack = "credits_pack"
	ProductKindNailPack    = "nail_pack"

	OrderStatusPlaced    = "placed"
	OrderStatusPaid      = "paid"
	OrderStatusFulfilled = "fulfilled"
	OrderStatusExpired   = "expired"

	// OrderFulfilled fulfilment-exit kinds (E8, event_wire_spec §5.2).
	FulfilKindCredits = "credits"
	FulfilKindFile    = "file"

	ProviderWechatVMQ  = "wechat_vmq"
	ProviderUSDTBTCPay = "usdt_btcpay"
	ProviderUSDTBSC    = "usdt_bsc"
)

var (
	ErrNotFound            = errors.New("commerce: not found")
	ErrProductDelisted     = errors.New("commerce: product delisted")
	ErrValidation          = errors.New("commerce: validation error")
	ErrProviderUnavailable = errors.New("commerce: payment provider unavailable")
)

type Product struct {
	ID          string         `json:"id"`
	Kind        string         `json:"kind"`
	Price       string         `json:"price"`
	Currency    string         `json:"currency"`
	AssetRef    string         `json:"asset_ref,omitempty"`
	GrantSpec   map[string]any `json:"grant_spec"`
	Purchasable bool           `json:"purchasable"`
}

// PayInfo is the unified cashier shape (api_spec §2 B1): pay_amount is the
// single source of the exact amount the user must pay.
type PayInfo struct {
	PayAmount    string    `json:"pay_amount"`
	QR           string    `json:"qr,omitempty"`
	CheckoutLink string    `json:"checkout_link,omitempty"`
	IsAuto       int       `json:"is_auto"`
	ExpiresAt    time.Time `json:"expires_at"`
}

type Order struct {
	OrderNo     string     `json:"order_no"`
	AccountID   string     `json:"-"`
	ProductID   string     `json:"-"`
	Kind        string     `json:"kind,omitempty"`
	Status      string     `json:"status"`
	Amount      string     `json:"amount"`
	Currency    string     `json:"currency"`
	Snapshot    Product    `json:"snapshot,omitempty"`
	PayInfo     *PayInfo   `json:"pay_info,omitempty"`
	IntentID    string     `json:"-"`
	CreatedAt   time.Time  `json:"at"`
	PaidAt      *time.Time `json:"paid_at,omitempty"`
	FulfilledAt *time.Time `json:"-"`
}

type AssetOrder struct {
	OrderNo string     `json:"order_no"`
	Status  string     `json:"status"`
	PaidAt  *time.Time `json:"paid_at,omitempty"`
}

func ValidProvider(provider string) bool {
	return provider == ProviderWechatVMQ || provider == ProviderUSDTBTCPay || provider == ProviderUSDTBSC
}

// FulfilledEvent maps the product dimension onto the E8 (D7) fulfilment
// exit: credits_pack -> {kind:credits, amount_rmb}, nail_pack ->
// {kind:file, asset_ref}; ref is always the order_no (consumer dedup anchor).
func FulfilledEvent(order Order) events.OrderFulfilled {
	evt := events.OrderFulfilled{
		AccountID: order.AccountID,
		Ref:       order.OrderNo,
	}
	switch order.Kind {
	case ProductKindNailPack:
		evt.Kind = FulfilKindFile
		assetRef := order.Snapshot.AssetRef
		evt.AssetRef = &assetRef
	default:
		evt.Kind = FulfilKindCredits
		amount := order.Amount
		evt.AmountRMB = &amount
	}
	return evt
}

// PlacedEvent builds the E7 payload from a freshly placed order.
func PlacedEvent(order Order) events.OrderPlaced {
	return events.OrderPlaced{
		OrderNo:   order.OrderNo,
		AccountID: order.AccountID,
		ProductID: order.ProductID,
		Kind:      order.Kind,
		Amount:    order.Amount,
		Currency:  order.Currency,
	}
}

// AggregateID derives the deterministic outbox aggregate uuid for a
// text business key (orders are keyed by order_no, outbox.aggregate_id
// is uuid; same key -> same uuid keeps per-aggregate relay ordering).
func AggregateID(businessKey string) string {
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("commerce:"+businessKey)).String()
}

// NewOrderNo mints the order business key.
func NewOrderNo() string {
	return "ORD-" + uuid.NewString()
}
