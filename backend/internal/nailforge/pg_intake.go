package nailforge

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/db"
)

// ---- intake attachments (forge-0008 §A) ----

const attachmentColumns = `id, draft_id, account_id, forge_id, filename, content_type,
	size_bytes, object_key, kind, extracted_text, created_at`

func scanAttachment(row rowScanner) (Attachment, error) {
	var (
		a                     Attachment
		forgeID, extractedTxt *string
	)
	err := row.Scan(&a.ID, &a.DraftID, &a.AccountID, &forgeID, &a.Filename, &a.ContentType,
		&a.SizeBytes, &a.ObjectKey, &a.Kind, &extractedTxt, &a.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Attachment{}, ErrNotFound
	}
	if err != nil {
		return Attachment{}, err
	}
	a.ForgeID = deref(forgeID)
	a.ExtractedText = deref(extractedTxt)
	return a, nil
}

func (r *PGRepository) InsertAttachment(ctx context.Context, a Attachment) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO forge_attachments (id, draft_id, account_id, forge_id, filename, content_type,
		   size_bytes, object_key, kind, extracted_text, created_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`,
		a.ID, a.DraftID, a.AccountID, nullable(a.ForgeID), a.Filename, a.ContentType,
		a.SizeBytes, a.ObjectKey, a.Kind, nullable(a.ExtractedText), a.CreatedAt)
	return err
}

func (r *PGRepository) GetAttachment(ctx context.Context, id string) (Attachment, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+attachmentColumns+` FROM forge_attachments WHERE id = $1`, id)
	return scanAttachment(row)
}

func (r *PGRepository) ListAttachmentsByDraft(ctx context.Context, accountID, draftID string) ([]Attachment, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+attachmentColumns+` FROM forge_attachments
		  WHERE account_id = $1 AND draft_id = $2 ORDER BY created_at ASC`, accountID, draftID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAttachments(rows)
}

func (r *PGRepository) ListAttachmentsByForge(ctx context.Context, forgeID string) ([]Attachment, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+attachmentColumns+` FROM forge_attachments
		  WHERE forge_id = $1 ORDER BY created_at ASC`, forgeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanAttachments(rows)
}

func scanAttachments(rows pgx.Rows) ([]Attachment, error) {
	var out []Attachment
	for rows.Next() {
		a, err := scanAttachment(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (r *PGRepository) CountAttachmentsByDraft(ctx context.Context, accountID, draftID string) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM forge_attachments WHERE account_id = $1 AND draft_id = $2`,
		accountID, draftID).Scan(&n)
	return n, err
}

func (r *PGRepository) DeleteAttachment(ctx context.Context, id, accountID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM forge_attachments WHERE id = $1 AND account_id = $2 AND forge_id IS NULL`,
		id, accountID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) BindAttachments(ctx context.Context, accountID, draftID, forgeID string) (int, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE forge_attachments SET forge_id = $3
		  WHERE account_id = $1 AND draft_id = $2 AND forge_id IS NULL`,
		accountID, draftID, forgeID)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

// ---- intake clarify turns (forge-0008 §B) ----

const clarifyColumns = `id, forge_id, turn_seq, questions, answer, status, created_at, answered_at`

func scanClarifyTurn(row rowScanner) (ClarifyTurn, error) {
	var (
		t          ClarifyTurn
		questions  []byte
		answer     *string
		answeredAt *time.Time
	)
	err := row.Scan(&t.ID, &t.ForgeID, &t.TurnSeq, &questions, &answer, &t.Status, &t.CreatedAt, &answeredAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return ClarifyTurn{}, ErrNotFound
	}
	if err != nil {
		return ClarifyTurn{}, err
	}
	if len(questions) > 0 {
		if err := json.Unmarshal(questions, &t.Questions); err != nil {
			return ClarifyTurn{}, err
		}
	}
	t.Answer = deref(answer)
	t.AnsweredAt = answeredAt
	return t, nil
}

func insertClarifyTurnTx(ctx context.Context, tx pgx.Tx, turn ClarifyTurn) error {
	questions, err := json.Marshal(turn.Questions)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO forge_clarify_turns (id, forge_id, turn_seq, questions, answer, status, created_at, answered_at)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
		turn.ID, turn.ForgeID, turn.TurnSeq, questions, nullable(turn.Answer), turn.Status,
		turn.CreatedAt, turn.AnsweredAt)
	return err
}

func updateClarifyTurnTx(ctx context.Context, tx pgx.Tx, turn ClarifyTurn) error {
	tag, err := tx.Exec(ctx,
		`UPDATE forge_clarify_turns SET answer=$2, status=$3, answered_at=$4 WHERE id=$1`,
		turn.ID, nullable(turn.Answer), turn.Status, turn.AnsweredAt)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *PGRepository) RaiseClarify(ctx context.Context, job ForgeJob, turn ClarifyTurn) error {
	return db.RunSerializable(ctx, r.pool, func(tx pgx.Tx) error {
		if err := insertClarifyTurnTx(ctx, tx, turn); err != nil {
			return err
		}
		return updateJobTx(ctx, tx, job)
	})
}

func (r *PGRepository) LatestClarifyTurn(ctx context.Context, forgeID string) (ClarifyTurn, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+clarifyColumns+` FROM forge_clarify_turns
		  WHERE forge_id = $1 ORDER BY turn_seq DESC LIMIT 1`, forgeID)
	return scanClarifyTurn(row)
}

func (r *PGRepository) ClarifyTurns(ctx context.Context, forgeID string) ([]ClarifyTurn, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+clarifyColumns+` FROM forge_clarify_turns
		  WHERE forge_id = $1 ORDER BY turn_seq ASC`, forgeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ClarifyTurn
	for rows.Next() {
		t, err := scanClarifyTurn(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func (r *PGRepository) AnswerClarify(ctx context.Context, turn ClarifyTurn, job ForgeJob) error {
	return db.RunSerializable(ctx, r.pool, func(tx pgx.Tx) error {
		if err := updateClarifyTurnTx(ctx, tx, turn); err != nil {
			return err
		}
		return updateJobTx(ctx, tx, job)
	})
}

func (r *PGRepository) ExpireClarify(ctx context.Context, turn ClarifyTurn, job ForgeJob, events []bus.OutboxRow) error {
	return db.RunSerializable(ctx, r.pool, func(tx pgx.Tx) error {
		if err := updateClarifyTurnTx(ctx, tx, turn); err != nil {
			return err
		}
		if err := updateJobTx(ctx, tx, job); err != nil {
			return err
		}
		return appendEventsTx(ctx, tx, events)
	})
}

func (r *PGRepository) PendingClarifyJobs(ctx context.Context, before time.Time, limit int) ([]ClarifyTurn, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT t.id, t.forge_id, t.turn_seq, t.questions, t.answer, t.status, t.created_at, t.answered_at
		   FROM forge_clarify_turns t
		   JOIN forge_jobs j ON j.id = t.forge_id
		  WHERE t.status = 'pending' AND j.status = 'clarifying' AND t.created_at < $1
		  ORDER BY t.created_at ASC LIMIT $2`, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ClarifyTurn
	for rows.Next() {
		t, err := scanClarifyTurn(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}
