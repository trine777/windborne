package nailforge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/db"
	"github.com/windborne/backend/internal/shared/httpapi"
)

// PGRepository is the production forge_db adapter (migrations/forge).
type PGRepository struct {
	pool *pgxpool.Pool
}

func NewPGRepository(pool *pgxpool.Pool) *PGRepository { return &PGRepository{pool: pool} }

type jobSpec struct {
	IntentBrief  string `json:"intent_brief"`
	MaterialsRef string `json:"materials_ref,omitempty"`
	BriefHash    string `json:"brief_hash"`
}

type stepDetail struct {
	Phase        string         `json:"phase"`
	PhaseSeq     int            `json:"phase_seq"`
	Terminal     bool           `json:"terminal,omitempty"`
	Flag         string         `json:"flag,omitempty"`
	Tokens       *TokenUsage    `json:"tokens,omitempty"`
	Summary      map[string]any `json:"summary,omitempty"`
	SkillPayload *SkillPayload  `json:"skill_payload,omitempty"`
	FailReason   string         `json:"fail_reason,omitempty"`
}

const jobColumns = `id, account_id, spec, status, reservation_id, skill_id, fail_reason,
	queued_at, created_at, updated_at, billing_state, reservation_kind, flags, acceptance_state,
	decomposition, extra_reservations`

type rowScanner interface{ Scan(dest ...any) error }

