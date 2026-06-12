package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/events"
)

// Discount tiers per PRICING_AND_BILLING.md §0/§1 (locked): by recharge
// amount N, credits = floor(N*100 / d) fen-credit. Boundaries include
// the lower edge (600 -> 0.8, 1000 -> 0.65). Expressed in integer fen
// with rational factors so no float touches money:
//
//	d=1.0  -> credits = fen
//	d=0.8  -> credits = floor(fen*5/4)
//	d=0.65 -> credits = floor(fen*20/13)
var discountTiers = []struct {
	minFen int64
	num    int64
	den    int64
}{
	{minFen: 100_000, num: 20, den: 13}, // N >= ¥1000 -> d=0.65
	{minFen: 60_000, num: 5, den: 4},    // ¥600 <= N < ¥1000 -> d=0.8
	{minFen: 0, num: 1, den: 1},         // N < ¥600 -> d=1.0
}

// CreditsForAmountRMB converts a decimal-string RMB amount into the
// credited fen-credit per the tier table.
func CreditsForAmountRMB(amountRMB string) (int64, error) {
	fen, err := parseRMBToFen(amountRMB)
	if err != nil {
		return 0, err
	}
	for _, tier := range discountTiers {
		if fen >= tier.minFen {
			return fen * tier.num / tier.den, nil
		}
	}
	return fen, nil
}

// parseRMBToFen parses a non-negative decimal string ("600", "600.5",
// "600.50") into integer fen. More than 2 fraction digits is rejected
// (amounts are fen-precise by contract).
func parseRMBToFen(raw string) (int64, error) {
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

// OrderFulfilledHandler is the durable account-order_fulfilled consumer
// body: kind=credits -> Credit(account, credits, ref_no=ref=order_no);
// kind=file is acked as a no-op (entitlement owns that exit).
func OrderFulfilledHandler(wallets *WalletService, logger *slog.Logger) bus.EventHandler {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return func(ctx context.Context, env bus.Envelope) error {
		if env.EventType != events.EventOrderFulfilled {
			return nil
		}
		var payload events.OrderFulfilled
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return fmt.Errorf("decode OrderFulfilled: %w", err)
		}
		if payload.Kind != "credits" {
			return nil
		}
		if payload.AccountID == "" || payload.Ref == "" || payload.AmountRMB == nil {
			return fmt.Errorf("OrderFulfilled missing account_id/ref/amount_rmb")
		}
		credits, err := CreditsForAmountRMB(*payload.AmountRMB)
		if err != nil {
			return err
		}
		_, _, replayed, err := wallets.Credit(ctx, payload.AccountID, credits, payload.Ref)
		if errors.Is(err, ErrValidation) {
			return fmt.Errorf("OrderFulfilled invalid credit args: %w", err)
		}
		if err != nil {
			return err
		}
		logger.InfoContext(ctx, "order fulfilled credited",
			slog.String("ref_no", payload.Ref),
			slog.Int64("credits", credits),
			slog.Bool("replayed", replayed))
		return nil
	}
}
