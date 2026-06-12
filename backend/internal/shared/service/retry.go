package service

import (
	"context"
	"fmt"
	"time"
)

type RetryConfig struct {
	Attempts int
	Interval time.Duration
}

var DefaultDependencyRetry = RetryConfig{Attempts: 30, Interval: time.Second}

func Retry(ctx context.Context, cfg RetryConfig, name string, fn func(context.Context) error) error {
	if cfg.Attempts <= 0 {
		cfg.Attempts = 1
	}
	var last error
	for attempt := 1; attempt <= cfg.Attempts; attempt++ {
		if err := fn(ctx); err != nil {
			last = err
		} else {
			return nil
		}
		if attempt == cfg.Attempts {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(cfg.Interval):
		}
	}
	return fmt.Errorf("%s unavailable after %d attempts: %w", name, cfg.Attempts, last)
}