func scanJob(row rowScanner) (ForgeJob, error) {
	var (
		job                                ForgeJob
		spec, flags                        []byte
		decomposition, extraReservations   []byte
		reservationID, skillID, failReason *string
		reservationKind                    *string
		queuedAt                           *time.Time
	)
	err := row.Scan(&job.ID, &job.AccountID, &spec, &job.Status, &reservationID, &skillID,
		&failReason, &queuedAt, &job.CreatedAt, &job.UpdatedAt, &job.BillingState, &reservationKind,
		&flags, &job.AcceptanceState, &decomposition, &extraReservations)
	if errors.Is(err, pgx.ErrNoRows) {
		return ForgeJob{}, ErrNotFound
	}
	if err != nil {
		return ForgeJob{}, err
	}
	var s jobSpec
	if err := json.Unmarshal(spec, &s); err != nil {
		return ForgeJob{}, fmt.Errorf("decode forge_jobs.spec: %w", err)
	}
	if len(flags) > 0 {
		if err := json.Unmarshal(flags, &job.Flags); err != nil {
			return ForgeJob{}, fmt.Errorf("decode forge_jobs.flags: %w", err)
		}
	}
	if len(decomposition) > 0 {
		if err := json.Unmarshal(decomposition, &job.Decomposition); err != nil {
			return ForgeJob{}, fmt.Errorf("decode forge_jobs.decomposition: %w", err)
		}
	}
	if len(extraReservations) > 0 {
		if err := json.Unmarshal(extraReservations, &job.ExtraReservations); err != nil {
			return ForgeJob{}, fmt.Errorf("decode forge_jobs.extra_reservations: %w", err)
		}
	}
	job.IntentBrief, job.MaterialsRef, job.BriefHash = s.IntentBrief, s.MaterialsRef, s.BriefHash
	job.ReservationID = deref(reservationID)
	job.SkillID = deref(skillID)
	job.FailReason = deref(failReason)
	job.ReservationKind = deref(reservationKind)
	job.QueuedAt = queuedAt
	return job, nil
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func nullable(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

func (r *PGRepository) GetJob(ctx context.Context, id string) (ForgeJob, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+jobColumns+` FROM forge_jobs WHERE id = $1`, id)
	return scanJob(row)
}

func (r *PGRepository) GetJobByReservation(ctx context.Context, reservationID string) (ForgeJob, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT `+jobColumns+` FROM forge_jobs WHERE reservation_id = $1
		 ORDER BY created_at DESC LIMIT 1`, reservationID)
	return scanJob(row)
}

func (r *PGRepository) JobSteps(ctx context.Context, jobID string) ([]ForgeStep, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, job_id, step, state, detail, at FROM forge_steps
		  WHERE job_id = $1 ORDER BY (detail->>'phase_seq')::int ASC, at ASC`, jobID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ForgeStep
	for rows.Next() {
		var step ForgeStep
		var detail []byte
		if err := rows.Scan(&step.ID, &step.JobID, &step.Node, &step.State, &detail, &step.At); err != nil {
			return nil, err
		}
		var d stepDetail
		if len(detail) > 0 {
			if err := json.Unmarshal(detail, &d); err != nil {
				return nil, fmt.Errorf("decode forge_steps.detail: %w", err)
			}
		}
		step.Phase, step.PhaseSeq, step.Terminal, step.Flag = d.Phase, d.PhaseSeq, d.Terminal, d.Flag
		step.Tokens, step.Summary, step.SkillPayload, step.FailReason = d.Tokens, d.Summary, d.SkillPayload, d.FailReason
		out = append(out, step)
	}
	return out, rows.Err()
}

func (r *PGRepository) CountActiveJobs(ctx context.Context, accountID string) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM forge_jobs
		  WHERE account_id = $1 AND status IN ('pending','queued','clarifying','forging')`, accountID).Scan(&n)
	return n, err
}

func (r *PGRepository) ListJobs(ctx context.Context, accountID, status string, cursor *httpapi.Cursor, limit int) ([]ForgeJob, error) {
	query := `SELECT ` + jobColumns + ` FROM forge_jobs WHERE 1=1`
	args := []any{}
	if accountID != "" {
		args = append(args, accountID)
		query += fmt.Sprintf(" AND account_id = $%d", len(args))
	}
	if status != "" {
		args = append(args, status)
		query += fmt.Sprintf(" AND status = $%d", len(args))
	}
	if cursor != nil {
		args = append(args, cursor.CreatedAt, cursor.ID)
		query += fmt.Sprintf(" AND (created_at, id) < ($%d, $%d::uuid)", len(args)-1, len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d", len(args))
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ForgeJob
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, job)
	}
	return out, rows.Err()
}

func (r *PGRepository) StaleJobs(ctx context.Context, status string, before time.Time, limit int) ([]ForgeJob, error) {
	anchor := "created_at"
	if status == StatusQueued {
		anchor = "COALESCE(queued_at, created_at)"
	}
	rows, err := r.pool.Query(ctx,
		`SELECT `+jobColumns+` FROM forge_jobs WHERE status = $1 AND `+anchor+` < $2
		 ORDER BY created_at ASC LIMIT $3`, status, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ForgeJob
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, job)
	}
	return out, rows.Err()
}

// PendingDecompositionJobs returns clarifying jobs whose decomposition gate
// is still pending (forge_order_loop_spec §13.4 decompose-timeout sweeper).
// The gate carries no clarify turn, so it scans forge_jobs directly on the
// decomposition jsonb status.
func (r *PGRepository) PendingDecompositionJobs(ctx context.Context, before time.Time, limit int) ([]ForgeJob, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+jobColumns+` FROM forge_jobs
		  WHERE status = 'clarifying' AND decomposition IS NOT NULL
		    AND decomposition->>'status' = 'pending' AND updated_at < $1
		  ORDER BY updated_at ASC LIMIT $2`, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []ForgeJob
	for rows.Next() {
		job, err := scanJob(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, job)
	}
	return out, rows.Err()
}

const skillColumns = `id, account_id, forge_job_id, name, version, manifest, artifact_ref,
	doc_status, bundle_state, publish_state, list_price::text, list_currency, created_at, updated_at, deleted_at`

func scanSkill(row rowScanner) (Skill, error) {
	var (
		skill                   Skill
		manifest                []byte
		listPrice, listCurrency *string
	)
	err := row.Scan(&skill.ID, &skill.AccountID, &skill.ForgeJobID, &skill.Name, &skill.Version,
		&manifest, &skill.ArtifactRef, &skill.DocStatus, &skill.BundleState, &skill.PublishState,
		&listPrice, &listCurrency, &skill.CreatedAt, &skill.UpdatedAt, &skill.DeletedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return Skill{}, ErrNotFound
	}
	if err != nil {
		return Skill{}, err
	}
	if err := json.Unmarshal(manifest, &skill.Manifest); err != nil {
		return Skill{}, fmt.Errorf("decode skills.manifest: %w", err)
	}
	skill.ListPrice = deref(listPrice)
	skill.ListCurrency = deref(listCurrency)
	return skill, nil
}

func (r *PGRepository) GetSkill(ctx context.Context, id string) (Skill, error) {
	// Soft-deleted skills read as not-found (forge-0010 §决策1): the detail
	// read, owner download, and owner check (rename/publish) 404 alike.
	row := r.pool.QueryRow(ctx,
		`SELECT `+skillColumns+` FROM skills WHERE id = $1 AND deleted_at IS NULL`, id)
	return scanSkill(row)
}

func (r *PGRepository) ListSkills(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]Skill, error) {
	// deleted_at IS NULL hides soft-deleted skills from /me/skills (forge-0010).
	query := `SELECT ` + skillColumns + ` FROM skills WHERE deleted_at IS NULL`
	args := []any{}
	if accountID != "" {
		args = append(args, accountID)
		query += fmt.Sprintf(" AND account_id = $%d", len(args))
	}
	if cursor != nil {
		args = append(args, cursor.CreatedAt, cursor.ID)
		query += fmt.Sprintf(" AND (created_at, id) < ($%d, $%d::uuid)", len(args)-1, len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d", len(args))
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Skill
	for rows.Next() {
		skill, err := scanSkill(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, skill)
	}
	return out, rows.Err()
}

func scanIntent(row rowScanner) (CommitIntent, error) {
	var intent CommitIntent
	var payload []byte
	err := row.Scan(&intent.ForgeID, &intent.ReservationID, &intent.Action, &payload,
		&intent.SkillsLanded, &intent.CommittedAt, &intent.LandedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return CommitIntent{}, ErrNotFound
	}
	if err != nil {
		return CommitIntent{}, err
	}
	if err := json.Unmarshal(payload, &intent.SkillPayload); err != nil {
		return CommitIntent{}, fmt.Errorf("decode forge_commit_intents.skill_payload: %w", err)
	}
	return intent, nil
}

const intentColumns = `forge_id, reservation_id, action, skill_payload, skills_landed, committed_at, landed_at`

func (r *PGRepository) GetCommitIntent(ctx context.Context, forgeID string) (CommitIntent, error) {
	row := r.pool.QueryRow(ctx, `SELECT `+intentColumns+` FROM forge_commit_intents WHERE forge_id = $1`, forgeID)
	return scanIntent(row)
}

func (r *PGRepository) UnlandedIntents(ctx context.Context, before time.Time, limit int) ([]CommitIntent, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT `+intentColumns+` FROM forge_commit_intents
		  WHERE skills_landed = false AND committed_at < $1
		  ORDER BY committed_at ASC LIMIT $2 FOR UPDATE SKIP LOCKED`, before, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []CommitIntent
	for rows.Next() {
		intent, err := scanIntent(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, intent)
	}
	return out, rows.Err()
}

