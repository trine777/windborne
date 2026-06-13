// Package pricing is the single authoritative source for wallet recharge
// economics (PRICING_AND_BILLING.md §0/§1): the amount→credits discount
// ladder, the recharge bounds (min/max), and the forge unit cost. Both
// the account credit consumer (settle-time crediting) and the commerce
// recharge preview endpoint compute through this package so there is
// exactly one truth — the frontend never computes credits/discount.
//
// Money stays integer fen end to end (1 credit = ¥0.01); the discount is
// applied with integer rational factors so no float ever touches money.
package pricing

import (
	"fmt"
	"strings"
)

const (
	// ForgeCostCredits is one standard forge's price in fen-credit
	// (PRICING §0: ¥5/次 = 500 fen-credit). Used for the "约可锻次数"
	// preview only; the forge debit lives in the nailforge BC.
	ForgeCostCredits int64 = 500

	// MinRechargeFen / MaxRechargeFen bound a single custom recharge.
	// Min = ¥5 (= one forge). Max = ¥50,000 is an anti-abuse / fat-finger
	// ceiling; raise it here (single source) if the operator needs more.
	MinRechargeFen int64 = 500       // ¥5
	MaxRechargeFen int64 = 5_000_000 // ¥50,000

	// FXUSDTCNY is the locked CNY→USDT rate (PRICING_AND_BILLING §0:
	// fixed 1 USDT = 6 CNY, no oracle). Mirrors the FX_USDT_CNY config
	// default; the payment BC stays the rate authority for the on-chain
	// invoice, this const drives the recharge-preview display only.
	FXUSDTCNY = 6
)

// Tier is one rung of the amount-keyed discount ladder. credits =
// floor(fen * Num / Den); the rung applies when fen >= MinFen and no
// deeper (higher MinFen) rung applies. Label is the user-facing Chinese
// discount name shown in the preview ("原价" / "8折" / "6.5折").
type Tier struct {
	MinFen int64
	Num    int64
	Den    int64
	Label  string
}

// Ladder is the locked discount table (PRICING §0/§1), highest threshold
// first so the first matching rung wins. To add a deeper rung later (e.g.
// ¥2000+ → 6折), insert {200_000, 5, 3, "6折"} above the ¥1000 rung — this
// is the only place that needs editing.
var Ladder = []Tier{
	{MinFen: 100_000, Num: 20, Den: 13, Label: "6.5折"}, // N >= ¥1000 → d=0.65
	{MinFen: 60_000, Num: 5, Den: 4, Label: "8折"},      // ¥600 <= N < ¥1000 → d=0.8
	{MinFen: 0, Num: 1, Den: 1, Label: "原价"},           // N < ¥600 → d=1.0
}

// tierForFen returns the rung that applies to an amount in fen.
func tierForFen(fen int64) Tier {
	for _, t := range Ladder {
		if fen >= t.MinFen {
			return t
		}
	}
	return Ladder[len(Ladder)-1]
}

// CreditsForFen applies the ladder: credits = floor(fen * num / den).
func CreditsForFen(fen int64) int64 {
	t := tierForFen(fen)
	return fen * t.Num / t.Den
}

// CreditsForAmountRMB converts a decimal-string RMB amount into credited
// fen-credit per the ladder. This is the settle-time crediting authority.
func CreditsForAmountRMB(amountRMB string) (int64, error) {
	fen, err := ParseRMBToFen(amountRMB)
	if err != nil {
		return 0, err
	}
	return CreditsForFen(fen), nil
}

// Quote is the authoritative recharge preview: given an amount it returns
// the credited fen, the matched discount label, and the equivalent forge
// count — everything the wallet UI needs without re-deriving economics.
type Quote struct {
	AmountRMB     string `json:"amount_rmb"`
	Credits       int64  `json:"credits"`
	DiscountLabel string `json:"discount_label"`
	ForgeTimes    int64  `json:"forge_times"`
	// USDTAmount is the integer USDT payable on the USDT rails
	// (floor(amount/fx)); credits above are RMB-derived and unaffected by
	// this rounding. δ tail is added per-order by the payment BC.
	USDTAmount int64 `json:"usdt_amount"`
}

