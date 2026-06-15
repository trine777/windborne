// Package idem implements the per-service idempotency_keys dedup floor
// for header:Idempotency-Key endpoints (api_spec §0, 24h window).
package idem

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

const Window = 24 * time.Hour

// ErrKeyConflict means the same key was reused with a different request
// body (client bug); callers should return 409.
var ErrKeyConflict = errors.New("idempotency key reused with different request")

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func HashRequest(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// Begin claims the key. Returns (replay=false) when this caller owns the
// first execution, or (replay=true, saved response) when a completed
// execution exists.
func (s *Store) Begin(ctx context.Context, key, endpoint, accountID string, requestHash string) (replay bool, response []byte, err error) {
	_, err = s.pool.Exec(ctx,
		`INSERT INTO idempotency_keys (key, endpoint, account_id, request_hash, created_at, expires_at)
		 VALUES ($1, $2, $3, $4, now(), now() + $5::interval)`,
		key, endpoint, accountID, requestHash, Window.String())
	if err == nil {
		return false, nil, nil
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) || pgErr.Code != "23505" {
		return false, nil, err
	}

	var storedHash string
	var storedResponse []byte
	row := s.pool.QueryRow(ctx,
		`SELECT request_hash, response FROM idempotency_keys
		  WHERE key = $1 AND expires_at > now()`, key)
	if err := row.Scan(&storedHash, &storedResponse); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			// Expired row: atomically claim the replacement. The guard
			// `expires_at <= now()` + RowsAffected makes exactly one of N
			// concurrent retries on an expired key win; the old blind UPDATE
			// let every concurrent caller return replay=false -> double
			// execution on an expired key.
			tag, uerr := s.pool.Exec(ctx,
				`UPDATE idempotency_keys
				    SET endpoint=$2, account_id=$3, request_hash=$4, response=NULL,
				        created_at=now(), expires_at=now()+$5::interval
				  WHERE key=$1 AND expires_at <= now()`,
				key, endpoint, accountID, requestHash, Window.String())
			if uerr != nil {
				return false, nil, uerr
			}
			if tag.RowsAffected() == 1 {
				return false, nil, nil // claimed the expired key; we own execution
			}
			// Lost the race: another caller replaced it first. Re-read the now
			// live row and apply the normal replay/conflict decision.
			if err := s.pool.QueryRow(ctx,
				`SELECT request_hash, response FROM idempotency_keys
				  WHERE key=$1 AND expires_at > now()`, key).
				Scan(&storedHash, &storedResponse); err != nil {
				return false, nil, err
			}
			if storedHash != requestHash {
				return false, nil, ErrKeyConflict
			}
			return true, storedResponse, nil
		}
		return false, nil, err
	}
	if storedHash != requestHash {
		return false, nil, ErrKeyConflict
	}
	if storedResponse == nil {
		// First execution still in flight; treat as replay of accepted
		// request — caller decides (usually 409 retry-later or wait).
		return true, nil, nil
	}
	return true, storedResponse, nil
}

// Forget releases an in-flight key (response IS NULL) so a client can retry
// after the handler failed before producing any side effect / result. It is a
// no-op once a response is stored, so a completed execution stays deduped.
func (s *Store) Forget(ctx context.Context, key string) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM idempotency_keys WHERE key = $1 AND response IS NULL`, key)
	return err
}

// Complete saves the response snapshot for replays.
func (s *Store) Complete(ctx context.Context, key string, response any) error {
	raw, err := json.Marshal(response)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx,
		`UPDATE idempotency_keys SET response = $2 WHERE key = $1`, key, raw)
	return err
}