func (r *PGRepository) CountUnlanded(ctx context.Context, before time.Time) (int, error) {
	var n int
	err := r.pool.QueryRow(ctx,
		`SELECT count(*) FROM forge_commit_intents WHERE skills_landed = false AND committed_at < $1`,
		before).Scan(&n)
	return n, err
}

func marshalFlags(flags map[string]bool) ([]byte, error) {
	if flags == nil {
		flags = map[string]bool{}
	}
	return json.Marshal(flags)
}

// marshalJobJSON marshals the optional decomposition/extra-reservation
// jsonb columns; a nil/empty value persists SQL NULL (legacy rows + forges
// that never reached the decompose node).
func marshalDecomposition(d *Decomposition) ([]byte, error) {
	if d == nil {
		return nil, nil
	}
	return json.Marshal(d)
}

func marshalExtraReservations(extras []ExtraReservation) ([]byte, error) {
	if len(extras) == 0 {
		return nil, nil
	}
	return json.Marshal(extras)
}

func (r *PGRepository) InsertJob(ctx context.Context, job ForgeJob) error {
	spec, err := json.Marshal(jobSpec{IntentBrief: job.IntentBrief, MaterialsRef: job.MaterialsRef, BriefHash: job.BriefHash})
	if err != nil {
		return err
	}
	flags, err := marshalFlags(job.Flags)
	if err != nil {
		return err
	}
	decomposition, err := marshalDecomposition(job.Decomposition)
	if err != nil {
		return err
	}
	extras, err := marshalExtraReservations(job.ExtraReservations)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx,
		`INSERT INTO forge_jobs (id, account_id, spec, status, reservation_id, skill_id, fail_reason,
		   queued_at, created_at, updated_at, billing_state, reservation_kind, flags, acceptance_state,
		   decomposition, extra_reservations)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16)`,
		job.ID, job.AccountID, spec, job.Status, nullable(job.ReservationID), nullable(job.SkillID),
		nullable(job.FailReason), job.QueuedAt, job.CreatedAt, job.UpdatedAt,
		job.BillingState, nullable(job.ReservationKind), flags,
		defaultString(job.AcceptanceState, AcceptancePending), decomposition, extras)
	return err
}

