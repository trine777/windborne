// Package events defines the v0.2 wire contract for cross-service events.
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

	EventPaymentSettled       = "PaymentSettled"
	EventPaymentIntentExpired = "PaymentIntentExpired"
	EventOrderFulfilled       = "OrderFulfilled"
	EventCreditsReleased      = "CreditsReleased"
)

// Envelope is the flattened EventMetadata + payload shape from event_wire_spec D6.
type Envelope[T any] struct {
	EventID       string    `json:"event_id"`
	EventType     string    `json:"event_type"`
	OccurredAt    time.Time `json:"occurred_at"`
	Version       int       `json:"version"`
	CorrelationID string    `json:"correlation_id"`
	CausationID   string    `json:"causation_id,omitempty"`
	Payload       T         `json:"payload"`
}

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

type PaymentSettled struct {
	OrderNo     string `json:"order_no"`
	IntentID    string `json:"intent_id"`
	Provider    string `json:"provider"`
	PaidAmount  string `json:"paid_amount"`
	Currency    string `json:"currency"`
	ProviderRef string `json:"provider_ref"`
}

type PaymentIntentExpired struct {
	IntentID string `json:"intent_id"`
	OrderNo  string `json:"order_no"`
}

// OrderFulfilled is the D7 locked shape consumed by account and entitlement.
type OrderFulfilled struct {
	AccountID string  `json:"account_id"`
	Kind      string  `json:"kind"` // credits | file
	Ref       string  `json:"ref"`  // order_no
	AmountRMB *string `json:"amount_rmb,omitempty"`
	AssetRef  *string `json:"asset_ref,omitempty"`
}

type CreditsReleased struct {
	AccountID     string `json:"account_id"`
	ReservationID string `json:"reservation_id"`
	RefNo         string `json:"ref_no"`
	Cause         string `json:"cause"`
}
