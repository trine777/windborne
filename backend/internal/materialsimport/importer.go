package materialsimport

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

// Importer drives the worker pool that posts entries to the nailforge
// intake endpoint. Idempotency lives server-side ((source, external_id)
// upsert), so retries and re-runs are safe.
type Importer struct {
	Endpoint    string // nailforge-control base URL, e.g. http://nailforge-control:8085
	Token       string // INTERNAL_TOKEN for the /internal/** guard
	Concurrency int
	Client      *http.Client
	Logf        func(format string, args ...any)

	// Backoff between retry attempts; tests shrink it.
	RetryDelay time.Duration
}

type Result struct {
	Upserted int
	Failed   int
	Errors   []string // first few failure messages
}

const maxAttempts = 3

func (im *Importer) logf(format string, args ...any) {
	if im.Logf != nil {
		im.Logf(format, args...)
	}
}

// Run consumes entries until the channel closes and posts each one.
// A non-2xx terminal answer or exhausted retries marks the entry failed
// without aborting the whole run; the caller decides on Result.Failed.
func (im *Importer) Run(ctx context.Context, entries <-chan Entry) (Result, error) {
	workers := im.Concurrency
	if workers <= 0 {
		workers = 8
	}
	client := im.Client
	if client == nil {
		client = &http.Client{Timeout: 60 * time.Second}
	}
	retryDelay := im.RetryDelay
	if retryDelay == 0 {
		retryDelay = 500 * time.Millisecond
	}

	var (
		upserted, failed atomic.Int64
		mu               sync.Mutex
		errs             []string
		wg               sync.WaitGroup
	)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for entry := range entries {
				if ctx.Err() != nil {
					failed.Add(1)
					continue
				}
				if err := im.upsertOne(ctx, client, retryDelay, entry); err != nil {
					failed.Add(1)
					mu.Lock()
					if len(errs) < 10 {
						errs = append(errs, fmt.Sprintf("%s/%s: %v", entry.Source, entry.ExternalID, err))
					}
					mu.Unlock()
					continue
				}
				if n := upserted.Add(1); n%2000 == 0 {
					im.logf("progress: %d upserted", n)
				}
			}
		}()
	}
	wg.Wait()
	res := Result{Upserted: int(upserted.Load()), Failed: int(failed.Load()), Errors: errs}
	if ctx.Err() != nil {
		return res, ctx.Err()
	}
	return res, nil
}

func (im *Importer) upsertOne(ctx context.Context, client *http.Client, retryDelay time.Duration, entry Entry) error {
	body, err := json.Marshal(entry)
	if err != nil {
		return err
	}
	var lastErr error
	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if attempt > 1 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt-1) * retryDelay):
			}
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			im.Endpoint+"/internal/ops/materials", bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Internal-Token", im.Token)

		resp, err := client.Do(req)
		if err != nil {
			lastErr = err // network transient: retry
			continue
		}
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		resp.Body.Close()
		switch {
		case resp.StatusCode >= 200 && resp.StatusCode < 300:
			return nil
		case resp.StatusCode >= 500:
			lastErr = fmt.Errorf("http %d: %s", resp.StatusCode, bytes.TrimSpace(snippet))
			continue // server transient: retry
		default:
			// 4xx is terminal: validation/auth problems never heal on retry.
			return fmt.Errorf("http %d: %s", resp.StatusCode, bytes.TrimSpace(snippet))
		}
	}
	return fmt.Errorf("after %d attempts: %w", maxAttempts, lastErr)
}
