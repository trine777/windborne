package service

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetrySucceedsAfterTransientErrors(t *testing.T) {
	attempts := 0
	err := Retry(context.Background(), RetryConfig{Attempts: 3, Interval: time.Nanosecond}, "dep", func(context.Context) error {
		attempts++
		if attempts < 2 {
			return errors.New("not yet")
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Retry: %v", err)
	}
	if attempts != 2 {
		t.Fatalf("attempts = %d, want 2", attempts)
	}
}

func TestRetryReturnsLastError(t *testing.T) {
	err := Retry(context.Background(), RetryConfig{Attempts: 2, Interval: time.Nanosecond}, "dep", func(context.Context) error {
		return errors.New("down")
	})
	if err == nil {
		t.Fatal("Retry returned nil")
	}
}
