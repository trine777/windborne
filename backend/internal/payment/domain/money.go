package domain

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/windborne/backend/internal/shared/pricing"
)

// Money is decimal strings end to end (no float). Comparison and the
// USDT base/δ arithmetic run on big.Rat (payment_integration_spec §1.6:
// literal-preserving signatures + decimal-valued comparison).

func ParseDecimal(s string) (*big.Rat, bool) {
	r := new(big.Rat)
	if _, ok := r.SetString(strings.TrimSpace(s)); !ok {
		return nil, false
	}
	return r, true
}

// AmountsEqual compares two decimal strings by value ("0.1" == 0.10).
func AmountsEqual(a, b string) bool {
	ra, okA := ParseDecimal(a)
	rb, okB := ParseDecimal(b)
	if !okA || !okB {
		return strings.TrimSpace(a) == strings.TrimSpace(b)
	}
	return ra.Cmp(rb) == 0
}

// AmountCmp returns -1/0/+1 for paid vs expected (underpay/equal/overpay).
func AmountCmp(paid, expected string) int {
	rp, okP := ParseDecimal(paid)
	re, okE := ParseDecimal(expected)
	if !okP || !okE {
		return strings.Compare(strings.TrimSpace(paid), strings.TrimSpace(expected))
	}
	return rp.Cmp(re)
}

// FormatRat renders a rational with exactly dp decimals, round half up.
func FormatRat(r *big.Rat, dp int) string {
	pow := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(dp)), nil)
	scaled := new(big.Rat).Mul(r, new(big.Rat).SetInt(pow))
	num := new(big.Int).Set(scaled.Num())
	den := scaled.Denom()
	// round half up on |num/den|
	q, rem := new(big.Int).QuoRem(num.Abs(num), den, new(big.Int))
	if new(big.Int).Mul(rem, big.NewInt(2)).Cmp(den) >= 0 {
		q.Add(q, big.NewInt(1))
	}
	if r.Sign() < 0 {
		q.Neg(q)
	}
	s := q.String()
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	for len(s) <= dp {
		s = "0" + s
	}
	out := s[:len(s)-dp] + "." + s[len(s)-dp:]
	if neg {
		out = "-" + out
	}
	return out
}

// USDTBase converts a CNY amount to the integer-U USDT base, rendered at
// 6dp so the δ tail can be added (payment_integration_spec §4.1; integer
// rule locked 2026-06-13). The rounding rule itself is the single source
// in shared/pricing: base = floor(rmb / fx) U (e.g. ¥5000/6 = 833.33 →
// "833.000000"), clamped to a 1 U minimum. The δ slot (1..999 µU) is
// added on top of this integer by AddDelta, preserving the concurrent
// same-base uniqueness matching exactly as before.
func USDTBase(rmb string, fx int) (string, error) {
	u, err := pricing.USDTPayableU(rmb, fx)
	if err != nil {
		return "", err
	}
	return FormatRat(new(big.Rat).SetInt64(u), 6), nil
}

// AddDelta returns base + n*0.000001 at 6dp (δ slot n ∈ 1..999).
func AddDelta(base string, n int) (string, error) {
	r, ok := ParseDecimal(base)
	if !ok {
		return "", fmt.Errorf("invalid base %q", base)
	}
	r.Add(r, big.NewRat(int64(n), 1_000_000))
	return FormatRat(r, 6), nil
}

// NormalizeAmount trims surplus trailing zeros from a numeric(38,8) text
// cast while keeping at least two decimals.
func NormalizeAmount(raw string) string {
	raw = strings.TrimSpace(raw)
	intPart, frac, ok := strings.Cut(raw, ".")
	if !ok {
		return raw + ".00"
	}
	frac = strings.TrimRight(frac, "0")
	for len(frac) < 2 {
		frac += "0"
	}
	return intPart + "." + frac
}
