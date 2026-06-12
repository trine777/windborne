// Package postgres provides the shared pgx pool bootstrap used by all
// stateful services: connect, ping with startup retry, and pool defaults.
package postgres

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	// StartupRetryAttempts/-Interval follow ops_and_deploy startup rules:
	// dependency not ready => retry up to 30 times at 1s, then fail fast.
	StartupRetryAttempts = 30
	StartupRetryInterval = time.Second
)

func Connect(ctx context.Context, databaseURL string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MaxConnLifetime = time.Hour

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := PingWithRetry(ctx, pool); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func PingWithRetry(ctx context.Context, pool *pgxpool.Pool) error {
	var lastErr error
	for attempt := 1; attempt <= StartupRetryAttempts; attempt++ {
		pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		lastErr = pool.Ping(pingCtx)
		cancel()
		if lastErr == nil {
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(StartupRetryInterval):
		}
	}
	return fmt.Errorf("database ping failed after %d attempts: %w", StartupRetryAttempts, lastErr)
}
