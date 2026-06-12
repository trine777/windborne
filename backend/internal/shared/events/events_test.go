package events

import (
	"encoding/json"
	"testing"
)

// Golden E1-E27 subject table, literal copy of event_wire_spec §1.
var goldenSubjects = map[string]string{
	EventAccountRegistered:       "account.evt.account_registered",
	EventIdentityLinked:          "account.evt.identity_linked",
	EventWalletCredited:          "account.evt.wallet_credited",
	EventCreditsReserved:         "account.evt.credits_reserved",
	EventCreditsCommitted:        "account.evt.credits_committed",
	EventCreditsReleased:         "account.evt.credits_released",
	EventOrderPlaced:             "commerce.evt.order_placed",
	EventOrderFulfilled:          "commerce.evt.order_fulfilled",
	EventPaymentIntentCreated:    "payment.evt.payment_intent_created",
	EventPaymentSettled:          "payment.evt.payment_settled",
	EventPaymentIntentExpired:    "payment.evt.payment_intent_expired",
	EventPaymentAmountMismatched: "payment.evt.payment_amount_mismatched",
	EventPayoutRequested:         "payment.evt.payout_requested",
	EventPayoutBroadcast:         "payment.evt.payout_broadcast",
	EventPayoutConfirmed:         "payment.evt.payout_confirmed",
	EventPayoutFailed:            "payment.evt.payout_failed",
	EventPayoutFrozen:            "payment.evt.payout_frozen",
	EventAssetGranted:            "entitlement.evt.asset_granted",
	EventAssetAccessIssued:       "entitlement.evt.asset_access_issued",
	EventForgeRequested:          "forge.evt.forge_requested",
	EventForgeCompleted:          "forge.evt.forge_completed",
	EventForgeFailed:             "forge.evt.forge_failed",
	EventSkillForged:             "forge.evt.skill_forged",
	EventSkillPublished:          "forge.evt.skill_published",
	EventSkillUnpublished:        "forge.evt.skill_unpublished",
	EventDeliverableUpgraded:     "forge.evt.deliverable_upgraded",
	EventBackfillExhausted:       "forge.evt.backfill_exhausted",
}

func TestGoldenSubjectTableE1ToE27(t *testing.T) {
	if len(goldenSubjects) != 27 {
		t.Fatalf("golden table must contain 27 events, has %d", len(goldenSubjects))
	}
	for eventType, want := range goldenSubjects {
		owner := OwnerOf(eventType)
		if owner == "" {
			t.Fatalf("OwnerOf(%q) unknown", eventType)
		}
		if got := SubjectFor(owner, eventType); got != want {
			t.Errorf("SubjectFor(%q) = %q, want %q", eventType, got, want)
		}
	}
}

