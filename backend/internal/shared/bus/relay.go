package bus

import (
	"context"
	"log/slog"
	"time"
)

// Relay is the embedded per-service outbox relay (event_wire_spec: single
// instance polling; pg advisory-lock listener is a deferred P1 upgrade).
type Relay struct {
	Service   string
	Store     OutboxStore
	Publisher EnvelopePublisher
	Logger    *slog.Logger

	// OnStats, when set, receives unsent-row stats after each tick for
	// metrics gauges (wired by the service runtime).
	OnStats func()

	PollInterval time.Duration
	BatchSize    int
}

func NewRelay(service string, store OutboxStore, publisher EnvelopePublisher, logger *slog.Logger) *Relay {
	return &Relay{
		Service:      service,
		Store:        store,
		Publisher:    publisher,
		Logger:       logger,
		PollInterval: OutboxPollInterval,
		BatchSize:    OutboxBatchSize,
	}
}

// Run polls until ctx is cancelled. Publish failures leave rows unsent;
// the next tick retries them (at-least-once + consumer-side dedup).
func (r *Relay) Run(ctx context.Context) {
	ticker := time.NewTicker(r.PollInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.Tick(ctx); err != nil && r.Logger != nil {
				r.Logger.ErrorContext(ctx, "outbox relay tick failed",
					slog.String("service", r.Service), slog.String("error", err.Error()))
			}
			if r.OnStats != nil {
				r.OnStats()
			}
		}
	}
}

// Tick publishes one batch of unsent rows in per-aggregate order.
func (r *Relay) Tick(ctx context.Context) error {
	rows, err := r.Store.FetchUnsent(ctx, r.BatchSize)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	for _, group := range GroupOutboxRows(rows) {
		for _, row := range group {
			envelope, err := BuildEnvelope(row, row.ID, "")
			if err != nil {
				if r.Logger != nil {
					r.Logger.ErrorContext(ctx, "outbox row envelope build failed",
						slog.String("service", r.Service), slog.String("event_id", row.ID),
						slog.String("error", err.Error()))
				}
				// Malformed payload would never publish; stop the
				// aggregate group to preserve per-aggregate order.
				break
			}
			subject := SubjectForOutbox(ownerForService(r.Service), row)
			if err := r.Publisher.PublishEnvelope(ctx, subject, envelope, row.ID); err != nil {
				// Keep ordering inside the aggregate: do not skip ahead.
				break
			}
			if err := r.Store.MarkSent(ctx, row.ID); err != nil {
				return err
			}
		}
	}
	return nil
}

func ownerForService(service string) string {
	switch service {
	case "nailforge-control":
		return "forge"
	default:
		return service
	}
}
