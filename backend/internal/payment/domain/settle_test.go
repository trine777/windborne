package domain

import "testing"

func TestDecideProviderPaidMatrix(t *testing.T) {
	cases := []struct {
		name     string
		state    string
		expected string
		paid     string
		outcome  SettleOutcome
		kind     string
	}{
		{"exact match settles", IntentStateProcessing, "8.50", "8.5", OutcomeSettled, ""},
		{"created exact match settles", IntentStateCreated, "100.000001", "100.000001", OutcomeSettled, ""},
		{"underpay quarantines", IntentStateProcessing, "9.00", "8.99", OutcomeQuarantined, MismatchUnderpay},
		{"overpay quarantines", IntentStateProcessing, "9.00", "9.01", OutcomeQuarantined, MismatchOverpay},
		{"expired pays late", IntentStateExpired, "9.00", "9.00", OutcomeQuarantined, MismatchLateAfterExpire},
		{"failed_provision pays late", IntentStateFailedProvision, "9.00", "9.00", OutcomeQuarantined, MismatchLateAfterExpire},
		{"already settled noop", IntentStateSettled, "9.00", "9.00", OutcomeSettledNoop, ""},
		{"already mismatched noop", IntentStateMismatched, "9.00", "9.00", OutcomeTerminalNoop, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := DecideProviderPaid(tc.state, tc.expected, tc.paid)
			if got.Outcome != tc.outcome || got.MismatchKind != tc.kind {
				t.Fatalf("DecideProviderPaid(%s,%s,%s) = %+v, want {%s %s}",
					tc.state, tc.expected, tc.paid, got, tc.outcome, tc.kind)
			}
		})
	}
}

func TestMoneyHelpers(t *testing.T) {
	if !AmountsEqual("0.10", "0.1") || AmountsEqual("0.10", "0.11") {
		t.Fatal("AmountsEqual compares by decimal value")
	}
	if AmountCmp("8.99", "9.00") != -1 || AmountCmp("9.01", "9.00") != 1 || AmountCmp("9", "9.00") != 0 {
		t.Fatal("AmountCmp sign mismatch")
	}

	// Integer-U rule (locked 2026-06-13): base = floor(rmb/fx), 6dp.
	base, err := USDTBase("600", 6)
	if err != nil || base != "100.000000" {
		t.Fatalf("USDTBase(600,6) = %q, %v", base, err)
	}
	// ¥5000 / 6 = 833.33… → floor → 833 U (the locked nail-pack price).
	base, err = USDTBase("5000.00", 6)
	if err != nil || base != "833.000000" {
		t.Fatalf("USDTBase(5000,6) = %q, %v", base, err)
	}
	// floor: 10 / 6 = 1.6666… → 1 U.
	base, err = USDTBase("10", 6)
	if err != nil || base != "1.000000" {
		t.Fatalf("USDTBase(10,6) = %q, %v", base, err)
	}
	// Clamp: ¥5 / 6 = 0.83… → floored 0 → clamped to the 1 U minimum.
	base, err = USDTBase("5.00", 6)
	if err != nil || base != "1.000000" {
		t.Fatalf("USDTBase(5,6) = %q, %v", base, err)
	}

	slot, err := AddDelta("100.000000", 999)
	if err != nil || slot != "100.000999" {
		t.Fatalf("AddDelta(…,999) = %q, %v", slot, err)
	}

	if got := NormalizeAmount("600.00000000"); got != "600.00" {
		t.Fatalf("NormalizeAmount = %q", got)
	}
	if got := NormalizeAmount("100.00000100"); got != "100.000001" {
		t.Fatalf("NormalizeAmount = %q", got)
	}
	if got := NormalizeAmount("42"); got != "42.00" {
		t.Fatalf("NormalizeAmount = %q", got)
	}
}