// Golden payload field sets, literal copy of event_wire_spec §5 (closed
// sets: extra or renamed JSON keys are contract drift).
func TestGoldenPayloadFieldClosedSets(t *testing.T) {
	amount := "100.00"
	asset := "asset_x"
	cases := []struct {
		name    string
		payload any
		keys    []string
	}{
		{"E1", AccountRegistered{AccountID: "a", Provider: "account"}, []string{"account_id", "provider"}},
		{"E2", IdentityLinked{AccountID: "a", Provider: "account", ProviderUID: "u"}, []string{"account_id", "provider", "provider_uid"}},
		{"E3", WalletCredited{AccountID: "a", Amount: 1, RefNo: "r"}, []string{"account_id", "amount", "ref_no"}},
		{"E4", CreditsReserved{AccountID: "a", ReservationID: "r", Amount: 500, RefNo: "f", Kind: "paid"}, []string{"account_id", "reservation_id", "amount", "ref_no", "kind"}},
		{"E5", CreditsCommitted{AccountID: "a", ReservationID: "r", Kind: "paid"}, []string{"account_id", "reservation_id", "kind"}},
		{"E6", CreditsReleased{AccountID: "a", ReservationID: "r", Cause: "ttl_sweep", Kind: "paid"}, []string{"account_id", "reservation_id", "cause", "kind"}},
		{"E7", OrderPlaced{OrderNo: "o", AccountID: "a", ProductID: "p", Kind: "credits_pack", Amount: "100", Currency: "CNY"}, []string{"order_no", "account_id", "product_id", "kind", "amount", "currency"}},
		{"E8-credits", OrderFulfilled{AccountID: "a", Kind: "credits", Ref: "o", AmountRMB: &amount}, []string{"account_id", "kind", "ref", "amount_rmb"}},
		{"E8-file", OrderFulfilled{AccountID: "a", Kind: "file", Ref: "o", AssetRef: &asset}, []string{"account_id", "kind", "ref", "asset_ref"}},
		{"E9", PaymentIntentCreated{IntentID: "i", OrderNo: "o", Provider: "wechat_vmq", ExpectedAmount: "100.01", ExpiresAt: "t"}, []string{"intent_id", "order_no", "provider", "expected_amount", "expires_at"}},
		{"E10", PaymentSettled{OrderNo: "o", PaidAmount: "100.01"}, []string{"order_no", "paid_amount"}},
		{"E11", PaymentIntentExpired{IntentID: "i", OrderNo: "o"}, []string{"intent_id", "order_no"}},
		{"E12", PaymentAmountMismatched{IntentID: "i", Expected: "1", Paid: "2", Kind: "overpay"}, []string{"intent_id", "expected", "paid", "kind"}},
		{"E13", PayoutRequested{PayoutNo: "p", ToAddress: "T", Amount: "9"}, []string{"payout_no", "to_address", "amount"}},
		{"E14", PayoutBroadcast{PayoutNo: "p", TxHash: "h"}, []string{"payout_no", "tx_hash"}},
		{"E15", PayoutConfirmed{PayoutNo: "p", TxHash: "h", Confirmations: 19}, []string{"payout_no", "tx_hash", "confirmations"}},
		{"E16", PayoutFailed{PayoutNo: "p", Reason: "signing_error"}, []string{"payout_no", "reason"}},
		{"E17", PayoutFrozen{PayoutNo: "p", Reason: "address_flagged"}, []string{"payout_no", "reason"}},
		{"E18", AssetGranted{EntitlementID: "e", AccountID: "a", AssetRef: "x"}, []string{"entitlement_id", "account_id", "asset_ref"}},
		{"E19", AssetAccessIssued{AccountID: "a", AssetRef: "x", IssuedAt: "t"}, []string{"account_id", "asset_ref", "issued_at"}},
		{"E20", ForgeRequested{ForgeID: "f", AccountID: "a", BriefHash: "h"}, []string{"forge_id", "account_id", "brief_hash"}},
		{"E21", ForgeCompleted{ForgeID: "f", AccountID: "a", SkillID: "s"}, []string{"forge_id", "account_id", "skill_id"}},
		{"E22", ForgeFailed{ForgeID: "f", AccountID: "a", FailReason: "ttl_release", FailedStep: "fire"}, []string{"forge_id", "account_id", "fail_reason", "failed_step"}},
		{"E23", SkillForged{SkillID: "s", AccountID: "a", ForgeJobID: "f", Manifest: map[string]any{}, ArtifactRef: "x", DocStatus: "pending", BundleState: "nail_only"}, []string{"skill_id", "account_id", "forge_job_id", "manifest", "artifact_ref", "doc_status", "bundle_state"}},
		{"E24", SkillPublished{SkillID: "s", AccountID: "a", ListPrice: "1", ListCurrency: "CNY", ArtifactRef: "x"}, []string{"skill_id", "account_id", "list_price", "list_currency", "artifact_ref"}},
		{"E25", SkillUnpublished{SkillID: "s", AccountID: "a"}, []string{"skill_id", "account_id"}},
		{"E26", DeliverableUpgraded{SkillID: "s", AccountID: "a", ArtifactRef: "x", DocStatus: "complete", BundleState: "full"}, []string{"skill_id", "account_id", "artifact_ref", "doc_status", "bundle_state"}},
		{"E27", BackfillExhausted{SkillID: "s", AccountID: "a", ArtifactRef: "x", Attempts: 5}, []string{"skill_id", "account_id", "artifact_ref", "attempts"}},
	}
	for _, tc := range cases {
		raw, err := json.Marshal(tc.payload)
		if err != nil {
			t.Fatalf("%s: marshal: %v", tc.name, err)
		}
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			t.Fatalf("%s: unmarshal: %v", tc.name, err)
		}
		if len(m) != len(tc.keys) {
			t.Errorf("%s: got %d keys %v, want %d %v", tc.name, len(m), keysOf(m), len(tc.keys), tc.keys)
			continue
		}
		for _, k := range tc.keys {
			if _, ok := m[k]; !ok {
				t.Errorf("%s: missing key %q (got %v)", tc.name, k, keysOf(m))
			}
		}
	}
}

func keysOf(m map[string]any) []string {
	out := make([]string, 0, len(m))
	for k := range m {
		out = append(out, k)
	}
	return out
}

func TestForgeJobMessageShape(t *testing.T) {
	raw, _ := json.Marshal(ForgeJobMessage{ForgeID: "f", AccountID: "a", IntentBrief: "b", IdempotencyKey: "k"})
	var m map[string]any
	_ = json.Unmarshal(raw, &m)
	for _, k := range []string{"forge_id", "account_id", "intent_brief", "idempotency_key"} {
		if _, ok := m[k]; !ok {
			t.Fatalf("forge.jobs message missing %q", k)
		}
	}
	if _, ok := m["materials_ref"]; ok {
		t.Fatal("materials_ref must be omitted when empty")
	}
}
