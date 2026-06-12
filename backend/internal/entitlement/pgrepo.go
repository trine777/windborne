package entitlement

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/httpapi"
)

// PGRepository is the entitlement_db adapter: entitlements +
// asset_access_log + outbox, with the event row inserted in the same
// transaction as the state change (INV-5).
type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository {
	return &PGRepository{pool: pool}
}

const entitlementColumns = `id, account_id, kind, ref, validity_from, validity_to, status, granted_at`

// Grant inserts the entitlement and its AssetGranted outbox row in one
// read-committed transaction; uq_entitlement_grant makes replays a
// no-op that returns the prior row (created=false, no event).
func (r *PGRepository) Grant(ctx context.Context, accountID string, kind Kind, ref string, now time.Time) (Entitlement, bool, error) {
	var ent Entitlement
	var created bool
	err := r.inTx(ctx, func(tx pgx.Tx) error {
		ent = Entitlement{}
		created = false

		id := NewUUID()
		row := tx.QueryRow(ctx,
			`INSERT INTO entitlements (id, account_id, kind, ref, status, granted_at)
			 VALUES ($1, $2, $3, $4, 'active', $5)
			 ON CONFLICT ON CONSTRAINT uq_entitlement_grant DO NOTHING
			 RETURNING `+entitlementColumns,
			id, accountID, string(kind), ref, now.UTC())
		switch scanErr := scanEntitlement(row, &ent); {
		case scanErr == nil:
			created = true
		case errors.Is(scanErr, pgx.ErrNoRows):
			// Replay: read the existing grant inside the same tx.
			existing := tx.QueryRow(ctx,
				`SELECT `+entitlementColumns+` FROM entitlements
				  WHERE account_id = $1 AND kind = $2 AND ref = $3`,
				accountID, string(kind), ref)
			if err := scanEntitlement(existing, &ent); err != nil {
				return fmt.Errorf("load existing entitlement: %w", err)
			}
			return nil
		default:
			return fmt.Errorf("insert entitlement: %w", scanErr)
		}

		payload, err := json.Marshal(events.AssetGranted{
			EntitlementID: ent.ID,
			AccountID:     ent.AccountID,
			AssetRef:      ent.Ref,
		})
		if err != nil {
			return fmt.Errorf("marshal AssetGranted: %w", err)
		}
		return bus.InsertOutboxTx(ctx, tx, bus.OutboxRow{
			ID:          NewUUID(),
			AggregateID: ent.ID,
			EventType:   events.EventAssetGranted,
			Payload:     payload,
			OccurredAt:  now.UTC(),
		})
	})
	if err != nil {
		return Entitlement{}, false, err
	}
	return ent, created, nil
}

func (r *PGRepository) Find(ctx context.Context, accountID string, kind Kind, ref string) (Entitlement, bool, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+entitlementColumns+` FROM entitlements
		  WHERE account_id = $1 AND kind = $2 AND ref = $3`,
		accountID, string(kind), ref)
	var ent Entitlement
	if err := scanEntitlement(row, &ent); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Entitlement{}, false, nil
		}
		return Entitlement{}, false, fmt.Errorf("find entitlement: %w", err)
	}
	return ent, true, nil
}

// AppendAccessLog writes the audit row and its AssetAccessIssued outbox
// row in one transaction (access fact, NOT a re-grant).
func (r *PGRepository) AppendAccessLog(ctx context.Context, accountID string, assetRef string, now time.Time) (AccessLogEntry, error) {
	entry := AccessLogEntry{
		ID:        NewUUID(),
		AccountID: accountID,
		AssetRef:  assetRef,
		IssuedAt:  now.UTC(),
	}
	err := r.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`INSERT INTO asset_access_log (id, account_id, asset_ref, issued_at)
			 VALUES ($1, $2, $3, $4)`,
			entry.ID, entry.AccountID, entry.AssetRef, entry.IssuedAt); err != nil {
			return fmt.Errorf("insert access log: %w", err)
		}
		payload, err := json.Marshal(events.AssetAccessIssued{
			AccountID: entry.AccountID,
			AssetRef:  entry.AssetRef,
			IssuedAt:  entry.IssuedAt.Format(time.RFC3339Nano),
		})
		if err != nil {
			return fmt.Errorf("marshal AssetAccessIssued: %w", err)
		}
		return bus.InsertOutboxTx(ctx, tx, bus.OutboxRow{
			ID:          NewUUID(),
			AggregateID: entry.ID,
			EventType:   events.EventAssetAccessIssued,
			Payload:     payload,
			OccurredAt:  entry.IssuedAt,
		})
	})
	if err != nil {
		return AccessLogEntry{}, err
	}
	return entry, nil
}

func (r *PGRepository) ListEntitlements(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]Entitlement, error) {
	cursorAt, cursorID := cursorArgs(cursor)
	rows, err := r.pool.Query(ctx,
		`SELECT `+entitlementColumns+` FROM entitlements
		  WHERE account_id = $1 AND kind = 'asset'
		    AND ($2::timestamptz IS NULL OR (granted_at, id) < ($2::timestamptz, $3::uuid))
		  ORDER BY granted_at DESC, id DESC
		  LIMIT $4`,
		accountID, cursorAt, cursorID, limit+1)
	if err != nil {
		return nil, fmt.Errorf("list entitlements: %w", err)
	}
	defer rows.Close()

	var out []Entitlement
	for rows.Next() {
		var ent Entitlement
		if err := scanEntitlement(rows, &ent); err != nil {
			return nil, fmt.Errorf("scan entitlement: %w", err)
		}
		out = append(out, ent)
	}
	return out, rows.Err()
}

func (r *PGRepository) ListAccessLog(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]AccessLogEntry, error) {
	cursorAt, cursorID := cursorArgs(cursor)
	rows, err := r.pool.Query(ctx,
		`SELECT id, account_id, asset_ref, issued_at FROM asset_access_log
		  WHERE account_id = $1
		    AND ($2::timestamptz IS NULL OR (issued_at, id) < ($2::timestamptz, $3::uuid))
		  ORDER BY issued_at DESC, id DESC
		  LIMIT $4`,
		accountID, cursorAt, cursorID, limit+1)
	if err != nil {
		return nil, fmt.Errorf("list access log: %w", err)
	}
	defer rows.Close()

	var out []AccessLogEntry
	for rows.Next() {
		var entry AccessLogEntry
		if err := rows.Scan(&entry.ID, &entry.AccountID, &entry.AssetRef, &entry.IssuedAt); err != nil {
			return nil, fmt.Errorf("scan access log: %w", err)
		}
		out = append(out, entry)
	}
	return out, rows.Err()
}

func (r *PGRepository) inTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func cursorArgs(cursor *httpapi.Cursor) (at *time.Time, id *string) {
	if cursor == nil {
		return nil, nil
	}
	t := cursor.CreatedAt
	i := cursor.ID
	return &t, &i
}

type rowScanner interface {
	Scan(dest ...any) error
}

func scanEntitlement(row rowScanner, ent *Entitlement) error {
	var kind, status string
	if err := row.Scan(&ent.ID, &ent.AccountID, &kind, &ent.Ref,
		&ent.ValidityFrom, &ent.ValidityTo, &status, &ent.GrantedAt); err != nil {
		return err
	}
	ent.Kind = Kind(kind)
	ent.Status = Status(status)
	return nil
}
