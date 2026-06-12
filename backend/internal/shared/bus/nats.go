package bus

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/windborne/backend/internal/shared/config"
)

const (
	connectRetryAttempts = 30
	connectRetryInterval = time.Second
)

// Connect dials NATS with the standard 30x1s startup retry.
func Connect(ctx context.Context, url string) (*nats.Conn, error) {
	var lastErr error
	for attempt := 1; attempt <= connectRetryAttempts; attempt++ {
		nc, err := nats.Connect(url,
			nats.MaxReconnects(-1),
			nats.ReconnectWait(2*time.Second),
		)
		if err == nil {
			return nc, nil
		}
		lastErr = err
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(connectRetryInterval):
		}
	}
	return nil, fmt.Errorf("nats connect failed after %d attempts: %w", connectRetryAttempts, lastErr)
}

// EnsureTopology idempotently creates/updates the streams owned by this
// service and the durable consumers this service reads from.
func EnsureTopology(ctx context.Context, nc *nats.Conn, service config.ServiceName) error {
	js, err := jetstream.New(nc)
	if err != nil {
		return fmt.Errorf("jetstream context: %w", err)
	}
	for _, spec := range StreamsForOwner(service) {
		if _, err := js.CreateOrUpdateStream(ctx, streamConfig(spec)); err != nil {
			return fmt.Errorf("ensure stream %s: %w", spec.Name, err)
		}
	}
	for _, spec := range ConsumersForService(service) {
		// Consumer streams may be owned by another service; create the
		// stream first so boot order between services does not matter.
		if err := ensureStreamByName(ctx, js, spec.Stream); err != nil {
			return err
		}
		if _, err := js.CreateOrUpdateConsumer(ctx, spec.Stream, consumerConfig(spec)); err != nil {
			return fmt.Errorf("ensure consumer %s on %s: %w", spec.Durable, spec.Stream, err)
		}
	}
	return nil
}

func ensureStreamByName(ctx context.Context, js jetstream.JetStream, name string) error {
	for _, spec := range DomainStreams() {
		if spec.Name == name {
			if _, err := js.CreateOrUpdateStream(ctx, streamConfig(spec)); err != nil {
				return fmt.Errorf("ensure stream %s: %w", name, err)
			}
			return nil
		}
	}
	return fmt.Errorf("unknown stream %s", name)
}

func streamConfig(spec StreamSpec) jetstream.StreamConfig {
	cfg := jetstream.StreamConfig{
		Name:       spec.Name,
		Subjects:   spec.Subjects,
		Storage:    jetstream.FileStorage,
		Replicas:   spec.Replicas,
		MaxAge:     spec.MaxAge,
		Duplicates: spec.Duplicates,
	}
	switch spec.Retention {
	case RetentionWorkQueue:
		cfg.Retention = jetstream.WorkQueuePolicy
	default:
		cfg.Retention = jetstream.LimitsPolicy
	}
	return cfg
}

func consumerConfig(spec ConsumerSpec) jetstream.ConsumerConfig {
	return jetstream.ConsumerConfig{
		Durable:       spec.Durable,
		FilterSubject: spec.FilterSubject,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       spec.AckWait,
		MaxDeliver:    spec.MaxDeliver,
		BackOff:       spec.Backoff,
		DeliverPolicy: jetstream.DeliverAllPolicy,
	}
}

// JetStreamPublisher publishes envelopes with Nats-Msg-Id deduplication.
type JetStreamPublisher struct {
	js jetstream.JetStream
}

func NewJetStreamPublisher(nc *nats.Conn) (*JetStreamPublisher, error) {
	js, err := jetstream.New(nc)
	if err != nil {
		return nil, err
	}
	return &JetStreamPublisher{js: js}, nil
}

func (p *JetStreamPublisher) PublishEnvelope(ctx context.Context, subject string, envelope json.RawMessage, msgID string) error {
	msg := &nats.Msg{Subject: subject, Data: envelope, Header: nats.Header{}}
	if msgID != "" {
		msg.Header.Set("Nats-Msg-Id", msgID)
	}
	_, err := p.js.PublishMsg(ctx, msg)
	return err
}
