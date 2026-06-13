// Package provider implements the external payment adapters
// (payment_integration_spec §1 V免签, §2 BTCPay) behind one interface,
// plus a Mock for dev/test.
package provider

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// CreateOrderResult is the VMQ createOrder data subset the adapter must
// extract (§1.1; reallyPrice keeps the provider literal).
type CreateOrderResult struct {
	ProviderOrderID string // VMQ cloud orderId (opaque string)
	ReallyPrice     string // exact amount the user must pay (literal)
	PayURL          string // QR content string
	IsAuto          int
	ExpiresAt       time.Time // date + timeOut*60s
}

// VMQ getOrder states (§1.2): -1 expired/closed, 0 waiting,
// 1 paid+notified, 2 paid but notify failed. Paid == state 1 or 2.
type OrderStatus struct {
	State       int
	ReallyPrice string
}

func (s OrderStatus) Paid() bool { return s.State == 1 || s.State == 2 }

type CreateInvoiceRequest struct {
	IntentID          string
	OrderNo           string
	Amount            string // 6dp decimal string (base+δ)
	ExpirationMinutes int
	SpeedPolicy       string
}

type CreateInvoiceResult struct {
	InvoiceID    string
	CheckoutLink string
	ExpiresAt    time.Time
}

// InvoiceStatus is the §2.5 authoritative paid-amount/status read-back.
type InvoiceStatus struct {
	Status           string // New|Processing|Expired|Invalid|Settled
	AdditionalStatus string // None|PaidLate|PaidPartial|Marked|Invalid|PaidOver
	PaidAmount       string
}

// Adapter is the outbound provider port. The VMQ rail uses
// CreateOrder/GetOrder, the BTCPay rail CreateInvoice/GetInvoice.
type Adapter interface {
	CreateOrder(ctx context.Context, payID, price string) (CreateOrderResult, error)
	GetOrder(ctx context.Context, providerOrderID string) (OrderStatus, error)
	CreateInvoice(ctx context.Context, req CreateInvoiceRequest) (CreateInvoiceResult, error)
	GetInvoice(ctx context.Context, invoiceID string) (InvoiceStatus, error)
}

// CNYAmountLocker is the optional capability a CNY-rail adapter implements
// to declare whether its intents need the (currency, locked_amount) held
// uniqueness lock. V免签 (VMQ) requires it because it disambiguates payers
// by the CNY 尾差; the official 微信支付 Native rail does not, because
// out_trade_no already identifies each order uniquely. Adapters that do not
// implement it default to requiring the lock (the historical CNY behaviour).
type CNYAmountLocker interface {
	NeedsCNYAmountLock() bool
}

// Error classifies provider failures for the P5 retry discipline:
// Retryable errors get exactly one in-request retry with a fresh payId.
type Error struct {
	Retryable bool
	Msg       string
}

func (e *Error) Error() string { return fmt.Sprintf("provider error: %s", e.Msg) }

func IsRetryable(err error) bool {
	var pe *Error
	return errors.As(err, &pe) && pe.Retryable
}
