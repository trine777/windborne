// Package events is the codegen of event_wire_spec.md: D1 subject
// mapping plus the authoritative E1-E27 payload structs (§5 closed sets).
package events

import (
	"strings"
	"time"
	"unicode"
)

const (
	OwnerAccount     = "account"
	OwnerCommerce    = "commerce"
	OwnerPayment     = "payment"
	OwnerEntitlement = "entitlement"
	OwnerForge       = "forge"
)

// Event type names (E1-E27, event_wire_spec §1).
const (
	EventAccountRegistered       = "AccountRegistered"       // E1
	EventIdentityLinked          = "IdentityLinked"          // E2
	EventWalletCredited          = "WalletCredited"          // E3
	EventCreditsReserved         = "CreditsReserved"         // E4
	EventCreditsCommitted        = "CreditsCommitted"        // E5
	EventCreditsReleased         = "CreditsReleased"         // E6
	EventOrderPlaced             = "OrderPlaced"             // E7
	EventOrderFulfilled          = "OrderFulfilled"          // E8
	EventPaymentIntentCreated    = "PaymentIntentCreated"    // E9
	EventPaymentSettled          = "PaymentSettled"          // E10
	EventPaymentIntentExpired    = "PaymentIntentExpired"    // E11
	EventPaymentAmountMismatched = "PaymentAmountMismatched" // E12
	EventPayoutRequested         = "PayoutRequested"         // E13
	EventPayoutBroadcast         = "PayoutBroadcast"         // E14
	EventPayoutConfirmed         = "PayoutConfirmed"         // E15
	EventPayoutFailed            = "PayoutFailed"            // E16
	EventPayoutFrozen            = "PayoutFrozen"            // E17
	EventAssetGranted            = "AssetGranted"            // E18
	EventAssetAccessIssued       = "AssetAccessIssued"       // E19
	EventForgeRequested          = "ForgeRequested"          // E20
	EventForgeCompleted          = "ForgeCompleted"          // E21
	EventForgeFailed             = "ForgeFailed"             // E22
	EventSkillForged             = "SkillForged"             // E23
	EventSkillPublished          = "SkillPublished"          // E24
	EventSkillUnpublished        = "SkillUnpublished"        // E25
	EventDeliverableUpgraded     = "DeliverableUpgraded"     // E26
	EventBackfillExhausted       = "BackfillExhausted"       // E27
)

// OwnerOf maps an event type to its owner service (subject prefix).
func OwnerOf(eventType string) string {
	switch eventType {
	case EventAccountRegistered, EventIdentityLinked, EventWalletCredited,
		EventCreditsReserved, EventCreditsCommitted, EventCreditsReleased:
		return OwnerAccount
	case EventOrderPlaced, EventOrderFulfilled:
		return OwnerCommerce
	case EventPaymentIntentCreated, EventPaymentSettled, EventPaymentIntentExpired,
		EventPaymentAmountMismatched, EventPayoutRequested, EventPayoutBroadcast,
		EventPayoutConfirmed, EventPayoutFailed, EventPayoutFrozen:
		return OwnerPayment
	case EventAssetGranted, EventAssetAccessIssued:
		return OwnerEntitlement
	case EventForgeRequested, EventForgeCompleted, EventForgeFailed,
		EventSkillForged, EventSkillPublished, EventSkillUnpublished,
		EventDeliverableUpgraded, EventBackfillExhausted:
		return OwnerForge
	default:
		return ""
	}
}

type Envelope[T any] struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	OccurredAt    time.Time `json:"occurred_at"`
	Version       int       `json:"version"`
	CorrelationID string    `json:"correlation_id"`
	CausationID   string    `json:"causation_id,omitempty"`
	Payload       T         `json:"payload"`
}

// SubjectFor implements D1: "<owner_svc>.evt.<snake_case(event_type)>".
func SubjectFor(ownerSvc, eventType string) string {
	return ownerSvc + ".evt." + SnakeCase(eventType)
}

