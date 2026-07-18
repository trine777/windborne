package forgeworker

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/events"
)

// Worker pulls forge.jobs from the durable forge-jobs-worker consumer
// (AckExplicit) and runs the pipeline with bounded concurrency
// (WORKER_SLOTS_PER_PROC). Poison messages (undecodable or repeatedly
// failing) go to forge.jobs.dlq and are acked.
type Worker struct {
	NC       *nats.Conn
	Pipeline *Pipeline
	Logger   *slog.Logger
	Slots    int

	fetchTimeout time.Duration
	ackInterval  time.Duration
}

const dlqAfterDeliveries = 5

// defaultAckInterval is the ack-progress heartbeat period: AckWait/3 of
// the 90s forge-jobs-worker consumer (event_wire_spec). A real-LLM
// pipeline runs for minutes; without InProgress() heartbeats JetStream
// redelivers mid-flight and a duplicate run burns real tokens (observed
// on the first real-key forge, 2026-06-12).
const defaultAckInterval = 30 * time.Second

// EnsureTopology creates the FORGE_JOBS work-queue stream and the durable
// pull consumer (event_wire_spec §1). Safe to call on every boot.
func (w *Worker) EnsureTopology(ctx context.Context) error {
	return bus.EnsureTopology(ctx, w.NC, config.ServiceForgeWorker)
}

// Run consumes until ctx is cancelled.
func (w *Worker) Run(ctx context.Context) error {
	js, err := jetstream.New(w.NC)
	if err != nil {
		return fmt.Errorf("jetstream context: %w", err)
	}
	spec, err := bus.ConsumerSpecFor("forge-jobs-worker")
	if err != nil {
		return err
	}
	consumer, err := js.Consumer(ctx, spec.Stream, spec.Durable)
	if err != nil {
		return fmt.Errorf("lookup consumer: %w", err)
	}

	slots := w.Slots
	if slots <= 0 {
		slots = 1
	}
	fetchTimeout := w.fetchTimeout
	if fetchTimeout == 0 {
		fetchTimeout = 5 * time.Second
	}
	sem := make(chan struct{}, slots)

	for {
		select {
		case <-ctx.Done():
			return nil
		default:
		}
		batch, err := consumer.Fetch(slots, jetstream.FetchMaxWait(fetchTimeout))
		if err != nil {
			if errors.Is(err, context.Canceled) {
				return nil
			}
			w.Logger.Warn("fetch failed", slog.String("error", err.Error()))
			select {
			case <-ctx.Done():
				return nil
			case <-time.After(time.Second):
			}
			continue
		}
		for msg := range batch.Messages() {
			sem <- struct{}{}
			go func(msg jetstream.Msg) {
				defer func() { <-sem }()
				w.handle(ctx, msg)
			}(msg)
		}
	}
}

func (w *Worker) handle(ctx context.Context, msg jetstream.Msg) {
	var job events.ForgeJobMessage
	if err := json.Unmarshal(msg.Data(), &job); err != nil {
		w.Logger.Error("poison forge job message", slog.String("error", err.Error()))
		w.toDLQ(msg, "decode_failed")
		return
	}
	log := w.Logger.With(slog.String("forge_id", job.ForgeID))

	// Keep the JetStream delivery alive while the pipeline runs. Losing the
	// lease cancels this execution immediately; continuing after InProgress
	// fails lets a redelivery run the same forge concurrently.
	runCtx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	hbDone := make(chan struct{})
	hbErr := make(chan error, 1)
	defer close(hbDone)
	interval := w.ackInterval
	if interval == 0 {
		interval = defaultAckInterval
	}
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-hbDone:
				return
			case <-ticker.C:
				if err := msg.InProgress(); err != nil {
					log.Warn("ack progress failed", slog.String("error", err.Error()))
					select {
					case hbErr <- err:
					default:
					}
					cancelRun()
					return
				}
			}
		}
	}()

	err := w.Pipeline.Run(runCtx, job)
	select {
	case leaseErr := <-hbErr:
		// Lease loss is authoritative even when a cancellation-aware pipeline
		// concludes cleanly while unwinding.
		err = fmt.Errorf("jetstream execution lease lost: %w", leaseErr)
	default:
	}
	if err != nil {
		meta, _ := msg.Metadata()
		deliveries := uint64(1)
		if meta != nil {
			deliveries = meta.NumDelivered
		}
		log.Error("forge job failed", slog.String("error", err.Error()),
			slog.Uint64("deliveries", deliveries))
		if deliveries >= dlqAfterDeliveries {
			w.toDLQ(msg, "max_deliveries")
			return
		}
		if err := msg.Nak(); err != nil {
			log.Warn("nak failed", slog.String("error", err.Error()))
		}
		return
	}
	if err := msg.Ack(); err != nil {
		log.Warn("ack failed", slog.String("error", err.Error()))
	}
}

func (w *Worker) toDLQ(msg jetstream.Msg, reason string) {
	out := nats.NewMsg(bus.SubjectForgeDLQ)
	out.Data = msg.Data()
	out.Header.Set("Dlq-Reason", reason)
	if err := w.NC.PublishMsg(out); err != nil {
		w.Logger.Error("dlq publish failed", slog.String("error", err.Error()))
		_ = msg.Nak()
		return
	}
	_ = msg.Ack()
}
