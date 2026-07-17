package bus

import (
	"context"
	"errors"
	"log/slog"
	"sync"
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
	RetryInitial time.Duration
	RetryMax     time.Duration
	MaxInflight  int

	CleanupInterval time.Duration
	Retention       time.Duration
	CleanupBatch    int
	Now             func() time.Time

	inflightMu sync.Mutex
	inflight   map[string]struct{}
}

func NewRelay(service string, store OutboxStore, publisher EnvelopePublisher, logger *slog.Logger) *Relay {
	return &Relay{
		Service:         service,
		Store:           store,
		Publisher:       publisher,
		Logger:          logger,
		PollInterval:    OutboxPollInterval,
		BatchSize:       OutboxBatchSize,
		RetryInitial:    OutboxRetryInitial,
		RetryMax:        OutboxRetryMax,
		MaxInflight:     OutboxBatchSize,
		CleanupInterval: OutboxCleanupEvery,
		Retention:       OutboxRetention,
		CleanupBatch:    OutboxCleanupBatch,
		Now:             time.Now,
	}
}

// Run polls until ctx is cancelled. Publish failures retry the same row
// with bounded exponential backoff; sent rows older than Retention are
// cleaned every CleanupInterval.
func (r *Relay) Run(ctx context.Context) {
	ticker := time.NewTicker(r.PollInterval)
	defer ticker.Stop()
	cleanupTicker := time.NewTicker(r.CleanupInterval)
	defer cleanupTicker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := r.Dispatch(ctx); err != nil && r.Logger != nil {
				r.Logger.ErrorContext(ctx, "outbox relay dispatch failed",
					slog.String("service", r.Service), slog.String("error", err.Error()))
			}
			if r.OnStats != nil {
				r.OnStats()
			}
		case <-cleanupTicker.C:
			if _, err := r.Cleanup(ctx); err != nil && r.Logger != nil {
				r.Logger.ErrorContext(ctx, "outbox cleanup failed",
					slog.String("service", r.Service), slog.String("error", err.Error()))
			}
		}
	}
}

// Dispatch starts one long-lived publisher per aggregate that is not
// already in flight, then returns immediately. A permanently failing
// aggregate therefore keeps its own ordered retry loop without stopping
// later polls from discovering and starting unrelated aggregates.
func (r *Relay) Dispatch(ctx context.Context) error {
	rows, err := r.Store.FetchUnsent(ctx, r.BatchSize, r.inflightAggregates())
	if err != nil {
		return err
	}
	for _, group := range GroupOutboxRows(rows) {
		if len(group) == 0 || !r.claimAggregate(group[0].AggregateID) {
			continue
		}
		group := group
		go func() {
			defer r.releaseAggregate(group[0].AggregateID)
			if err := r.publishGroup(ctx, group); err != nil && r.Logger != nil &&
				!errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				r.Logger.ErrorContext(ctx, "outbox aggregate publisher stopped",
					slog.String("service", r.Service),
					slog.String("aggregate_id", group[0].AggregateID),
					slog.String("error", err.Error()))
			}
		}()
	}
	return nil
}

// Tick publishes one batch. Rows inside one aggregate remain serial;
// aggregate groups run concurrently.
func (r *Relay) Tick(ctx context.Context) error {
	rows, err := r.Store.FetchUnsent(ctx, r.BatchSize, nil)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	groups := GroupOutboxRows(rows)
	errs := make(chan error, len(groups))
	var wg sync.WaitGroup
	for _, group := range groups {
		group := group
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := r.publishGroup(ctx, group); err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)

	var joined error
	for err := range errs {
		joined = errors.Join(joined, err)
	}
	return joined
}

func (r *Relay) claimAggregate(aggregateID string) bool {
	r.inflightMu.Lock()
	defer r.inflightMu.Unlock()
	if r.inflight == nil {
		r.inflight = make(map[string]struct{})
	}
	if len(r.inflight) >= r.MaxInflight {
		return false
	}
	if _, exists := r.inflight[aggregateID]; exists {
		return false
	}
	r.inflight[aggregateID] = struct{}{}
	return true
}

func (r *Relay) releaseAggregate(aggregateID string) {
	r.inflightMu.Lock()
	defer r.inflightMu.Unlock()
	delete(r.inflight, aggregateID)
}

func (r *Relay) inflightAggregates() []string {
	r.inflightMu.Lock()
	defer r.inflightMu.Unlock()
	out := make([]string, 0, len(r.inflight))
	for aggregateID := range r.inflight {
		out = append(out, aggregateID)
	}
	return out
}

func (r *Relay) publishGroup(ctx context.Context, group []OutboxRow) error {
	for _, row := range group {
		envelope, err := BuildEnvelope(row, row.ID, "")
		if err != nil {
			if r.Logger != nil {
				r.Logger.ErrorContext(ctx, "outbox row envelope build failed",
					slog.String("service", r.Service), slog.String("event_id", row.ID),
					slog.String("error", err.Error()))
			}
			// A malformed row is permanent. Preserve aggregate order by
			// stopping this group; operator handling is tracked separately.
			return nil
		}

		subject := SubjectForOutbox(ownerForService(r.Service), row)
		delay := r.RetryInitial
		for {
			err = r.Publisher.PublishEnvelope(ctx, subject, envelope, row.ID)
			if err == nil {
				break
			}
			if r.Logger != nil {
				r.Logger.WarnContext(ctx, "outbox publish failed; retrying",
					slog.String("service", r.Service), slog.String("event_id", row.ID),
					slog.Duration("retry_in", delay), slog.String("error", err.Error()))
			}
			if err := waitContext(ctx, delay); err != nil {
				return err
			}
			delay *= 2
			if delay > r.RetryMax {
				delay = r.RetryMax
			}
		}
		if err := r.Store.MarkSent(ctx, row.ID); err != nil {
			return err
		}
	}
	return nil
}

func (r *Relay) Cleanup(ctx context.Context) (int64, error) {
	now := time.Now
	if r.Now != nil {
		now = r.Now
	}
	var total int64
	for {
		n, err := r.Store.DeleteSentBefore(ctx, now().UTC().Add(-r.Retention), r.CleanupBatch)
		if err != nil {
			return total, err
		}
		total += n
		if n < int64(r.CleanupBatch) {
			return total, nil
		}
	}
}

func waitContext(ctx context.Context, delay time.Duration) error {
	timer := time.NewTimer(delay)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func ownerForService(service string) string {
	switch service {
	case "nailforge-control":
		return "forge"
	default:
		return service
	}
}