func SnakeCase(s string) string {
	var b strings.Builder
	for i, r := range s {
		if unicode.IsUpper(r) {
			if i > 0 {
				b.WriteByte('_')
			}
			b.WriteRune(unicode.ToLower(r))
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

// ---- §5.1 account (E1-E6) ----

type AccountRegistered struct {
	AccountID string `json:"account_id"`
	Provider  string `json:"provider"` // account|wallet|wechat
}

type IdentityLinked struct {
	AccountID   string `json:"account_id"`
	Provider    string `json:"provider"`
	ProviderUID string `json:"provider_uid"`
}

type WalletCredited struct {
	AccountID string `json:"account_id"`
	Amount    int64  `json:"amount"` // fen-credit integer
	RefNo     string `json:"ref_no"` // = order_no
}

type CreditsReserved struct {
	AccountID     string `json:"account_id"`
	ReservationID string `json:"reservation_id"`
	Amount        int64  `json:"amount"`
	RefNo         string `json:"ref_no"` // = forge_id
	Kind          string `json:"kind,omitempty"`
}

type CreditsCommitted struct {
	AccountID     string `json:"account_id"`
	ReservationID string `json:"reservation_id"`
	Kind          string `json:"kind,omitempty"`
}

type CreditsReleased struct {
	AccountID     string `json:"account_id"`
	ReservationID string `json:"reservation_id"`
	Cause         string `json:"cause"` // forge_fail|ttl_sweep
	Kind          string `json:"kind,omitempty"`
}

// ---- §5.2 commerce (E7-E8) ----

type OrderPlaced struct {
	OrderNo   string `json:"order_no"`
	AccountID string `json:"account_id"`
	ProductID string `json:"product_id"`
	Kind      string `json:"kind"` // credits_pack|nail_pack (product dimension)
	Amount    string `json:"amount"`
	Currency  string `json:"currency"`
}

// OrderFulfilled is the D7 locked shape: no credits field — account
// derives credits from amount_rmb at consumption time.
type OrderFulfilled struct {
	AccountID string  `json:"account_id"`
	Kind      string  `json:"kind"` // credits|file (fulfilment exit)
	Ref       string  `json:"ref"`  // = order_no
	AmountRMB *string `json:"amount_rmb,omitempty"`
	AssetRef  *string `json:"asset_ref,omitempty"`
}

// ---- §5.3 payment (E9-E17) ----

type PaymentIntentCreated struct {
	IntentID       string `json:"intent_id"`
	OrderNo        string `json:"order_no"`
	Provider       string `json:"provider"`
	ExpectedAmount string `json:"expected_amount"`
	ExpiresAt      string `json:"expires_at"`
}

type PaymentSettled struct {
	OrderNo    string `json:"order_no"`
	PaidAmount string `json:"paid_amount"`
}

type PaymentIntentExpired struct {
	IntentID string `json:"intent_id"`
	OrderNo  string `json:"order_no"`
}

type PaymentAmountMismatched struct {
	IntentID string `json:"intent_id"`
	Expected string `json:"expected"`
	Paid     string `json:"paid"`
	Kind     string `json:"kind"` // underpay|overpay|wrong_slot|late_after_expire
}

type PayoutRequested struct {
	PayoutNo  string `json:"payout_no"`
	ToAddress string `json:"to_address"`
	Amount    string `json:"amount"`
}

type PayoutBroadcast struct {
	PayoutNo string `json:"payout_no"`
	TxHash   string `json:"tx_hash"`
}

type PayoutConfirmed struct {
	PayoutNo      string `json:"payout_no"`
	TxHash        string `json:"tx_hash"`
	Confirmations int    `json:"confirmations"`
}

type PayoutFailed struct {
	PayoutNo string `json:"payout_no"`
	Reason   string `json:"reason"` // insufficient_hot_wallet|signing_error|broadcast_failed
}

type PayoutFrozen struct {
	PayoutNo string `json:"payout_no"`
	Reason   string `json:"reason"` // address_flagged|no_confirm_ttl
}

// ---- §5.4 entitlement (E18-E19) ----

type AssetGranted struct {
	EntitlementID string `json:"entitlement_id"`
	AccountID     string `json:"account_id"`
	AssetRef      string `json:"asset_ref"`
}

type AssetAccessIssued struct {
	AccountID string `json:"account_id"`
	AssetRef  string `json:"asset_ref"`
	IssuedAt  string `json:"issued_at"`
}

// ---- §5.5 forge (E20-E27) ----

type ForgeRequested struct {
	ForgeID   string `json:"forge_id"`
	AccountID string `json:"account_id"`
	BriefHash string `json:"brief_hash"` // sha256 hex of intent_brief (R6)
}

type ForgeCompleted struct {
	ForgeID   string `json:"forge_id"`
	AccountID string `json:"account_id"`
	SkillID   string `json:"skill_id"`
}

type ForgeFailed struct {
	ForgeID    string `json:"forge_id"`
	AccountID  string `json:"account_id"`
	FailReason string `json:"fail_reason"`
	FailedStep string `json:"failed_step,omitempty"` // 9-node closed set
}

type SkillForged struct {
	SkillID     string `json:"skill_id"`
	AccountID   string `json:"account_id"`
	ForgeJobID  string `json:"forge_job_id"`
	Manifest    any    `json:"manifest"`
	ArtifactRef string `json:"artifact_ref"`
	DocStatus   string `json:"doc_status"`   // complete|pending
	BundleState string `json:"bundle_state"` // nail_only|full|degraded
}

type SkillPublished struct {
	SkillID      string `json:"skill_id"`
	AccountID    string `json:"account_id"`
	ListPrice    string `json:"list_price"`
	ListCurrency string `json:"list_currency"`
	ArtifactRef  string `json:"artifact_ref"`
}

type SkillUnpublished struct {
	SkillID   string `json:"skill_id"`
	AccountID string `json:"account_id"`
}

type DeliverableUpgraded struct {
	SkillID     string `json:"skill_id"`
	AccountID   string `json:"account_id"`
	ArtifactRef string `json:"artifact_ref"`
	DocStatus   string `json:"doc_status"`
	BundleState string `json:"bundle_state"`
}

type BackfillExhausted struct {
	SkillID     string `json:"skill_id"`
	AccountID   string `json:"account_id"`
	ArtifactRef string `json:"artifact_ref"`
	Attempts    int    `json:"attempts"`
}

// ForgeJobMessage is the forge.jobs work-queue message (SCOPE §4.2;
// not a domain event). Nats-Msg-Id = forge_id.
type ForgeJobMessage struct {
	ForgeID        string `json:"forge_id"`
	AccountID      string `json:"account_id"`
	IntentBrief    string `json:"intent_brief"`
	MaterialsRef   string `json:"materials_ref,omitempty"`
	IdempotencyKey string `json:"idempotency_key"`
	// ClarifyRound is the re-enqueue counter for the intent-clarify loop
	// (forge-0008 §B): 0 = initial enqueue; >0 = re-enqueue after the
	// owner answered turn N. It disambiguates the Nats-Msg-Id so the
	// 2-minute dedup window never swallows a clarify resubmission.
	ClarifyRound int `json:"clarify_round,omitempty"`
}
