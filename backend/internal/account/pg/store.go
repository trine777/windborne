// Package pg is the Postgres implementation of the account Store port
// (app.Store/app.Tx) over the migrations/account schema. Every InTx runs
// SERIALIZABLE with 40001 retry (O2); outbox rows commit in the same tx.
package pg

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/account/app"
	"github.com/windborne/backend/internal/account/domain"
	"github.com/windborne/backend/internal/shared/db"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

var _ app.Store = (*Store)(nil)

func (s *Store) InTx(ctx context.Context, fn func(tx app.Tx) error) error {
	return db.RunSerializable(ctx, s.pool, func(tx pgx.Tx) error {
		return fn(&pgTx{tx: tx})
	})
}

// translate maps pgx/Postgres errors onto the storage sentinels.
func translate(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return app.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505": // unique_violation
			if pgErr.ConstraintName == "uq_identity_provider" {
				return app.ErrIdentityConflict
			}
			return app.ErrDuplicate
		case "22P02": // invalid uuid text -> the row cannot exist
			return app.ErrNotFound
		}
	}
	return err
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// ---- Store reads (pool, outside tx) ----

func (s *Store) GetWallet(ctx context.Context, accountID string) (domain.Wallet, error) {
	return getWallet(ctx, s.pool, accountID)
}

func (s *Store) GetAccount(ctx context.Context, accountID string) (domain.Account, error) {
	return getAccount(ctx, s.pool, accountID)
}

func (s *Store) ListIdentities(ctx context.Context, accountID string) ([]domain.Identity, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, account_id, provider, provider_uid, linked_at
		   FROM identities WHERE account_id = $1 ORDER BY linked_at ASC`, accountID)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	out := make([]domain.Identity, 0)
	for rows.Next() {
		var id domain.Identity
		if err := rows.Scan(&id.ID, &id.AccountID, &id.Provider, &id.ProviderUID, &id.LinkedAt); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, translate(rows.Err())
}

func (s *Store) LedgerPage(ctx context.Context, accountID string, cursorCreatedAt *time.Time, cursorID string, limit int) ([]domain.LedgerEntry, error) {
	var (
		rows pgx.Rows
		err  error
	)
	if cursorCreatedAt == nil {
		rows, err = s.pool.Query(ctx,
			`SELECT id, account_id, delta, reason, ref_no, created_at
			   FROM credit_ledger WHERE account_id = $1
			  ORDER BY created_at DESC, id DESC LIMIT $2`, accountID, limit+1)
	} else {
		rows, err = s.pool.Query(ctx,
			`SELECT id, account_id, delta, reason, ref_no, created_at
			   FROM credit_ledger WHERE account_id = $1
			    AND (created_at, id) < ($2, $3::uuid)
			  ORDER BY created_at DESC, id DESC LIMIT $4`,
			accountID, *cursorCreatedAt, cursorID, limit+1)
	}
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	return scanLedger(rows)
}

func (s *Store) RecentLedger(ctx context.Context, accountID string, limit int) ([]domain.LedgerEntry, error) {
	entries, err := s.LedgerPage(ctx, accountID, nil, "", limit)
	if err != nil {
		return nil, err
	}
	if len(entries) > limit {
		entries = entries[:limit]
	}
	return entries, nil
}

func (s *Store) HeldReservations(ctx context.Context, accountID string) ([]domain.Reservation, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, account_id, amount, kind, ref_no, state, expires_at, created_at
		   FROM reservations WHERE account_id = $1 AND state = 'held'
		  ORDER BY created_at ASC`, accountID)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	return scanReservations(rows)
}

func (s *Store) ExpiredHeldReservations(ctx context.Context, now time.Time, limit int) ([]domain.Reservation, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT id, account_id, amount, kind, ref_no, state, expires_at, created_at
		   FROM reservations WHERE state = 'held' AND expires_at < $1
		  ORDER BY expires_at ASC LIMIT $2`, now, limit)
	if err != nil {
		return nil, translate(err)
	}
	defer rows.Close()
	return scanReservations(rows)
}

func (s *Store) AuditLedgerInvariants(ctx context.Context) (int, error) {
	var violations int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM wallets w
		LEFT JOIN (SELECT account_id, SUM(delta) AS total
		             FROM credit_ledger GROUP BY account_id) l ON l.account_id = w.account_id
		LEFT JOIN (SELECT account_id, SUM(amount) AS held
		             FROM reservations WHERE kind = 'paid' AND state = 'held'
		            GROUP BY account_id) r ON r.account_id = w.account_id
		WHERE w.balance <> COALESCE(l.total, 0) OR w.reserved <> COALESCE(r.held, 0)`).Scan(&violations)
	return violations, translate(err)
}

func (s *Store) OutboxStats(ctx context.Context) (int64, time.Duration, error) {
	var unsent int64
	var oldest *time.Time
	err := s.pool.QueryRow(ctx,
		`SELECT count(*), min(occurred_at) FROM outbox WHERE sent_at IS NULL`).Scan(&unsent, &oldest)
	if err != nil {
		return 0, 0, translate(err)
	}
	var age time.Duration
	if oldest != nil {
		age = time.Since(*oldest)
	}
	return unsent, age, nil
}

// ---- shared row helpers ----

func getAccount(ctx context.Context, q querier, accountID string) (domain.Account, error) {
	var a domain.Account
	err := q.QueryRow(ctx,
		`SELECT id, status, created_at, updated_at FROM accounts WHERE id = $1`, accountID).
		Scan(&a.ID, &a.Status, &a.CreatedAt, &a.UpdatedAt)
	return a, translate(err)
}

func getWallet(ctx context.Context, q querier, accountID string) (domain.Wallet, error) {
	var w domain.Wallet
	err := q.QueryRow(ctx,
		`SELECT account_id, balance, reserved, free_forge_quota, updated_at
		   FROM wallets WHERE account_id = $1`, accountID).
		Scan(&w.AccountID, &w.Balance, &w.Reserved, &w.FreeForgeQuota, &w.UpdatedAt)
	return w, translate(err)
}

func scanLedger(rows pgx.Rows) ([]domain.LedgerEntry, error) {
	out := make([]domain.LedgerEntry, 0)
	for rows.Next() {
		var e domain.LedgerEntry
		if err := rows.Scan(&e.ID, &e.AccountID, &e.Delta, &e.Reason, &e.RefNo, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, translate(rows.Err())
}

func scanReservations(rows pgx.Rows) ([]domain.Reservation, error) {
	out := make([]domain.Reservation, 0)
	for rows.Next() {
		r, err := scanReservation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, translate(rows.Err())
}

func scanReservation(row pgx.Row) (domain.Reservation, error) {
	var r domain.Reservation
	var createdAt time.Time
	err := row.Scan(&r.ID, &r.AccountID, &r.Amount, &r.Kind, &r.RefNo, &r.State, &r.ExpiresAt, &createdAt)
	if err != nil {
		return domain.Reservation{}, translate(err)
	}
	r.UpdatedAt = createdAt
	return r, nil
}
