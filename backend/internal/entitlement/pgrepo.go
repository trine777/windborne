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
			// Replay: a removed-then-regranted asset reappears in the library
			// (entitlement-0003 §决策2 recovery), so clear removed_at first.
			if _, err := tx.Exec(ctx,
				`UPDATE entitlements SET removed_at = NULL
				  WHERE account_id = $1 AND kind = $2 AND ref = $3 AND removed_at IS NOT NULL`,
				accountID, string(kind), ref); err != nil {
				return fmt.Errorf("reset removed_at: %w", err)
			}
			// Read the existing grant inside the same tx.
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
	// LEFT JOIN asset_details so library rows carry the assetized form
	// when present (skills_rename_assetize_spec §B); d.title NULL = no
	// detail filled.
	rows, err := r.pool.Query(ctx,
		`SELECT e.id, e.account_id, e.kind, e.ref, e.validity_from, e.validity_to,
		        e.status, e.granted_at,
		        d.title, d.summary, d.category, d.tags, d.positioning,
		        d.source_skill_id, d.created_at, d.updated_at
		   FROM entitlements e
		   LEFT JOIN asset_details d
		     ON d.account_id = e.account_id AND d.asset_ref = e.ref
		  WHERE e.account_id = $1 AND e.kind = 'asset' AND e.removed_at IS NULL
		    AND ($2::timestamptz IS NULL OR (e.granted_at, e.id) < ($2::timestamptz, $3::uuid))
		  ORDER BY e.granted_at DESC, e.id DESC
		  LIMIT $4`,
		accountID, cursorAt, cursorID, limit+1)
	if err != nil {
		return nil, fmt.Errorf("list entitlements: %w", err)
	}
	defer rows.Close()

	var out []Entitlement
	for rows.Next() {
		var (
			ent          Entitlement
			kind, status string
			title        *string
			summary      *string
			category     *string
			tags         []string
			positioning  *string
			sourceSkill  *string
			detailCreate *time.Time
			detailUpdate *time.Time
		)
		if err := rows.Scan(&ent.ID, &ent.AccountID, &kind, &ent.Ref,
			&ent.ValidityFrom, &ent.ValidityTo, &status, &ent.GrantedAt,
			&title, &summary, &category, &tags, &positioning,
			&sourceSkill, &detailCreate, &detailUpdate); err != nil {
			return nil, fmt.Errorf("scan entitlement: %w", err)
		}
		ent.Kind = Kind(kind)
		ent.Status = Status(status)
		if title != nil {
			if tags == nil {
				tags = []string{}
			}
			ent.Detail = &AssetDetail{
				AccountID: ent.AccountID, AssetRef: ent.Ref,
				Title: *title, Summary: deref(summary), Category: deref(category),
				Tags: tags, Positioning: deref(positioning),
				SourceSkillID: deref(sourceSkill),
				CreatedAt:     derefTime(detailCreate), UpdatedAt: derefTime(detailUpdate),
			}
		}
		out = append(out, ent)
	}
	return out, rows.Err()
}

const assetDetailColumns = `account_id, asset_ref, title, summary, category, tags,
	positioning, source_skill_id, created_at, updated_at`

