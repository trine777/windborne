package bus

import (
	"context"
	"encoding/json"
	"time"
)

type EnvelopePublisher interface {
	PublishEnvelope(ctx context.Context, subject string, envelope json.RawMessage, msgID string) error
}

type OutboxRow struct {
	ID          string
	AggregateID string
	EventType   string
	Payload     json.RawMessage
	OccurredAt  time.Time
}

type OutboxStore interface {
	FetchUnsent(ctx context.Context, limit int, excludeAggregates []string) ([]OutboxRow, error)
	MarkSent(ctx context.Context, id string) error
	DeleteSentBefore(ctx context.Context, before time.Time, limit int) (int64, error)
}

type DeadEvent struct {
	ID         string
	Stream     string
	Subject    string
	EventID    string
	EventType  string
	Payload    json.RawMessage
	Error      string
	Deliveries int
	DeadAt     time.Time
}

type DeadEventStore interface {
	InsertDeadEvent(ctx context.Context, event DeadEvent) error
}
