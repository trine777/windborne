package usecase

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/windborne/backend/internal/commerce/domain"
	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/events"
)

// PaymentSettledHandler consumes E10 on durable commerce-payment_settled:
// mark-paid + fulfil-once keyed by order_no.
func PaymentSettledHandler(svc *Service) bus.EventHandler {
	return func(ctx context.Context, env bus.Envelope) error {
		var payload events.PaymentSettled
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return fmt.Errorf("decode PaymentSettled: %w", err)
		}
		if payload.OrderNo == "" {
			return errors.New("PaymentSettled without order_no")
		}
		_, err := svc.MarkPaid(ctx, payload.OrderNo, payload.PaidAmount)
		return err
	}
}

// PaymentIntentExpiredHandler consumes E11 on durable
// commerce-payment_intent_expired: placed -> expired.
func PaymentIntentExpiredHandler(svc *Service) bus.EventHandler {
	return func(ctx context.Context, env bus.Envelope) error {
		var payload events.PaymentIntentExpired
		if err := json.Unmarshal(env.Payload, &payload); err != nil {
			return fmt.Errorf("decode PaymentIntentExpired: %w", err)
		}
		if payload.OrderNo == "" {
			return errors.New("PaymentIntentExpired without order_no")
		}
		_, err := svc.Expire(ctx, payload.OrderNo)
		if errors.Is(err, domain.ErrNotFound) {
			// Order never reached pay_info write-back; nothing to expire.
			return nil
		}
		return err
	}
}
