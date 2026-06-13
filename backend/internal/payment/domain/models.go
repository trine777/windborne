// Package domain holds the Payment BC model: intent + payout state
// machines, the settle-once decision, and decimal money helpers
// (payment_integration_spec P1-P5, §4.4, §5.5).
package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

const (
	ProviderWechatVMQ  = "wechat_vmq"
	ProviderUSDTBTCPay = "usdt_btcpay"
	// ProviderUSDTBSC is the self-hosted BSC rail (BEP-20 USDT, static
	// address pool + on-chain watcher; no external invoicing provider).
	// Future chains (ethereum/polygon) follow the same usdt_<chain> shape.
	ProviderUSDTBSC = "usdt_bsc"

	CurrencyCNY  = "CNY"
	CurrencyUSDT = "USDT"

	IntentStateCreated         = "created"
	IntentStateProcessing      = "processing"
	IntentStateSettled         = "settled"
	IntentStateExpired         = "expired"
	IntentStateMismatched      = "mismatched"
	IntentStateFailedProvision = "failed_provision"

	// mismatch_kind closed set (E12, payment_integration_spec X13).
	MismatchUnderpay        = "underpay"
	MismatchOverpay         = "overpay"
	MismatchWrongSlot       = "wrong_slot" // retained, not produced in v0.2
	MismatchLateAfterExpire = "late_after_expire"

	PayoutStateRequested = "requested"
	PayoutStateSigning   = "signing"
	PayoutStateBroadcast = "broadcast"
	PayoutStateConfirmed = "confirmed"
	PayoutStateFailed    = "failed"
	PayoutStateFrozen    = "frozen"
)

var (
	ErrNotFound              = errors.New("payment: not found")
	ErrValidation            = errors.New("payment: validation error")
	ErrAmountSlotExhausted   = errors.New("payment: amount slot exhausted")
	ErrProviderUnavailable   = errors.New("payment: provider unavailable")
	ErrInsufficientHotWallet = errors.New("payment: insufficient hot wallet balance")
	ErrStateConflict         = errors.New("payment: state transition not allowed")
)

// PayInfo is the unified cashier shape {pay_amount, qr?|checkout_link?,
// is_auto?, expires_at} (api_spec §2 B1, payment_integration_spec §1.7).
type PayInfo struct {
	PayAmount    string    `json:"pay_amount"`
	QR           string    `json:"qr,omitempty"`
	CheckoutLink string    `json:"checkout_link,omitempty"`
	IsAuto       int       `json:"is_auto,omitempty"`
	ExpiresAt    time.Time `json:"expires_at"`
	// Self-hosted chain rails (usdt_bsc): deposit address from the static
	// pool, chain tag for the cashier UI, and the watcher's scan floor.
	Address   string `json:"address,omitempty"`
	Chain     string `json:"chain,omitempty"`
	FromBlock uint64 `json:"from_block,omitempty"`
}

type PaymentIntent struct {
	IntentID          string     `json:"intent_id"`
	OrderNo           string     `json:"order_no"`
	Provider          string     `json:"provider"`
	ProviderRef       string     `json:"provider_ref,omitempty"`      // VMQ: our payId; BTCPay: invoiceId
	ProviderOrderID   string     `json:"provider_order_id,omitempty"` // VMQ cloud orderId (poll/close key)
	ProvisionAttempts int        `json:"provision_attempts,omitempty"`
	PayInfo           *PayInfo   `json:"pay_info,omitempty"`
	ExpectedAmount    string     `json:"expected_amount"`
	PaidAmount        string     `json:"paid_amount,omitempty"`
	MismatchKind      string     `json:"mismatch_kind,omitempty"`
	State             string     `json:"state"`
	ExpiresAt         time.Time  `json:"expires_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"-"`
	WebhookAttempts   int        `json:"webhook_attempts,omitempty"`
	RawEventHash      string     `json:"raw_event_hash,omitempty"`
	ReviewedAt        *time.Time `json:"reviewed_at,omitempty"`
}

// Currency derives the amount_lock currency from the provider rail.
func (i PaymentIntent) Currency() string {
	if i.Provider == ProviderUSDTBTCPay || i.Provider == ProviderUSDTBSC {
		return CurrencyUSDT
	}
	return CurrencyCNY
}

type Payout struct {
	PayoutNo      string    `json:"payout_no"`
	AccountID     string    `json:"-"`
	ToAddress     string    `json:"to_address,omitempty"`
	Chain         string    `json:"chain,omitempty"`
	Amount        string    `json:"amount,omitempty"`
	State         string    `json:"state"`
	TxHash        string    `json:"tx_hash,omitempty"`
	Confirmations int       `json:"confirmations"`
	Reason        string    `json:"reason,omitempty"`
	CreatedAt     time.Time `json:"-"`
}

func ValidProvider(provider string) bool {
	return provider == ProviderWechatVMQ || provider == ProviderUSDTBTCPay || provider == ProviderUSDTBSC
}

// AggregateID derives the deterministic outbox aggregate uuid for a
// payment business key (intent uuid passes through unchanged).
func AggregateID(businessKey string) string {
	if id, err := uuid.Parse(businessKey); err == nil {
		return id.String()
	}
	return uuid.NewSHA1(uuid.NameSpaceOID, []byte("payment:"+businessKey)).String()
}