// PreviewRecharge validates a custom recharge amount and returns its
// quote. Returns ErrAmountTooSmall / ErrAmountTooLarge / ErrAmountFormat
// so callers can map a precise message.
func PreviewRecharge(amountRMB string) (Quote, error) {
	fen, err := ValidateRechargeAmountFen(amountRMB)
	if err != nil {
		return Quote{}, err
	}
	t := tierForFen(fen)
	credits := fen * t.Num / t.Den
	usdt, err := USDTPayableU(formatFen(fen), FXUSDTCNY)
	if err != nil {
		return Quote{}, err
	}
	return Quote{
		AmountRMB:     formatFen(fen),
		Credits:       credits,
		DiscountLabel: t.Label,
		ForgeTimes:    credits / ForgeCostCredits,
		USDTAmount:    usdt,
	}, nil
}

// Recharge amount validation errors (callers map to ValidationError 400).
var (
	ErrAmountFormat   = fmt.Errorf("pricing: amount must be a number with at most 2 decimals")
	ErrAmountTooSmall = fmt.Errorf("pricing: amount below the ¥%d minimum", MinRechargeFen/100)
	ErrAmountTooLarge = fmt.Errorf("pricing: amount above the ¥%d maximum", MaxRechargeFen/100)
)

// ValidateRechargeAmountFen parses + bound-checks a custom recharge
// amount, returning the value in fen on success.
func ValidateRechargeAmountFen(amountRMB string) (int64, error) {
	fen, err := ParseRMBToFen(amountRMB)
	if err != nil {
		return 0, ErrAmountFormat
	}
	if fen < MinRechargeFen {
		return 0, ErrAmountTooSmall
	}
	if fen > MaxRechargeFen {
		return 0, ErrAmountTooLarge
	}
	return fen, nil
}

// ParseRMBToFen parses a non-negative decimal string ("600", "600.5",
// "600.50") into integer fen. More than 2 fraction digits is rejected
// (amounts are fen-precise by contract).
func ParseRMBToFen(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw[0] == '-' || raw[0] == '+' {
		return 0, fmt.Errorf("invalid amount_rmb %q", raw)
	}
	intPart, fracPart, _ := strings.Cut(raw, ".")
	if intPart == "" || len(fracPart) > 2 {
		return 0, fmt.Errorf("invalid amount_rmb %q", raw)
	}
	for len(fracPart) < 2 {
		fracPart += "0"
	}
	var fen int64
	for _, r := range intPart + fracPart {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("invalid amount_rmb %q", raw)
		}
		fen = fen*10 + int64(r-'0')
		if fen < 0 {
			return 0, fmt.Errorf("amount_rmb overflow %q", raw)
		}
	}
	return fen, nil
}

// formatFen renders integer fen as a decimal RMB string with 2 decimals.
func formatFen(fen int64) string {
	return fmt.Sprintf("%d.%02d", fen/100, fen%100)
}

// USDTPayableU is the single source for the integer-U USDT rule
// (PRICING_AND_BILLING §0/§4, locked 2026-06-13): the USDT payable is
// floor(amountRMB / fx) rendered as a whole number of USDT — integer U is
// crypto-friendly and floor slightly favors the payer (e.g. ¥5000/6 =
// 833.33 → 833). Clamped to a 1 U minimum so any positive amount yields a
// payable invoice (only bites ¥<fx, i.e. the ¥5 recharge floor → 1 U).
//
// This returns the bare integer base only; the per-order δ tail
// (1..999 µU) that keeps concurrent same-base orders uniquely matchable is
// added by the payment BC on top of this integer (so 833 → 833.000123).
func USDTPayableU(amountRMB string, fx int) (int64, error) {
	if fx <= 0 {
		return 0, fmt.Errorf("invalid fx rate %d", fx)
	}
	fen, err := ParseRMBToFen(amountRMB)
	if err != nil {
		return 0, err
	}
	// floor(fen / (fx*100)); both operands non-negative so integer
	// division is the floor.
	u := fen / (int64(fx) * 100)
	if u < 1 && fen > 0 {
		u = 1
	}
	return u, nil
}
