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
			// Expired row: replace and own the execution.
			_, err = s.pool.Exec(ctx,
				`UPDATE idempotency_keys
				    SET endpoint=$2, account_id=$3, request_hash=$4, response=NULL,
				        created_at=now(), expires_at=now()+$5::interval
				  WHERE key=$1`,
				key, endpoint, accountID, requestHash, Window.String())
			return false, nil, err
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
