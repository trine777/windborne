package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/pricing"
)

// CreditsForAmountRMB converts a decimal-string RMB amount into the
// credited fen-credit. The discount ladder is the single source of truth
// in shared/pricing (PRICING_AND_BILLING.md §0/§1); this consumer is the
// settle-time crediting authority that calls through to it.
func CreditsForAmountRMB(amountRMB string) (int64, error) {
	return pricing.CreditsForAmountRMB(amountRMB)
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
