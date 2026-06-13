package pricing

import (
	"errors"
	"testing"
)

func TestCreditsForAmountRMBLadder(t *testing.T) {
	cases := []struct {
		amount string
		want   int64
	}{
		{"5", 500},          // floor; ¥5 = one forge
		{"100", 10_000},     // d=1.0 anchor
		{"599.99", 59_999},  // just below the 0.8 rung
		{"600", 75_000},     // boundary includes the lower edge → 0.8
		{"600.00", 75_000},  //
		{"999.99", 124_998}, // floor(99999*5/4)
		{"1000", 153_846},   // boundary → 0.65, floor(100000*20/13)
		{"1000.00", 153_846},
		{"2000", 307_692}, // deep rung still 0.65 by default
		{"0", 0},
	}
	for _, c := range cases {
		got, err := CreditsForAmountRMB(c.amount)
		if err != nil {
			t.Fatalf("CreditsForAmountRMB(%q) error: %v", c.amount, err)
		}
		if got != c.want {
			t.Fatalf("CreditsForAmountRMB(%q) = %d, want %d", c.amount, got, c.want)
		}
	}
	for _, bad := range []string{"", "-1", "1.234", "abc", "1.2.3"} {
		if _, err := CreditsForAmountRMB(bad); err == nil {
			t.Fatalf("CreditsForAmountRMB(%q) should fail", bad)
		}
	}
}

func TestValidateRechargeAmountBounds(t *testing.T) {
	// Below ¥5 minimum.
	for _, low := range []string{"0", "4.99", "1"} {
		if _, err := ValidateRechargeAmountFen(low); !errors.Is(err, ErrAmountTooSmall) {
			t.Fatalf("ValidateRechargeAmountFen(%q) err = %v, want ErrAmountTooSmall", low, err)
		}
	}
	// Above the ceiling.
	if _, err := ValidateRechargeAmountFen("50000.01"); !errors.Is(err, ErrAmountTooLarge) {
		t.Fatalf("over-max err = %v, want ErrAmountTooLarge", err)
	}
	// Bad format.
	for _, bad := range []string{"1.234", "abc", "-10"} {
		if _, err := ValidateRechargeAmountFen(bad); !errors.Is(err, ErrAmountFormat) {
			t.Fatalf("ValidateRechargeAmountFen(%q) err = %v, want ErrAmountFormat", bad, err)
		}
	}
	// Exact bounds accepted.
	if fen, err := ValidateRechargeAmountFen("5"); err != nil || fen != 500 {
		t.Fatalf("min boundary = %d err=%v", fen, err)
	}
	if fen, err := ValidateRechargeAmountFen("50000"); err != nil || fen != 5_000_000 {
		t.Fatalf("max boundary = %d err=%v", fen, err)
	}
}

func TestPreviewRecharge(t *testing.T) {
	cases := []struct {
		amount string
		credits int64
		label  string
		forges int64
		norm   string
	}{
		{"5", 500, "原价", 1, "5.00"},
		{"100", 10_000, "原价", 20, "100.00"},
		{"600", 75_000, "8折", 150, "600.00"},
		{"1000", 153_846, "6.5折", 307, "1000.00"},
	}
	for _, c := range cases {
		q, err := PreviewRecharge(c.amount)
		if err != nil {
			t.Fatalf("PreviewRecharge(%q): %v", c.amount, err)
		}
		if q.Credits != c.credits || q.DiscountLabel != c.label || q.ForgeTimes != c.forges || q.AmountRMB != c.norm {
			t.Fatalf("PreviewRecharge(%q) = %#v", c.amount, q)
		}
	}
	if _, err := PreviewRecharge("4.99"); !errors.Is(err, ErrAmountTooSmall) {
		t.Fatalf("preview below min err = %v", err)
	}
}
