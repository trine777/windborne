// Package repository persists the Payment BC (payment_db, migration
// payment-0001/0002): payment_intents, amount_locks, payouts,
// hot_wallet_ledger, idempotency_keys, outbox.
package repository

import (
	"context"
	"errors"
	"time"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/shared/httpapi"
)

// ErrDuplicate signals a unique-key collision (uq_intent_order); callers
// re-fetch and replay (body:order_no idempotency).
var ErrDuplicate = errors.New("payment repository: duplicate key")

// ProvisionUpdate is the tx2 write-back after a successful provider call
// (payment_integration_spec §1.7 step (c)).
type ProvisionUpdate struct {
	ProviderRef     string
	ProviderOrderID string
	ExpectedAmount  string // CNY: reallyPrice; "" keeps the existing value (USDT)
	ExpiresAt       time.Time
	PayInfo         domain.PayInfo
	Attempts        int
	InsertCNYLock   bool // CNY rail registers the lock at tx2 (locked_amount = reallyPrice)
}

// ApplyResult carries the settle-once outcome plus the refreshed row.
type ApplyResult struct {
	Intent   domain.PaymentIntent
	Decision domain.SettleDecision
}

// AmountLockView is the ops read of an intent's lock.
type AmountLockView struct {
	Currency     string     `json:"currency"`
	LockedAmount string     `json:"locked_amount"`
	State        string     `json:"state"`
	ReleasedAt   *time.Time `json:"released_at,omitempty"`
}

type Repository interface {
	// InsertIntent is tx1 of the CNY rail (state=created, no lock yet).
	InsertIntent(ctx context.Context, intent domain.PaymentIntent) error
	// InsertIntentWithUSDTLock is tx1 of the USDT rail: δ slot allocation
	// (1..999 µUSDT above base, skipping held slots and slots released
	// within the grace window) + intent + held lock, one serializable tx.
	// Empty slot set -> domain.ErrAmountSlotExhausted.
	InsertIntentWithUSDTLock(ctx context.Context, intent domain.PaymentIntent, base string, grace time.Duration) (domain.PaymentIntent, error)
	// InsertIntentWithBSCAddress is tx1 of the self-hosted BSC rail: the
	// same δ allocation plus exclusive deposit-address assignment from the
	// static pool (an address held by another in-flight usdt_bsc intent is
	// skipped; the chosen address is persisted in pay_info at tx1 so the
	// exclusion is visible to concurrent allocations). Pool exhausted ->
	// domain.ErrAmountSlotExhausted (same 503-busy semantics).
	InsertIntentWithBSCAddress(ctx context.Context, intent domain.PaymentIntent, base string, grace time.Duration, pool []string) (domain.PaymentIntent, string, error)

	IntentByOrderNo(ctx context.Context, orderNo string) (domain.PaymentIntent, error)
	IntentByID(ctx context.Context, intentID string) (domain.PaymentIntent, error)

	// FinishProvision is tx2 (success): created -> processing with
	// provider_ref / pay_info / expires_at + PaymentIntentCreated outbox.
	FinishProvision(ctx context.Context, intentID string, upd ProvisionUpdate, now time.Time) (domain.PaymentIntent, error)
	// FailProvision is tx2' (failure): created -> failed_provision +
	// release held locks; no PaymentIntentExpired is emitted (P5).
	FailProvision(ctx context.Context, intentID string, attempts int, now time.Time) error

	// ApplyProviderPaid is the single settle-once convergence point
	// (§5.5) keyed by (provider, provider_ref). source=="webhook" also
	// bumps webhook_attempts and stores rawEventHash.
	ApplyProviderPaid(ctx context.Context, provider, providerRef, paid, source, rawEventHash string, now time.Time) (ApplyResult, error)
	// MarkProcessingByRef records payment-in-flight (created->processing).
	MarkProcessingByRef(ctx context.Context, provider, providerRef string, now time.Time) (bool, error)
	// ExpireIntent flips created/processing -> expired, releases locks
	// and emits PaymentIntentExpired.
	ExpireIntent(ctx context.Context, intentID string, now time.Time) (domain.PaymentIntent, bool, error)
	ExpireIntentByRef(ctx context.Context, provider, providerRef string, now time.Time) (domain.PaymentIntent, bool, error)
	// DueIntentIDs lists created/processing intents past expires_at.
	DueIntentIDs(ctx context.Context, now time.Time, limit int) ([]string, error)
	// PollCandidates is the §5.2 main scan face (in-flight, provisioned).
	PollCandidates(ctx context.Context, limit int) ([]domain.PaymentIntent, error)
	// LateWatchCandidates is the §5.2 USDT late-payment watch face.
	LateWatchCandidates(ctx context.Context, now time.Time, window time.Duration, limit int) ([]domain.PaymentIntent, error)

	// MarkReviewed stamps reviewed_at on a mismatched intent (§9.2).
	MarkReviewed(ctx context.Context, intentID string, now time.Time) (domain.PaymentIntent, error)
	ListQuarantine(ctx context.Context, cursor *httpapi.Cursor, limit int) ([]domain.PaymentIntent, error)
	IntentLock(ctx context.Context, intentID string) (*AmountLockView, error)

	// InsertPayout runs the hot-wallet preflight and the insert in one
	// serializable tx; replay by payout_no returns (existing, false).
	InsertPayout(ctx context.Context, payout domain.Payout, now time.Time) (domain.Payout, bool, error)
	Payout(ctx context.Context, payoutNo string) (domain.Payout, error)
	// ConfirmPayout: requested/signing/broadcast -> confirmed + hot
	// wallet debit (uq_hotwallet_ref idempotent) + PayoutConfirmed.
	// Replay on confirmed is a no-op; frozen/failed -> ErrStateConflict.
	ConfirmPayout(ctx context.Context, payoutNo string, confirmations int, now time.Time) (domain.Payout, bool, error)
	FreezePayout(ctx context.Context, payoutNo, reason string, now time.Time) (domain.Payout, error)
	FailPayout(ctx context.Context, payoutNo, reason string, now time.Time) (domain.Payout, error)
	ListPayouts(ctx context.Context, state string, cursor *httpapi.Cursor, limit int) ([]domain.Payout, error)
	// HotWalletAvailable = SUM(ledger.delta) - SUM(in-flight payouts).
	HotWalletAvailable(ctx context.Context) (string, error)
}