func updateJobTx(ctx context.Context, tx pgx.Tx, job ForgeJob) error {
	flags, err := marshalFlags(job.Flags)
	if err != nil {
		return err
	}
	decomposition, err := marshalDecomposition(job.Decomposition)
	if err != nil {
		return err
	}
	extras, err := marshalExtraReservations(job.ExtraReservations)
	if err != nil {
		return err
	}
	tag, err := tx.Exec(ctx,
		`UPDATE forge_jobs SET status=$2, reservation_id=$3, skill_id=$4, fail_reason=$5,
		   queued_at=$6, updated_at=$7, billing_state=$8, reservation_kind=$9,
		   flags=$10, acceptance_state=$11, decomposition=$12, extra_reservations=$13
		 WHERE id=$1`,
		job.ID, job.Status, nullable(job.ReservationID), nullable(job.SkillID), nullable(job.FailReason),
		job.QueuedAt, job.UpdatedAt, job.BillingState, nullable(job.ReservationKind),
		flags, defaultString(job.AcceptanceState, AcceptancePending), decomposition, extras)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

func appendEventsTx(ctx context.Context, tx pgx.Tx, events []bus.OutboxRow) error {
	for _, row := range events {
		if err := bus.InsertOutboxTx(ctx, tx, row); err != nil {
			return err
		}
	}
	return nil
}

func (r *PGRepository) UpdateJob(ctx context.Context, job ForgeJob, events []bus.OutboxRow) error {
	return db.RunSerializable(ctx, r.pool, func(tx pgx.Tx) error {
		if err := updateJobTx(ctx, tx, job); err != nil {
			return err
		}
		return appendEventsTx(ctx, tx, events)
	})
}

func (r *PGRepository) RecordStep(ctx context.Context, step ForgeStep, job *ForgeJob, events []bus.OutboxRow) (bool, error) {
	detail, err := json.Marshal(stepDetail{
		Phase: step.Phase, PhaseSeq: step.PhaseSeq, Terminal: step.Terminal,
		Flag: step.Flag, Tokens: step.Tokens, Summary: step.Summary,
		SkillPayload: step.SkillPayload, FailReason: step.FailReason,
	})
	if err != nil {
		return false, err
	}
	inserted := false
	err = db.RunSerializable(ctx, r.pool, func(tx pgx.Tx) error {
		inserted = false
		tag, err := tx.Exec(ctx,
			`INSERT INTO forge_steps (id, job_id, step, state, detail, at)
			 VALUES ($1,$2,$3,$4,$5,$6)
			 ON CONFLICT (job_id, step, ((detail->>'phase_seq')::int)) DO NOTHING`,
			step.ID, step.JobID, step.Node, step.State, detail, step.At)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return nil
		}
		inserted = true
		if job != nil {
			if err := updateJobTx(ctx, tx, *job); err != nil {
				return err
			}
		}
		return appendEventsTx(ctx, tx, events)
	})
	return inserted, err
}

func (r *PGRepository) InsertCommitIntent(ctx context.Context, intent CommitIntent) error {
	payload, err := json.Marshal(intent.SkillPayload)
	if err != nil {
		return err
	}
	_, err = r.pool.Exec(ctx,
		`INSERT INTO forge_commit_intents (forge_id, reservation_id, action, skill_payload, skills_landed, committed_at)
		 VALUES ($1,$2,$3,$4,false,$5)
		 ON CONFLICT (forge_id) DO NOTHING`,
		intent.ForgeID, intent.ReservationID, intent.Action, payload, intent.CommittedAt)
	return err
}

func (r *PGRepository) LandIntent(ctx context.Context, job ForgeJob, skill Skill, events []bus.OutboxRow) error {
	manifest, err := json.Marshal(skill.Manifest)
	if err != nil {
		return err
	}
	return db.RunSerializable(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx,
			`INSERT INTO skills (id, account_id, forge_job_id, name, version, manifest, artifact_ref,
			   doc_status, bundle_state, publish_state, created_at, updated_at)
			 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`,
			skill.ID, skill.AccountID, skill.ForgeJobID, skill.Name, skill.Version, manifest,
			skill.ArtifactRef, skill.DocStatus, skill.BundleState, skill.PublishState,
			skill.CreatedAt, skill.UpdatedAt); err != nil {
			return err
		}
		if err := updateJobTx(ctx, tx, job); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx,
			`UPDATE forge_commit_intents SET skills_landed = true, landed_at = $2 WHERE forge_id = $1`,
			job.ID, skill.CreatedAt); err != nil {
			return err
		}
		return appendEventsTx(ctx, tx, events)
	})
}

