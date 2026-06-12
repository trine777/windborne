package httpapi

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Cursor implements the O3 site-wide keyset paging token:
// base64("created_at,id"), descending (created_at, id) order.
type Cursor struct {
	CreatedAt time.Time
	ID        string
}

const (
	DefaultLimit = 20
	MaxLimit     = 100
)

func EncodeCursor(createdAt time.Time, id string) string {
	raw := createdAt.UTC().Format(time.RFC3339Nano) + "," + id
	return base64.URLEncoding.EncodeToString([]byte(raw))
}

func DecodeCursor(token string) (Cursor, error) {
	raw, err := base64.URLEncoding.DecodeString(token)
	if err != nil {
		return Cursor{}, fmt.Errorf("invalid cursor")
	}
	parts := strings.SplitN(string(raw), ",", 2)
	if len(parts) != 2 {
		return Cursor{}, fmt.Errorf("invalid cursor")
	}
	at, err := time.Parse(time.RFC3339Nano, parts[0])
	if err != nil {
		return Cursor{}, fmt.Errorf("invalid cursor")
	}
	return Cursor{CreatedAt: at, ID: parts[1]}, nil
}

// ParsePage extracts ?cursor & ?limit per O3 (default 20, max 100).
func ParsePage(r *http.Request) (cursor *Cursor, limit int, err error) {
	limit = DefaultLimit
	if raw := r.URL.Query().Get("limit"); raw != "" {
		v, convErr := strconv.Atoi(raw)
		if convErr != nil || v < 1 {
			return nil, 0, fmt.Errorf("invalid limit")
		}
		if v > MaxLimit {
			v = MaxLimit
		}
		limit = v
	}
	if token := r.URL.Query().Get("cursor"); token != "" {
		c, decErr := DecodeCursor(token)
		if decErr != nil {
			return nil, 0, decErr
		}
		cursor = &c
	}
	return cursor, limit, nil
}

// Page is the O3 response envelope {items, cursor?}.
type Page[T any] struct {
	Items  []T     `json:"items"`
	Cursor *string `json:"cursor,omitempty"`
}

// NewPage builds the response envelope: when len(items) == limit+1 the
// extra row is dropped and a next-cursor is derived from the last kept
// item via keyFn.
func NewPage[T any](items []T, limit int, keyFn func(T) (time.Time, string)) Page[T] {
	if len(items) <= limit {
		if items == nil {
			items = []T{}
		}
		return Page[T]{Items: items}
	}
	kept := items[:limit]
	at, id := keyFn(kept[len(kept)-1])
	token := EncodeCursor(at, id)
	return Page[T]{Items: kept, Cursor: &token}
}
