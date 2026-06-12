package embedclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func newServer(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	return srv
}

func TestEmbedHappyPath(t *testing.T) {
	var gotBody struct {
		Inputs []string `json:"inputs"`
	}
	srv := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/embed" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if err := json.NewDecoder(r.Body).Decode(&gotBody); err != nil {
			t.Fatalf("decode: %v", err)
		}
		_ = json.NewEncoder(w).Encode([][]float32{{1, 2, 3, 4}, {5, 6, 7, 8}})
	})
	c := NewHTTP(srv.URL, "BAAI/bge-m3", 4)
	vecs, err := c.Embed(context.Background(), []string{"a", "b"})
	if err != nil {
		t.Fatalf("embed: %v", err)
	}
	if len(vecs) != 2 || vecs[1][0] != 5 {
		t.Fatalf("vecs = %v", vecs)
	}
	if len(gotBody.Inputs) != 2 || gotBody.Inputs[0] != "a" {
		t.Fatalf("request inputs = %v", gotBody.Inputs)
	}
}

func TestEmbedRetriesOn5xxThenSucceeds(t *testing.T) {
	var calls atomic.Int32
	srv := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) < 3 {
			http.Error(w, "overloaded", http.StatusServiceUnavailable)
			return
		}
		_ = json.NewEncoder(w).Encode([][]float32{{1, 1}})
	})
	c := NewHTTP(srv.URL, "m", 2)
	if _, err := c.Embed(context.Background(), []string{"x"}); err != nil {
		t.Fatalf("embed after retries: %v", err)
	}
	if calls.Load() != 3 {
		t.Fatalf("calls = %d, want 3", calls.Load())
	}
}

func TestEmbedExhaustsRetries(t *testing.T) {
	var calls atomic.Int32
	srv := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		http.Error(w, "down", http.StatusInternalServerError)
	})
	c := NewHTTP(srv.URL, "m", 2)
	if _, err := c.Embed(context.Background(), []string{"x"}); err == nil {
		t.Fatal("want error after exhausting retries")
	}
	if calls.Load() != int32(maxAttempts) {
		t.Fatalf("calls = %d, want %d", calls.Load(), maxAttempts)
	}
}

func TestEmbed4xxNotRetried(t *testing.T) {
	var calls atomic.Int32
	srv := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		http.Error(w, "bad input", http.StatusUnprocessableEntity)
	})
	c := NewHTTP(srv.URL, "m", 2)
	if _, err := c.Embed(context.Background(), []string{"x"}); err == nil {
		t.Fatal("want error")
	}
	if calls.Load() != 1 {
		t.Fatalf("calls = %d, want 1 (no retry on 4xx)", calls.Load())
	}
}

func TestEmbedDimensionMismatch(t *testing.T) {
	srv := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode([][]float32{{1, 2, 3}})
	})
	c := NewHTTP(srv.URL, "m", 4)
	_, err := c.Embed(context.Background(), []string{"x"})
	if !errors.Is(err, ErrDimensionMismatch) {
		t.Fatalf("err = %v, want ErrDimensionMismatch", err)
	}
}

func TestEmbedContextCancelStopsRetry(t *testing.T) {
	srv := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "down", http.StatusBadGateway)
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	c := NewHTTP(srv.URL, "m", 2)
	if _, err := c.Embed(ctx, []string{"x"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

func TestEmbedEmptyInput(t *testing.T) {
	c := NewHTTP("http://unused", "m", 2)
	vecs, err := c.Embed(context.Background(), nil)
	if err != nil || vecs != nil {
		t.Fatalf("empty input: vecs=%v err=%v", vecs, err)
	}
}

func TestFakeDeterministicAndDistinct(t *testing.T) {
	f := &Fake{Dim: 4}
	a, err := f.Embed(context.Background(), []string{"alpha", "beta"})
	if err != nil {
		t.Fatalf("fake: %v", err)
	}
	b, _ := f.Embed(context.Background(), []string{"alpha", "beta"})
	for i := range a {
		for j := range a[i] {
			if a[i][j] != b[i][j] {
				t.Fatal("fake not deterministic")
			}
		}
	}
	same := true
	for j := range a[0] {
		if a[0][j] != a[1][j] {
			same = false
		}
	}
	if same {
		t.Fatal("fake vectors for distinct texts must differ")
	}
	if len(f.Calls) != 2 {
		t.Fatalf("calls recorded = %d", len(f.Calls))
	}
}
