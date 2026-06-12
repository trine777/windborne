// Package embedclient is the HTTP client for the self-hosted embedding
// service (forge_order_loop_spec §9.3): TEI (text-embeddings-inference)
// native `POST /embed` shape, BGE-M3 dense vectors. Callers own the
// degradation posture -- every error here must downgrade retrieval to
// pure FTS, never block forging.
package embedclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// Client is the embedding port. Embed returns one vector per input text,
// each of the configured dimension.
type Client interface {
	Embed(ctx context.Context, texts []string) ([][]float32, error)
}

// ErrDimensionMismatch guards the HNSW column: a vector of the wrong
// dimension must never reach the materials table.
var ErrDimensionMismatch = errors.New("embedding dimension mismatch")

const (
	maxAttempts  = 3 // 1 call + 2 retries on network/5xx
	retryBackoff = 500 * time.Millisecond
)

// HTTP talks to the TEI service. The per-call deadline is owned by the
// caller's context (query side ~3s, ingest side ~60s); the zero-value
// http.Client carries no extra timeout so the context rules.
type HTTP struct {
	BaseURL    string
	Model      string // recorded by callers into materials.embedding_model
	Dim        int
	HTTPClient *http.Client
}

func NewHTTP(baseURL, model string, dim int) *HTTP {
	return &HTTP{BaseURL: baseURL, Model: model, Dim: dim, HTTPClient: &http.Client{}}
}

func (c *HTTP) Embed(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, nil
	}
	payload, err := json.Marshal(map[string]any{"inputs": texts})
	if err != nil {
		return nil, err
	}

	var lastErr error
	for attempt := 0; attempt < maxAttempts; attempt++ {
		if attempt > 0 {
			backoff := retryBackoff << (attempt - 1)
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(backoff):
			}
		}
		vecs, retryable, err := c.once(ctx, payload)
		if err == nil {
			return vecs, nil
		}
		lastErr = err
		if !retryable {
			return nil, err
		}
	}
	return nil, lastErr
}

// once performs a single /embed call; retryable marks network errors and
// 5xx answers (4xx and dimension mismatches are terminal).
func (c *HTTP) once(ctx context.Context, payload []byte) ([][]float32, bool, error) {
	url := strings.TrimRight(c.BaseURL, "/") + "/embed"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Content-Type", "application/json")

	client := c.HTTPClient
	if client == nil {
		client = &http.Client{}
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, true, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 500 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return nil, true, fmt.Errorf("embedding service %d: %s", resp.StatusCode, strings.TrimSpace(string(snippet)))
	}
	if resp.StatusCode >= 400 {
		snippet, _ := io.ReadAll(io.LimitReader(resp.Body, 256))
		return nil, false, fmt.Errorf("embedding request rejected %d: %s", resp.StatusCode, strings.TrimSpace(string(snippet)))
	}

	var vecs [][]float32
	if err := json.NewDecoder(resp.Body).Decode(&vecs); err != nil {
		return nil, false, fmt.Errorf("decode embedding response: %w", err)
	}
	for _, v := range vecs {
		if c.Dim > 0 && len(v) != c.Dim {
			return nil, false, fmt.Errorf("%w: got %d want %d", ErrDimensionMismatch, len(v), c.Dim)
		}
	}
	return vecs, false, nil
}

// Fake is the deterministic unit-test double: each vector is a function
// of the text bytes so distinct texts get distinct directions. Err, when
// set, simulates an unavailable service.
type Fake struct {
	Dim   int
	Err   error
	Calls [][]string
}

func (f *Fake) Embed(_ context.Context, texts []string) ([][]float32, error) {
	f.Calls = append(f.Calls, append([]string(nil), texts...))
	if f.Err != nil {
		return nil, f.Err
	}
	dim := f.Dim
	if dim == 0 {
		dim = 8
	}
	out := make([][]float32, len(texts))
	for i, text := range texts {
		vec := make([]float32, dim)
		for j, b := range []byte(text) {
			vec[j%dim] += float32(b) / 255
		}
		out[i] = vec
	}
	return out, nil
}
