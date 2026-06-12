package entitlement

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/events"
)

// ConsumerDurable is the durable pull consumer on WB_COMMERCE
// filtering commerce.evt.order_fulfilled (bus topology).
const ConsumerDurable = "entitlement-order_fulfilled"

// HandleOrderFulfilled consumes OrderFulfilled and grants the asset
// entitlement for kind=file events only (credits is account's exit).
// Replays are idempotent no-ops via uq_entitlement_grant.
func (s *Service) HandleOrderFulfilled(ctx context.Context, env bus.Envelope) error {
	var payload events.OrderFulfilled
	if err := json.Unmarshal(env.Payload, &payload); err != nil {
		return fmt.Errorf("decode OrderFulfilled payload: %w", err)
	}
	if payload.Kind != "file" {
		return nil // credits_pack exit belongs to account; ignore.
	}
	if payload.AccountID == "" || payload.AssetRef == nil || *payload.AssetRef == "" {
		return fmt.Errorf("OrderFulfilled kind=file missing account_id/asset_ref (event_id=%s)", env.EventID)
	}
	if _, err := s.Grant(ctx, payload.AccountID, KindAsset, *payload.AssetRef); err != nil {
		return fmt.Errorf("grant entitlement for %s: %w", env.EventID, err)
	}
	return nil
}