func (r *PGRepository) MarkIntentLanded(ctx context.Context, forgeID string, at time.Time) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE forge_commit_intents SET skills_landed = true, landed_at = $2
		  WHERE forge_id = $1 AND skills_landed = false`, forgeID, at)
	return err
}

// ---- materials yard (forge_order_loop_spec §5) ----

// materialHitColumns is the shared select list for retrieval hits: the
// capped full content rides along because the transformer distils nails
// from it (forge_order_loop_spec §8.4); the forge retrieval surface only
// ever returns commercial-grade ore.
const materialHitColumns = `id, source, title, category,
       left(coalesce(nullif(description,''), content), 280) AS excerpt,
       left(content, 6000) AS content`

// categoryFilter renders the optional category pre-filter (closed set is
// validated at the service layer) with the next positional placeholder.
func categoryFilter(category string, args *[]any) string {
	if category == "" {
		return ""
	}
	*args = append(*args, category)
	return fmt.Sprintf(" AND category = $%d", len(*args))
}

// SearchMaterialsFTS is the keyword channel (forge_order_loop_spec §9.4):
// full-text match (simple config, weighted title/description/content),
// widened to OR-token recall when the AND websearch yields nothing (long
// natural-language intents rarely AND-match), finally ILIKE substring
// matching (short CJK queries lack word segmentation). Parent rows only;
// chunk rows belong to the vector channel.
func (r *PGRepository) SearchMaterialsFTS(ctx context.Context, query, category string, limit int) ([]MaterialHit, error) {
	ftsStage := func(q string) ([]MaterialHit, error) {
		args := []any{q}
		filter := categoryFilter(category, &args)
		args = append(args, limit)
		rows, err := r.pool.Query(ctx,
			`SELECT `+materialHitColumns+`,
			        ts_rank(tsv, websearch_to_tsquery('simple', $1)) AS score
			   FROM materials
			  WHERE ip_grade = 'commercial' AND review_status = 'approved' AND parent_id IS NULL
			    AND tsv @@ websearch_to_tsquery('simple', $1)`+filter+
				fmt.Sprintf(` ORDER BY score DESC, created_at DESC LIMIT $%d`, len(args)), args...)
		if err != nil {
			return nil, err
		}
		return scanMaterialHits(rows)
	}
	hits, err := ftsStage(query)
	if err != nil || len(hits) > 0 {
		return hits, err
	}
	if orQuery := orTokenQuery(query); orQuery != "" {
		if hits, err = ftsStage(orQuery); err != nil || len(hits) > 0 {
			return hits, err
		}
	}
	args := []any{query}
	filter := categoryFilter(category, &args)
	args = append(args, limit)
	rows, err := r.pool.Query(ctx,
		`SELECT `+materialHitColumns+`,
		        0.0 AS score
		   FROM materials
		  WHERE ip_grade = 'commercial' AND review_status = 'approved' AND parent_id IS NULL
		    AND (title ILIKE '%'||$1||'%' OR description ILIKE '%'||$1||'%' OR content ILIKE '%'||$1||'%')`+filter+
			fmt.Sprintf(` ORDER BY created_at DESC LIMIT $%d`, len(args)), args...)
	if err != nil {
		return nil, err
	}
	return scanMaterialHits(rows)
}

// SearchMaterialsVector is the semantic channel (forge_order_loop_spec
// §9.4): HNSW cosine nearest-neighbour over parent AND chunk rows; chunk
// hits fold back to their parent keeping the best distance. The inner
// query keeps the bare `ORDER BY embedding <=> $1 LIMIT n` shape so the
// HNSW index drives the scan; ip_grade/category filters apply inside it
// (chunk rows copy both from their parent).
func (r *PGRepository) SearchMaterialsVector(ctx context.Context, embedding []float32, category string, limit int) ([]MaterialHit, error) {
	args := []any{vectorLiteral(embedding)}
	filter := categoryFilter(category, &args)
	// Oversample the index scan: chunks of one parent may occupy several
	// of the nearest slots.
	args = append(args, limit*4)
	innerLimit := len(args)
	args = append(args, limit)
	rows, err := r.pool.Query(ctx, fmt.Sprintf(
		`WITH nn AS (
		   SELECT COALESCE(parent_id, id) AS pid, (embedding <=> $1::vector) AS dist
		     FROM materials
		    WHERE embedding IS NOT NULL AND ip_grade = 'commercial' AND review_status = 'approved'%s
		    ORDER BY embedding <=> $1::vector
		    LIMIT $%d
		 )
		 SELECT p.id, p.source, p.title, p.category,
		        left(coalesce(nullif(p.description,''), p.content), 280) AS excerpt,
		        left(p.content, 6000) AS content,
		        1 - min(nn.dist) AS score
		   FROM nn JOIN materials p ON p.id = nn.pid
		  GROUP BY p.id, p.source, p.title, p.category, p.description, p.content
		  ORDER BY score DESC
		  LIMIT $%d`, filter, innerLimit, len(args)), args...)
	if err != nil {
		return nil, err
	}
	return scanMaterialHits(rows)
}

// vectorLiteral renders a pgvector input literal ("[0.1,0.2,...]"),
// avoiding a dedicated driver codec dependency.
func vectorLiteral(v []float32) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, f := range v {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(float64(f), 'f', -1, 32))
	}
	b.WriteByte(']')
	return b.String()
}

// orTokenQuery rewrites a natural-language query into websearch OR syntax
// (recall stage): alphanumeric tokens of length >= 3, capped at 12.
func orTokenQuery(query string) string {
	fields := strings.FieldsFunc(query, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	tokens := make([]string, 0, 12)
	for _, f := range fields {
		if len([]rune(f)) < 3 {
			continue
		}
		tokens = append(tokens, f)
		if len(tokens) == 12 {
			break
		}
	}
	if len(tokens) < 2 {
		return "" // single token adds nothing over the AND stage
	}
	return strings.Join(tokens, " OR ")
}

func scanMaterialHits(rows pgx.Rows) ([]MaterialHit, error) {
	defer rows.Close()
	var out []MaterialHit
	for rows.Next() {
		var hit MaterialHit
		if err := rows.Scan(&hit.ID, &hit.Source, &hit.Title, &hit.Category, &hit.Excerpt, &hit.Content, &hit.Score); err != nil {
			return nil, err
		}
		out = append(out, hit)
	}
	return out, rows.Err()
}

// UpsertMaterial dedups on (source, external_id). A nil embedding keeps
// any previously stored vector (the §9.5 unchanged-hash path and the
// embedding-service-down degraded path both pass nil).
func (r *PGRepository) UpsertMaterial(ctx context.Context, m Material, embedding []float32) (Material, error) {
	var vec *string
	if embedding != nil {
		s := vectorLiteral(embedding)
		vec = &s
	}
	var distilledFrom any
	if len(m.DistilledFrom) > 0 {
		distilledFrom = m.DistilledFrom
	}
	row := r.pool.QueryRow(ctx,
		`INSERT INTO materials (id, source, external_id, title, description, content, tags, category, ip_grade,
		                        fetched_at, created_at, embedding, embedding_model, content_hash,
		                        review_status, origin, distilled_from, origin_request_id)
		 VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12::vector,$13,$14,$15,$16,$17,$18)
		 ON CONFLICT (source, external_id) DO UPDATE SET
		   title=EXCLUDED.title, description=EXCLUDED.description,
		   content=EXCLUDED.content, tags=EXCLUDED.tags,
		   category=EXCLUDED.category, ip_grade=EXCLUDED.ip_grade,
		   fetched_at=EXCLUDED.fetched_at,
		   embedding=COALESCE(EXCLUDED.embedding, materials.embedding),
		   embedding_model=CASE WHEN EXCLUDED.embedding IS NULL THEN materials.embedding_model
		                        ELSE EXCLUDED.embedding_model END,
		   content_hash=EXCLUDED.content_hash,
		   review_status=EXCLUDED.review_status, origin=EXCLUDED.origin,
		   distilled_from=EXCLUDED.distilled_from, origin_request_id=EXCLUDED.origin_request_id
		 RETURNING id, created_at`,
		m.ID, m.Source, m.ExternalID, m.Title, m.Description, m.Content, m.Tags, m.Category, m.IPGrade,
		m.FetchedAt, m.CreatedAt, vec, m.EmbeddingModel, m.ContentHash,
		defaultString(m.ReviewStatus, ReviewApproved), defaultString(m.Origin, OriginHuman),
		distilledFrom, nullable(m.OriginRequestID))
	if err := row.Scan(&m.ID, &m.CreatedAt); err != nil {
		return Material{}, err
	}
	return m, nil
}

func (r *PGRepository) MaterialMeta(ctx context.Context, source, externalID string) (string, string, error) {
	var id, hash string
	err := r.pool.QueryRow(ctx,
		`SELECT id, content_hash FROM materials WHERE source = $1 AND external_id = $2`,
		source, externalID).Scan(&id, &hash)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", "", ErrNotFound
	}
	if err != nil {
		return "", "", err
	}
	return id, hash, nil
}

// ReplaceMaterialChunks rewrites the chunk rows of one parent ore in a
// single tx (forge_order_loop_spec §9.2: chunk = extra materials row with
// parent_id/chunk_idx; external_id gets a "#<idx>" suffix to keep the
// UNIQUE constraint; category/ip_grade copied from the parent).
func (r *PGRepository) ReplaceMaterialChunks(ctx context.Context, parent Material, chunks []MaterialChunk) error {
	return db.RunSerializable(ctx, r.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM materials WHERE parent_id = $1`, parent.ID); err != nil {
			return err
		}
		for _, chunk := range chunks {
			var vec *string
			if chunk.Embedding != nil {
				s := vectorLiteral(chunk.Embedding)
				vec = &s
			}
			if _, err := tx.Exec(ctx,
				`INSERT INTO materials (id, source, external_id, title, description, content, tags,
				                        category, ip_grade, created_at, parent_id, chunk_idx,
				                        embedding, embedding_model, content_hash,
				                        review_status, origin)
				 VALUES ($1,$2,$3,$4,'',$5,'{}',$6,$7,$8,$9,$10,$11::vector,$12,'',$13,$14)`,
				NewUUID(), parent.Source, fmt.Sprintf("%s#%d", parent.ExternalID, chunk.Idx),
				fmt.Sprintf("%s (part %d)", parent.Title, chunk.Idx+1), chunk.Content,
				parent.Category, parent.IPGrade, parent.CreatedAt, parent.ID, chunk.Idx,
				vec, parent.EmbeddingModel,
				defaultString(parent.ReviewStatus, ReviewApproved),
				defaultString(parent.Origin, OriginHuman)); err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *PGRepository) ListMaterials(ctx context.Context, cursor *httpapi.Cursor, limit int) ([]Material, error) {
	query := `SELECT id, source, external_id, title, description, '' AS content, tags, category, ip_grade,
	                 fetched_at, created_at, review_status, origin
	            FROM materials WHERE parent_id IS NULL`
	args := []any{}
	if cursor != nil {
		args = append(args, cursor.CreatedAt, cursor.ID)
		query += fmt.Sprintf(" AND (created_at, id) < ($%d, $%d::uuid)", len(args)-1, len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY created_at DESC, id DESC LIMIT $%d", len(args))
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Material
	for rows.Next() {
		var m Material
		if err := rows.Scan(&m.ID, &m.Source, &m.ExternalID, &m.Title, &m.Description,
			&m.Content, &m.Tags, &m.Category, &m.IPGrade, &m.FetchedAt, &m.CreatedAt,
			&m.ReviewStatus, &m.Origin); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// SetMaterialReview flips the review gate on a parent ore and mirrors it
// onto the parent's chunk rows (the vector channel scans chunks directly).
func (r *PGRepository) SetMaterialReview(ctx context.Context, id, reviewStatus string) (Material, error) {
	var m Material
	err := db.RunSerializable(ctx, r.pool, func(tx pgx.Tx) error {
		row := tx.QueryRow(ctx,
			`UPDATE materials SET review_status = $2
			  WHERE id = $1 AND parent_id IS NULL
			 RETURNING id, source, external_id, title, category, ip_grade, review_status, origin, created_at`,
			id, reviewStatus)
		if err := row.Scan(&m.ID, &m.Source, &m.ExternalID, &m.Title, &m.Category,
			&m.IPGrade, &m.ReviewStatus, &m.Origin, &m.CreatedAt); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return ErrNotFound
			}
			return err
		}
		_, err := tx.Exec(ctx, `UPDATE materials SET review_status = $2 WHERE parent_id = $1`, id, reviewStatus)
		return err
	})
	if err != nil {
		return Material{}, err
	}
	return m, nil
}

// ---- material_requests tickets (forge_order_loop_spec §10.3) ----

const requestColumns = `id, domain, gap_key, gap_label, detail, status, seen_count,
	last_forge_id, fulfilled_by, created_at, updated_at`

func scanRequest(row rowScanner) (MaterialRequest, error) {
	var req MaterialRequest
	var lastForge, fulfilledBy *string
	err := row.Scan(&req.ID, &req.Domain, &req.GapKey, &req.GapLabel, &req.Detail, &req.Status,
		&req.SeenCount, &lastForge, &fulfilledBy, &req.CreatedAt, &req.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return MaterialRequest{}, ErrNotFound
	}
	if err != nil {
		return MaterialRequest{}, err
	}
	req.LastForgeID = deref(lastForge)
	req.FulfilledBy = deref(fulfilledBy)
	return req, nil
}

func (r *PGRepository) UpsertMaterialRequest(ctx context.Context, req MaterialRequest) (MaterialRequest, error) {
	row := r.pool.QueryRow(ctx,
		`INSERT INTO material_requests (id, domain, gap_key, gap_label, detail, status, seen_count,
		                                last_forge_id, created_at, updated_at)
		 VALUES ($1,$2,$3,$4,$5,'open',1,$6,$7,$7)
		 ON CONFLICT (domain, gap_key) WHERE status = 'open' DO UPDATE SET
		   seen_count = material_requests.seen_count + 1,
		   detail = EXCLUDED.detail,
		   last_forge_id = EXCLUDED.last_forge_id,
		   updated_at = EXCLUDED.updated_at
		 RETURNING `+requestColumns,
		req.ID, req.Domain, req.GapKey, req.GapLabel, req.Detail,
		nullable(req.LastForgeID), req.UpdatedAt)
	return scanRequest(row)
}

func (r *PGRepository) ListMaterialRequests(ctx context.Context, status string, limit int) ([]MaterialRequest, error) {
	query := `SELECT ` + requestColumns + ` FROM material_requests WHERE 1=1`
	args := []any{}
	if status != "" {
		args = append(args, status)
		query += fmt.Sprintf(" AND status = $%d", len(args))
	}
	args = append(args, limit)
	query += fmt.Sprintf(" ORDER BY seen_count DESC, updated_at DESC LIMIT $%d", len(args))
	rows, err := r.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []MaterialRequest
	for rows.Next() {
		req, err := scanRequest(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, req)
	}
	return out, rows.Err()
}

func (r *PGRepository) SetMaterialRequestStatus(ctx context.Context, id, status, fulfilledBy string) (MaterialRequest, error) {
	row := r.pool.QueryRow(ctx,
		`UPDATE material_requests
		    SET status = $2, fulfilled_by = COALESCE(NULLIF($3,'')::uuid, fulfilled_by), updated_at = now()
		  WHERE id = $1
		 RETURNING `+requestColumns, id, status, fulfilledBy)
	return scanRequest(row)
}

func (r *PGRepository) UpdateSkill(ctx context.Context, skill Skill, events []bus.OutboxRow) error {
	manifest, err := json.Marshal(skill.Manifest)
	if err != nil {
		return err
	}
	return db.RunSerializable(ctx, r.pool, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx,
			`UPDATE skills SET name=$2, version=$3, manifest=$4, doc_status=$5, bundle_state=$6,
			   publish_state=$7, list_price=NULLIF($8,'')::numeric, list_currency=$9, updated_at=$10
			 WHERE id=$1`,
			skill.ID, skill.Name, skill.Version, manifest, skill.DocStatus, skill.BundleState,
			skill.PublishState, skill.ListPrice, nullable(skill.ListCurrency), skill.UpdatedAt)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return ErrNotFound
		}
		return appendEventsTx(ctx, tx, events)
	})
}

// SoftDeleteSkill flips deleted_at to now() for the owner's live skill
// (forge-0010 §决策1). The owner predicate is in the WHERE clause, so a
// missing / wrong-owner / already-deleted skill simply affects 0 rows and
// returns hit=false (the caller maps that to not-found / idempotent no-op).
// The skills row and its object-store artifact are never touched —
// recovery is a manual `UPDATE skills SET deleted_at=NULL`.
func (r *PGRepository) SoftDeleteSkill(ctx context.Context, accountID, skillID string) (bool, error) {
	tag, err := r.pool.Exec(ctx,
		`UPDATE skills SET deleted_at = now(), updated_at = now()
		  WHERE id = $1 AND account_id = $2 AND deleted_at IS NULL`,
		skillID, accountID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (r *PGRepository) SkillDeleted(ctx context.Context, accountID, skillID string) (bool, error) {
	var deleted bool
	err := r.pool.QueryRow(ctx,
		`SELECT deleted_at IS NOT NULL FROM skills WHERE id = $1 AND account_id = $2`,
		skillID, accountID).Scan(&deleted)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return deleted, nil
}
