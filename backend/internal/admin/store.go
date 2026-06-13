// Package admin implements the admin console service
// (admin_console_spec): user feedback intake + operator surfaces for
// LLM key-pool visibility and metrics overview.
package admin

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/shared/httpapi"
)

var (
	ErrNotFound          = errors.New("feedback not found")
	ErrInvalidTransition = errors.New("invalid status transition")
)

type Feedback struct {
	ID        string    `json:"id"`
	AccountID string    `json:"account_id"`
	Category  string    `json:"category"`
	Content   string    `json:"content"`
	Contact   string    `json:"contact,omitempty"`
	Status    string    `json:"status"`
	AdminNote string    `json:"admin_note,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// allowedTransitions is the admin_console_spec §3 feedback state machine:
// forward triage flow plus a resolved->triaged reopen.
var allowedTransitions = map[string]map[string]bool{
	"new":      {"triaged": true, "resolved": true},
	"triaged":  {"resolved": true},
	"resolved": {"triaged": true},
}

type FeedbackStore interface {
	Insert(ctx context.Context, fb Feedback) error
	Get(ctx context.Context, id string) (Feedback, error)
	// GetForAccount returns the row only when it belongs to accountID;
	// foreign rows surface as ErrNotFound (no existence leak).
	GetForAccount(ctx context.Context, id, accountID string) (Feedback, error)
	List(ctx context.Context, status string, cursor *httpapi.Cursor, limit int) ([]Feedback, error)
	// ListByAccount is the user-side read: rows owned by accountID only.
	ListByAccount(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]Feedback, error)
	// UpdateStatus applies a validated transition and returns the row.
	UpdateStatus(ctx context.Context, id, status, note string) (Feedback, error)
}

type PGStore struct {
	pool *pgxpool.Pool
}

func NewPGStore(pool *pgxpool.Pool) *PGStore {
	return &PGStore{pool: pool}
}

const feedbackCols = "id, account_id, category, content, COALESCE(contact,''), status, COALESCE(admin_note,''), created_at, updated_at"

func scanFeedback(row pgx.Row) (Feedback, error) {
	var fb Feedback
	err := row.Scan(&fb.ID, &fb.AccountID, &fb.Category, &fb.Content,
		&fb.Contact, &fb.Status, &fb.AdminNote, &fb.CreatedAt, &fb.UpdatedAt)
	return fb, err
}

func (s *PGStore) Insert(ctx context.Context, fb Feedback) error {
	_, err := s.pool.Exec(ctx,
		`INSERT INTO feedback (id, account_id, category, content, contact, status, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, NULLIF($5,''), $6, $7, $7)`,
		fb.ID, fb.AccountID, fb.Category, fb.Content, fb.Contact, fb.Status, fb.CreatedAt)
	return err
}

func (s *PGStore) Get(ctx context.Context, id string) (Feedback, error) {
	fb, err := scanFeedback(s.pool.QueryRow(ctx,
		`SELECT `+feedbackCols+` FROM feedback WHERE id = $1`, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return Feedback{}, ErrNotFound
	}
	return fb, err
}

func (s *PGStore) GetForAccount(ctx context.Context, id, accountID string) (Feedback, error) {
	fb, err := scanFeedback(s.pool.QueryRow(ctx,
		`SELECT `+feedbackCols+` FROM feedback WHERE id = $1 AND account_id = $2`, id, accountID))
	if errors.Is(err, pgx.ErrNoRows) {
		return Feedback{}, ErrNotFound
	}
	return fb, err
}

func (s *PGStore) ListByAccount(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]Feedback, error) {
	args := []any{accountID}
	query := `SELECT ` + feedbackCols + ` FROM feedback WHERE account_id = $1`
	if cursor != nil {
		args = append(args, cursor.CreatedAt, cursor.ID)
		query += " AND (created_at, id) < ($2, $3)"
	}
	args = append(args, limit+1)
	query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d", len(args))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Feedback
	for rows.Next() {
		fb, err := scanFeedback(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, fb)
	}
	return out, rows.Err()
}

func (s *PGStore) List(ctx context.Context, status string, cursor *httpapi.Cursor, limit int) ([]Feedback, error) {
	var (
		where []string
		args  []any
	)
	arg := func(v any) string {
		args = append(args, v)
		return fmt.Sprintf("$%d", len(args))
	}
	if status != "" {
		where = append(where, "status = "+arg(status))
	}
	if cursor != nil {
		where = append(where, fmt.Sprintf("(created_at, id) < (%s, %s)",
			arg(cursor.CreatedAt), arg(cursor.ID)))
	}
	query := `SELECT ` + feedbackCols + ` FROM feedback`
	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}
	query += " ORDER BY created_at DESC, id DESC LIMIT " + arg(limit+1)

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Feedback
	for rows.Next() {
		fb, err := scanFeedback(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, fb)
	}
	return out, rows.Err()
}

func (s *PGStore) UpdateStatus(ctx context.Context, id, status, note string) (Feedback, error) {
	current, err := s.Get(ctx, id)
	if err != nil {
		return Feedback{}, err
	}
	if !allowedTransitions[current.Status][status] {
		return Feedback{}, fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, current.Status, status)
	}
	// Optimistic guard on the previous status: a concurrent transition
	// loses and reports conflict instead of silently double-applying.
	fb, err := scanFeedback(s.pool.QueryRow(ctx,
		`UPDATE feedback
		    SET status = $2, admin_note = COALESCE(NULLIF($3,''), admin_note), updated_at = now()
		  WHERE id = $1 AND status = $4
		  RETURNING `+feedbackCols, id, status, note, current.Status))
	if errors.Is(err, pgx.ErrNoRows) {
		return Feedback{}, fmt.Errorf("%w: concurrent update", ErrInvalidTransition)
	}
	return fb, err
}
