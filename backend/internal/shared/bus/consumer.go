package bus

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
)

// EventHandler processes one decoded envelope. Returning an error NAKs
// the message so JetStream redelivers with the consumer backoff.
type EventHandler func(ctx context.Context, env Envelope) error

// RunConsumer drives one durable pull consumer until ctx is cancelled.
// After MaxDeliver-1 failed deliveries the message is parked in
// dead_events and TERMed (event_wire_spec §4.5 poison handling).
func RunConsumer(ctx context.Context, nc *nats.Conn, spec ConsumerSpec, dead DeadEventStore, logger *slog.Logger, handle EventHandler) error {
	js, err := jetstream.New(nc)
	if err != nil {
		return fmt.Errorf("jetstream context: %w", err)
	}
	consumer, err := js.Consumer(ctx, spec.Stream, spec.Durable)
	if err != nil {
		return fmt.Errorf("lookup consumer %s: %w", spec.Durable, err)
	}

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		batch, err := consumer.Fetch(16, jetstream.FetchMaxWait(2*time.Second))
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			time.Sleep(time.Second)
			continue
		}
		for msg := range batch.Messages() {
			processMsg(ctx, spec, dead, logger, handle, msg)
		}
	}
}

func processMsg(ctx context.Context, spec ConsumerSpec, dead DeadEventStore, logger *slog.Logger, handle EventHandler, msg jetstream.Msg) {
	var env Envelope
	deliveries := 1
	if meta, err := msg.Metadata(); err == nil {
		deliveries = int(meta.NumDelivered)
	}

	park := func(reason string) {
		if dead != nil {
			de := DeadEvent{
				ID:         env.EventID,
				Stream:     spec.Stream,
				Subject:    msg.Subject(),
				EventID:    env.EventID,
				EventType:  env.EventType,
				Payload:    env.Payload,
				Error:      reason,
				Deliveries: deliveries,
				DeadAt:     time.Now().UTC(),
			}
			if de.ID == "" {
				de.ID = fmt.Sprintf("%x", time.Now().UnixNano())
			}
			if err := dead.InsertDeadEvent(ctx, de); err != nil {
				logger.ErrorContext(ctx, "dead event insert failed",
					slog.String("durable", spec.Durable), slog.String("error", err.Error()))
				_ = msg.Nak()
				return
			}
		}
		logger.ErrorContext(ctx, "event parked to dead_events",
			slog.String("durable", spec.Durable),
			slog.String("event_id", env.EventID),
			slog.String("event_type", env.EventType),
			slog.Int("deliveries", deliveries),
			slog.String("error", "poison?:"+reason))
		_ = msg.Ack()
	}

	if err := json.Unmarshal(msg.Data(), &env); err != nil {
		park("envelope decode: " + err.Error())
		return
	}

	if err := handle(ctx, env); err != nil {
		if deliveries >= spec.MaxDeliver {
			park(err.Error())
			return
		}
		logger.WarnContext(ctx, "event handling failed, will redeliver",
			slog.String("durable", spec.Durable),
			slog.String("event_id", env.EventID),
			slog.Int("deliveries", deliveries),
			slog.String("error", err.Error()))
		_ = msg.Nak()
		return
	}
	_ = msg.Ack()
}

// ConsumerSpecFor returns the spec for a durable name, for service wiring.
func ConsumerSpecFor(durable string) (ConsumerSpec, error) {
	for _, spec := range Consumers() {
		if spec.Durable == durable {
			return spec, nil
		}
	}
	return ConsumerSpec{}, fmt.Errorf("unknown durable %s", durable)
}
