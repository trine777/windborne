package bus

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PGOutboxStore is the Postgres-backed outbox reader/marker used by Relay.
// Every service database owns an identical `outbox` table (migration_plan).
type PGOutboxStore struct {
	pool *pgxpool.Pool
}

func NewPGOutboxStore(pool *pgxpool.Pool) *PGOutboxStore {
	return &PGOutboxStore{pool: pool}
}

func (s *PGOutboxStore) FetchUnsent(ctx context.Context, limit int, excludeAggregates []string) ([]OutboxRow, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, aggregate_id, event_type, payload, occurred_at
		   FROM outbox
		  WHERE sent_at IS NULL
		    AND (
		      COALESCE(cardinality($2::text[]), 0) = 0
		      OR aggregate_id::text <> ALL($2::text[])
		    )
		  ORDER BY occurred_at ASC LIMIT $1`, limit, excludeAggregates)
	if err != nil {
		return nil, fmt.Errorf("fetch unsent outbox: %w", err)
	}
	defer rows.Close()
	var out []OutboxRow
	for rows.Next() {
		var row OutboxRow
		var payload []byte
		if err := rows.Scan(&row.ID, &row.AggregateID, &row.EventType, &payload, &row.OccurredAt); err != nil {
			return nil, err
		}
		row.Payload = json.RawMessage(payload)
		out = append(out, row)
	}
	return out, rows.Err()
}

func (s *PGOutboxStore) MarkSent(ctx context.Context, id string) error {
	_, err := s.pool.Exec(ctx, `UPDATE outbox SET sent_at = now() WHERE id = $1 AND sent_at IS NULL`, id)
	return err
}

func (s *PGOutboxStore) DeleteSentBefore(ctx context.Context, before time.Time, limit int) (int64, error) {
	tag, err := s.pool.Exec(ctx,
		`WITH doomed AS (
		   SELECT id FROM outbox
		    WHERE sent_at IS NOT NULL AND sent_at < $1
		    ORDER BY sent_at ASC
		    LIMIT $2
		 )
		 DELETE FROM outbox o USING doomed d WHERE o.id = d.id`,
		before, limit)
	if err != nil {
		return 0, fmt.Errorf("delete sent outbox: %w", err)
	}
	return tag.RowsAffected(), nil
}

// Stats powers outbox_unsent_rows / outbox_oldest_unsent_age_seconds gauges.
func (s *PGOutboxStore) Stats(ctx context.Context) (unsent int64, oldestAge time.Duration, err error) {
	var oldest *time.Time
	err = s.pool.QueryRow(ctx,
		`SELECT count(*), min(occurred_at) FROM outbox WHERE sent_at IS NULL`).Scan(&unsent, &oldest)
	if err != nil {
		return 0, 0, err
	}
	if oldest != nil {
		oldestAge = time.Since(*oldest)
	}
	return unsent, oldestAge, nil
}

// InsertOutboxTx appends one event row inside the caller's transaction so
// state change + event emission commit atomically.
func InsertOutboxTx(ctx context.Context, tx pgx.Tx, row OutboxRow) error {
	_, err := tx.Exec(ctx,
		`INSERT INTO outbox (id, aggregate_id, event_type, payload, occurred_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		row.ID, row.AggregateID, row.EventType, []byte(row.Payload), row.OccurredAt)
	return err
}

// PGDeadEventStore persists poison messages after MaxDeliver exhaustion.
type PGDeadEventStore struct {
	pool *pgxpool.Pool
}

func NewPGDeadEventStore(pool *pgxpool.Pool) *PGDeadEventStore {
	return &PGDeadEventStore{pool: pool}
}

func (s *PGDeadEventStore) InsertDeadEvent(ctx context.Context, event DeadEvent) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO dead_events (id, stream, subject, event_id, event_type, payload, error, deliveries, dead_at)
		 VALUES ($1, $2, $3, NULLIF($4,'')::uuid, $5, $6, $7, $8, $9)
		 ON CONFLICT (id) DO NOTHING`,
		event.ID, event.Stream, event.Subject, event.EventID, event.EventType,
		[]byte(event.Payload), event.Error, event.Deliveries, event.DeadAt)
	return err
}