// Assetize grants the asset entitlement (idempotent, AssetGranted on
// first insert) and upserts the asset_details form in one transaction
// (skills_rename_assetize_spec §B).
func (r *PGRepository) Assetize(ctx context.Context, detail AssetDetail, now time.Time) (AssetDetail, error) {
	var stored AssetDetail
	err := r.inTx(ctx, func(tx pgx.Tx) error {
		id := NewUUID()
		row := tx.QueryRow(ctx,
			`INSERT INTO entitlements (id, account_id, kind, ref, status, granted_at)
			 VALUES ($1, $2, 'asset', $3, 'active', $4)
			 ON CONFLICT ON CONSTRAINT uq_entitlement_grant DO NOTHING
			 RETURNING id`,
			id, detail.AccountID, detail.AssetRef, now.UTC())
		var grantedID string
		switch scanErr := row.Scan(&grantedID); {
		case scanErr == nil:
			payload, mErr := json.Marshal(events.AssetGranted{
				EntitlementID: grantedID, AccountID: detail.AccountID, AssetRef: detail.AssetRef,
			})
			if mErr != nil {
				return fmt.Errorf("marshal AssetGranted: %w", mErr)
			}
			if err := bus.InsertOutboxTx(ctx, tx, bus.OutboxRow{
				ID: NewUUID(), AggregateID: grantedID, EventType: events.EventAssetGranted,
				Payload: payload, OccurredAt: now.UTC(),
			}); err != nil {
				return err
			}
		case errors.Is(scanErr, pgx.ErrNoRows):
			// Replay: entitlement already granted, no event. Re-assetize of a
			// removed asset un-hides it (entitlement-0003 §决策2 recovery).
			if _, err := tx.Exec(ctx,
				`UPDATE entitlements SET removed_at = NULL
				  WHERE account_id = $1 AND kind = 'asset' AND ref = $2 AND removed_at IS NOT NULL`,
				detail.AccountID, detail.AssetRef); err != nil {
				return fmt.Errorf("reset removed_at: %w", err)
			}
		default:
			return fmt.Errorf("grant entitlement: %w", scanErr)
		}

		tags := detail.Tags
		if tags == nil {
			tags = []string{}
		}
		drow := tx.QueryRow(ctx,
			`INSERT INTO asset_details (account_id, asset_ref, title, summary, category,
			   tags, positioning, source_skill_id, created_at, updated_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,NULLIF($8,'')::uuid,$9,$9)
			 ON CONFLICT (account_id, asset_ref) DO UPDATE SET
			   title=EXCLUDED.title, summary=EXCLUDED.summary, category=EXCLUDED.category,
			   tags=EXCLUDED.tags, positioning=EXCLUDED.positioning,
			   source_skill_id=COALESCE(EXCLUDED.source_skill_id, asset_details.source_skill_id),
			   updated_at=EXCLUDED.updated_at
			 RETURNING `+assetDetailColumns,
			detail.AccountID, detail.AssetRef, detail.Title, detail.Summary, detail.Category,
			tags, detail.Positioning, detail.SourceSkillID, now.UTC())
		return scanAssetDetail(drow, &stored)
	})
	if err != nil {
		return AssetDetail{}, err
	}
	return stored, nil
}

func (r *PGRepository) GetAssetDetail(ctx context.Context, accountID, assetRef string) (AssetDetail, bool, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+assetDetailColumns+` FROM asset_details
		  WHERE account_id = $1 AND asset_ref = $2`,
		accountID, assetRef)
	var detail AssetDetail
	if err := scanAssetDetail(row, &detail); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return AssetDetail{}, false, nil
		}
		return AssetDetail{}, false, fmt.Errorf("get asset detail: %w", err)
	}
	return detail, true, nil
}

// RemoveFromLibrary soft-removes the (account_id, kind=asset, ref) grant
// (entitlement-0003 §决策2): stamps removed_at while keeping the row +
// asset_details. The download/check predicate (Find) never reads removed_at,
// so payment/ownership is unaffected; only /me/library hides it. Idempotent:
// a CTE distinguishes "grant exists" (hit) from "already removed" so a
// re-remove is a no-op hit=true; only a missing grant returns hit=false.
func (r *PGRepository) RemoveFromLibrary(ctx context.Context, accountID, assetRef string, now time.Time) (bool, error) {
	var exists bool
	err := r.pool.QueryRow(ctx,
		`WITH found AS (
		   SELECT id FROM entitlements
		    WHERE account_id = $1 AND kind = 'asset' AND ref = $2
		 ), upd AS (
		   UPDATE entitlements SET removed_at = $3
		    WHERE account_id = $1 AND kind = 'asset' AND ref = $2 AND removed_at IS NULL
		   RETURNING id
		 )
		 SELECT EXISTS (SELECT 1 FROM found)`,
		accountID, assetRef, now.UTC()).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("remove from library: %w", err)
	}
	return exists, nil
}

func scanAssetDetail(row rowScanner, detail *AssetDetail) error {
	var sourceSkill *string
	if err := row.Scan(&detail.AccountID, &detail.AssetRef, &detail.Title, &detail.Summary,
		&detail.Category, &detail.Tags, &detail.Positioning, &sourceSkill,
		&detail.CreatedAt, &detail.UpdatedAt); err != nil {
		return err
	}
	detail.SourceSkillID = deref(sourceSkill)
	if detail.Tags == nil {
		detail.Tags = []string{}
	}
	return nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func derefTime(t *time.Time) time.Time {
	if t == nil {
		return time.Time{}
	}
	return *t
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
