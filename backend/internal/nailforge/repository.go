package nailforge

import (
	"context"
	"encoding/json"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/httpapi"
)

// Repository is the forge_db port. Every write method is one atomic
// transaction including its outbox rows (one aggregate per tx + outbox
// fan-out, api_spec §0 conventions).
type Repository interface {
	GetJob(ctx context.Context, id string) (ForgeJob, error)
	GetJobByReservation(ctx context.Context, reservationID string) (ForgeJob, error)
	JobSteps(ctx context.Context, jobID string) ([]ForgeStep, error)
	CountActiveJobs(ctx context.Context, accountID string) (int, error)
	ListJobs(ctx context.Context, accountID, status string, cursor *httpapi.Cursor, limit int) ([]ForgeJob, error)
	StaleJobs(ctx context.Context, status string, before time.Time, limit int) ([]ForgeJob, error)

	GetSkill(ctx context.Context, id string) (Skill, error)
	ListSkills(ctx context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]Skill, error)
	// SoftDeleteSkill marks the owner's skill deleted (deleted_at=now),
	// hiding it from /me/skills while keeping the row + object-store
	// artifact for owner-initiated recovery (forge-0010 §决策1). Returns
	// hit=true when this call set deleted_at; hit=false when the skill is
	// missing, not owned by accountID, or already soft-deleted (idempotent
	// no-op). The caller maps hit=false to a not-found semantics.
	SoftDeleteSkill(ctx context.Context, accountID, skillID string) (hit bool, err error)
	// SkillDeleted reports whether the skill exists, is owned by accountID,
	// and is already soft-deleted. Used to distinguish an idempotent
	// re-delete (deleted=true, success) from a not-found / non-owner
	// (deleted=false) after SoftDeleteSkill misses.
	SkillDeleted(ctx context.Context, accountID, skillID string) (deleted bool, err error)

	GetCommitIntent(ctx context.Context, forgeID string) (CommitIntent, error)
	UnlandedIntents(ctx context.Context, before time.Time, limit int) ([]CommitIntent, error)
	CountUnlanded(ctx context.Context, before time.Time) (int, error)

	InsertJob(ctx context.Context, job ForgeJob) error
	// UpdateJob persists the job row and appends events atomically.
	UpdateJob(ctx context.Context, job ForgeJob, events []bus.OutboxRow) error
	// RecordStep idempotently inserts one forge_steps row on the
	// (job_id, step, phase_seq) floor; when inserted it also applies the
	// job update and events in the same tx. A duplicate returns false
	// and applies nothing.
	RecordStep(ctx context.Context, step ForgeStep, job *ForgeJob, events []bus.OutboxRow) (bool, error)
	// InsertCommitIntent is idempotent on forge_id (tx-intent of R2).
	InsertCommitIntent(ctx context.Context, intent CommitIntent) error
	// LandIntent is tx-main of R2: skills row + job done + outbox +
	// skills_landed=true, atomically.
	LandIntent(ctx context.Context, job ForgeJob, skill Skill, events []bus.OutboxRow) error
	// MarkIntentLanded closes an intent whose skill already landed.
	MarkIntentLanded(ctx context.Context, forgeID string, at time.Time) error
	UpdateSkill(ctx context.Context, skill Skill, events []bus.OutboxRow) error

	// Materials yard (forge_order_loop_spec §5/§9). The retrieval surface
	// is two channels fused by the service layer: SearchMaterialsFTS is
	// the keyword waterfall (AND -> OR-token -> ILIKE, parent rows only),
	// SearchMaterialsVector is the pgvector cosine channel (chunk hits
	// fold back to their parent). Both honor the commercial IP filter and
	// the optional category pre-filter.
	SearchMaterialsFTS(ctx context.Context, query, category string, limit int) ([]MaterialHit, error)
	SearchMaterialsVector(ctx context.Context, embedding []float32, category string, limit int) ([]MaterialHit, error)
	// UpsertMaterial dedups on (source, external_id); a nil embedding
	// preserves any previously stored vector when the content hash is
	// unchanged (§9.5 idempotency).
	UpsertMaterial(ctx context.Context, m Material, embedding []float32) (Material, error)
	// MaterialMeta returns the stored (id, content_hash) for the dedup
	// key, or ErrNotFound.
	MaterialMeta(ctx context.Context, source, externalID string) (id, contentHash string, err error)
	// ReplaceMaterialChunks drops the parent's chunk rows and inserts the
	// given set (§9.2 chunk-as-row storage).
	ReplaceMaterialChunks(ctx context.Context, parent Material, chunks []MaterialChunk) error
	ListMaterials(ctx context.Context, cursor *httpapi.Cursor, limit int) ([]Material, error)
	// SetMaterialReview flips the §10.5 review gate on a parent ore (and
	// its chunk rows, which mirror the parent's gate).
	SetMaterialReview(ctx context.Context, id, reviewStatus string) (Material, error)

	// Material-request tickets (forge_order_loop_spec §10.3).
	// UpsertMaterialRequest aggregates on the open (domain, gap_key) row:
	// an existing open ticket bumps seen_count and refreshes
	// detail/last_forge_id; otherwise a new open row is inserted.
	UpsertMaterialRequest(ctx context.Context, req MaterialRequest) (MaterialRequest, error)
	// ListMaterialRequests returns tickets ordered by seen_count DESC
	// (priority signal), optionally filtered by status.
	ListMaterialRequests(ctx context.Context, status string, limit int) ([]MaterialRequest, error)
	SetMaterialRequestStatus(ctx context.Context, id, status, fulfilledBy string) (MaterialRequest, error)

	// ---- intake attachments (forge-0008 §A) ----
	InsertAttachment(ctx context.Context, a Attachment) error
	GetAttachment(ctx context.Context, id string) (Attachment, error)
	// ListAttachmentsByDraft returns the account's attachments for a draft
	// (owner-scoped echo + delete pre-check).
	ListAttachmentsByDraft(ctx context.Context, accountID, draftID string) ([]Attachment, error)
	// ListAttachmentsByForge returns the attachments bound to a forge job
	// (worker read; includes extracted_text).
	ListAttachmentsByForge(ctx context.Context, forgeID string) ([]Attachment, error)
	CountAttachmentsByDraft(ctx context.Context, accountID, draftID string) (int, error)
	DeleteAttachment(ctx context.Context, id, accountID string) error
	// BindAttachments binds the account's still-unbound attachments of a
	// draft to a forge job; returns how many rows were bound.
	BindAttachments(ctx context.Context, accountID, draftID, forgeID string) (int, error)

	// ---- intake clarify turns (forge-0008 §B) ----
	// RaiseClarify atomically inserts the pending turn and flips the job to
	// clarifying (worker raise).
	RaiseClarify(ctx context.Context, job ForgeJob, turn ClarifyTurn) error
	LatestClarifyTurn(ctx context.Context, forgeID string) (ClarifyTurn, error)
	ClarifyTurns(ctx context.Context, forgeID string) ([]ClarifyTurn, error)
	// AnswerClarify atomically settles the turn (answered|skipped) and
	// flips the job back to queued (owner answer).
	AnswerClarify(ctx context.Context, turn ClarifyTurn, job ForgeJob) error
	// ExpireClarify atomically marks the turn expired and applies the job
	// release transition with its outbox events (clarify-timeout sweeper).
	ExpireClarify(ctx context.Context, turn ClarifyTurn, job ForgeJob, events []bus.OutboxRow) error
	// PendingClarifyJobs returns clarifying jobs whose latest pending turn
	// was created before `before` (clarify-timeout sweeper input).
	PendingClarifyJobs(ctx context.Context, before time.Time, limit int) ([]ClarifyTurn, error)

	// ---- decomposition selection gate (forge_order_loop_spec §13.4) ----
	// PendingDecompositionJobs returns clarifying jobs whose decomposition
	// gate is still pending and were last touched before `before`
	// (decompose-timeout sweeper input). The gate reuses status=clarifying
	// but carries no clarify turn, so it has its own scan.
	PendingDecompositionJobs(ctx context.Context, before time.Time, limit int) ([]ForgeJob, error)
}

// newEvent builds one outbox row; event_id doubles as Nats-Msg-Id.
func newEvent(at time.Time, eventType, aggregateID string, payload any) bus.OutboxRow {
	raw, err := json.Marshal(payload)
	if err != nil {
		panic(err) // payload structs are local closed types
	}
	return bus.OutboxRow{
		ID:          NewUUID(),
		AggregateID: aggregateID,
		EventType:   eventType,
		Payload:     raw,
		OccurredAt:  at.UTC(),
	}
}

// MemoryRepository is the unit-test fake with the same transactional
// semantics surface as the Postgres implementation.
type MemoryRepository struct {
	mu        sync.RWMutex
	jobs      map[string]ForgeJob
	steps     map[string][]ForgeStep // by job id
	skills    map[string]Skill
	byArt     map[string]string // artifact_ref -> skill id
	intents   map[string]CommitIntent
	materials map[string]Material      // by (source|external_id), parent rows only
	embeds    map[string][]float32     // by material id
	chunks    map[string][]MaterialChunk // by parent material id
	requests  map[string]MaterialRequest // by id
	attaches  map[string]Attachment      // by attachment id
	clarifies map[string][]ClarifyTurn   // by forge id
	Outbox    []bus.OutboxRow
}

func NewMemoryRepository() *MemoryRepository {
	return &MemoryRepository{
		jobs:      map[string]ForgeJob{},
		steps:     map[string][]ForgeStep{},
		skills:    map[string]Skill{},
		byArt:     map[string]string{},
		intents:   map[string]CommitIntent{},
		materials: map[string]Material{},
		embeds:    map[string][]float32{},
		chunks:    map[string][]MaterialChunk{},
		requests:  map[string]MaterialRequest{},
		attaches:  map[string]Attachment{},
		clarifies: map[string][]ClarifyTurn{},
	}
}

func (r *MemoryRepository) GetJob(_ context.Context, id string) (ForgeJob, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	job, ok := r.jobs[id]
	if !ok {
		return ForgeJob{}, ErrNotFound
	}
	return job, nil
}

func (r *MemoryRepository) GetJobByReservation(_ context.Context, reservationID string) (ForgeJob, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, job := range r.jobs {
		if job.ReservationID == reservationID {
			return job, nil
		}
	}
	return ForgeJob{}, ErrNotFound
}

func (r *MemoryRepository) JobSteps(_ context.Context, jobID string) ([]ForgeStep, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	steps := append([]ForgeStep(nil), r.steps[jobID]...)
	sort.SliceStable(steps, func(i, j int) bool { return steps[i].PhaseSeq < steps[j].PhaseSeq })
	return steps, nil
}

func (r *MemoryRepository) CountActiveJobs(_ context.Context, accountID string) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n := 0
	for _, job := range r.jobs {
		if job.AccountID == accountID && !job.Terminal() {
			n++
		}
	}
	return n, nil
}

func (r *MemoryRepository) ListJobs(_ context.Context, accountID, status string, cursor *httpapi.Cursor, limit int) ([]ForgeJob, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []ForgeJob
	for _, job := range r.jobs {
		if accountID != "" && job.AccountID != accountID {
			continue
		}
		if status != "" && job.Status != status {
			continue
		}
		out = append(out, job)
	}
	sortDesc(out, func(j ForgeJob) (time.Time, string) { return j.CreatedAt, j.ID })
	out = afterCursor(out, cursor, func(j ForgeJob) (time.Time, string) { return j.CreatedAt, j.ID })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryRepository) StaleJobs(_ context.Context, status string, before time.Time, limit int) ([]ForgeJob, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []ForgeJob
	for _, job := range r.jobs {
		if job.Status != status {
			continue
		}
		anchor := job.CreatedAt
		if status == StatusQueued && job.QueuedAt != nil {
			anchor = *job.QueuedAt
		}
		if anchor.Before(before) {
			out = append(out, job)
		}
	}
	sortDesc(out, func(j ForgeJob) (time.Time, string) { return j.CreatedAt, j.ID })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryRepository) GetSkill(_ context.Context, id string) (Skill, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	skill, ok := r.skills[id]
	// Soft-deleted skills read as not-found (forge-0010 §决策1): the detail
	// read, owner download, rename/publish owner check all 404 consistently.
	if !ok || skill.DeletedAt != nil {
		return Skill{}, ErrNotFound
	}
	return skill, nil
}

func (r *MemoryRepository) ListSkills(_ context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]Skill, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []Skill
	for _, skill := range r.skills {
		if accountID != "" && skill.AccountID != accountID {
			continue
		}
		if skill.DeletedAt != nil {
			continue
		}
		out = append(out, skill)
	}
	sortDesc(out, func(s Skill) (time.Time, string) { return s.CreatedAt, s.ID })
	out = afterCursor(out, cursor, func(s Skill) (time.Time, string) { return s.CreatedAt, s.ID })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryRepository) GetCommitIntent(_ context.Context, forgeID string) (CommitIntent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	intent, ok := r.intents[forgeID]
	if !ok {
		return CommitIntent{}, ErrNotFound
	}
	return intent, nil
}

func (r *MemoryRepository) UnlandedIntents(_ context.Context, before time.Time, limit int) ([]CommitIntent, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []CommitIntent
	for _, intent := range r.intents {
		if !intent.SkillsLanded && intent.CommittedAt.Before(before) {
			out = append(out, intent)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].CommittedAt.Before(out[j].CommittedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryRepository) CountUnlanded(_ context.Context, before time.Time) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n := 0
	for _, intent := range r.intents {
		if !intent.SkillsLanded && intent.CommittedAt.Before(before) {
			n++
		}
	}
	return n, nil
}

func (r *MemoryRepository) InsertJob(_ context.Context, job ForgeJob) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.jobs[job.ID] = job
	return nil
}

func (r *MemoryRepository) UpdateJob(_ context.Context, job ForgeJob, events []bus.OutboxRow) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.jobs[job.ID]; !ok {
		return ErrNotFound
	}
	r.jobs[job.ID] = job
	r.Outbox = append(r.Outbox, events...)
	return nil
}

func (r *MemoryRepository) RecordStep(_ context.Context, step ForgeStep, job *ForgeJob, events []bus.OutboxRow) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.steps[step.JobID] {
		if existing.Node == step.Node && existing.PhaseSeq == step.PhaseSeq {
			return false, nil
		}
	}
	r.steps[step.JobID] = append(r.steps[step.JobID], step)
	if job != nil {
		r.jobs[job.ID] = *job
	}
	r.Outbox = append(r.Outbox, events...)
	return true, nil
}

func (r *MemoryRepository) InsertCommitIntent(_ context.Context, intent CommitIntent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.intents[intent.ForgeID]; ok {
		return nil
	}
	r.intents[intent.ForgeID] = intent
	return nil
}

func (r *MemoryRepository) LandIntent(_ context.Context, job ForgeJob, skill Skill, events []bus.OutboxRow) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.byArt[skill.ArtifactRef]; ok && existing != skill.ID {
		return ErrValidation // uq_skills_artifact guard; caller re-reads
	}
	r.skills[skill.ID] = skill
	r.byArt[skill.ArtifactRef] = skill.ID
	r.jobs[job.ID] = job
	if intent, ok := r.intents[job.ID]; ok {
		intent.SkillsLanded = true
		at := skill.CreatedAt
		intent.LandedAt = &at
		r.intents[job.ID] = intent
	}
	r.Outbox = append(r.Outbox, events...)
	return nil
}

func (r *MemoryRepository) MarkIntentLanded(_ context.Context, forgeID string, at time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	intent, ok := r.intents[forgeID]
	if !ok {
		return ErrNotFound
	}
	intent.SkillsLanded = true
	intent.LandedAt = &at
	r.intents[forgeID] = intent
	return nil
}

func (r *MemoryRepository) UpdateSkill(_ context.Context, skill Skill, events []bus.OutboxRow) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.skills[skill.ID]; !ok {
		return ErrNotFound
	}
	r.skills[skill.ID] = skill
	r.Outbox = append(r.Outbox, events...)
	return nil
}

// SoftDeleteSkill mirrors the PG `UPDATE ... WHERE id AND account_id AND
// deleted_at IS NULL` semantics: hit only when this call flips a live,
// owned skill to deleted. Missing / wrong-owner / already-deleted all
// return hit=false (not-found / idempotent no-op).
func (r *MemoryRepository) SoftDeleteSkill(_ context.Context, accountID, skillID string) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	skill, ok := r.skills[skillID]
	if !ok || skill.AccountID != accountID || skill.DeletedAt != nil {
		return false, nil
	}
	now := time.Now().UTC()
	skill.DeletedAt = &now
	r.skills[skillID] = skill
	return true, nil
}

func (r *MemoryRepository) SkillDeleted(_ context.Context, accountID, skillID string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	skill, ok := r.skills[skillID]
	return ok && skill.AccountID == accountID && skill.DeletedAt != nil, nil
}

func materialKey(source, externalID string) string { return source + "|" + externalID }

func (r *MemoryRepository) UpsertMaterial(_ context.Context, m Material, embedding []float32) (Material, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := materialKey(m.Source, m.ExternalID)
	if existing, ok := r.materials[key]; ok {
		m.ID, m.CreatedAt = existing.ID, existing.CreatedAt
	}
	r.materials[key] = m
	if embedding != nil {
		r.embeds[m.ID] = embedding
	}
	return m, nil
}

func (r *MemoryRepository) MaterialMeta(_ context.Context, source, externalID string) (string, string, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m, ok := r.materials[materialKey(source, externalID)]
	if !ok {
		return "", "", ErrNotFound
	}
	return m.ID, m.ContentHash, nil
}

func (r *MemoryRepository) ReplaceMaterialChunks(_ context.Context, parent Material, chunks []MaterialChunk) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.chunks[parent.ID] = append([]MaterialChunk(nil), chunks...)
	return nil
}

// SearchMaterialsFTS approximates the Postgres FTS ranking with case-fold
// token matching over title/description/content (test fake). It mirrors
// the production IP boundary: internal_only ore never reaches the forge
// retrieval surface (forge_order_loop_spec §8.4).
func (r *MemoryRepository) SearchMaterialsFTS(_ context.Context, query, category string, limit int) ([]MaterialHit, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	tokens := strings.Fields(strings.ToLower(query))
	var out []MaterialHit
	for _, m := range r.materials {
		if !retrievable(m) {
			continue
		}
		if category != "" && m.Category != category {
			continue
		}
		haystack := strings.ToLower(m.Title + " " + m.Description + " " + m.Content)
		score := 0.0
		for _, tok := range tokens {
			if strings.Contains(haystack, tok) {
				score++
			}
		}
		if score == 0 {
			continue
		}
		out = append(out, MaterialHit{
			ID: m.ID, Source: m.Source, Title: m.Title, Category: m.Category,
			Excerpt: excerpt(m.Description, m.Content), Content: m.Content, Score: score,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// SearchMaterialsVector mirrors the pgvector channel: cosine similarity
// over parent and chunk embeddings, chunk hits folded to their parent
// with the best score kept.
func (r *MemoryRepository) SearchMaterialsVector(_ context.Context, embedding []float32, category string, limit int) ([]MaterialHit, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	best := map[string]float64{}
	for _, m := range r.materials {
		if !retrievable(m) {
			continue
		}
		if category != "" && m.Category != category {
			continue
		}
		if vec, ok := r.embeds[m.ID]; ok {
			if s := cosine(embedding, vec); s > best[m.ID] {
				best[m.ID] = s
			}
		}
		for _, chunk := range r.chunks[m.ID] {
			if chunk.Embedding == nil {
				continue
			}
			if s := cosine(embedding, chunk.Embedding); s > best[m.ID] {
				best[m.ID] = s
			}
		}
	}
	var out []MaterialHit
	for _, m := range r.materials {
		score, ok := best[m.ID]
		if !ok {
			continue
		}
		out = append(out, MaterialHit{
			ID: m.ID, Source: m.Source, Title: m.Title, Category: m.Category,
			Excerpt: excerpt(m.Description, m.Content), Content: m.Content, Score: score,
		})
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

// retrievable mirrors the production forge retrieval hard filter
// (forge_order_loop_spec §8.4 + §10.5): commercial-grade AND approved
// only. An empty ReviewStatus counts as approved (pre-§10.5 rows).
func retrievable(m Material) bool {
	if m.IPGrade == IPGradeInternalOnly {
		return false
	}
	return m.ReviewStatus == "" || m.ReviewStatus == ReviewApproved
}

// Chunks is a test helper exposing a parent's stored chunk rows.
func (r *MemoryRepository) Chunks(parentID string) []MaterialChunk {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]MaterialChunk(nil), r.chunks[parentID]...)
}

// Embedding is a test helper exposing a material's stored vector.
func (r *MemoryRepository) Embedding(id string) []float32 {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.embeds[id]
}

func cosine(a, b []float32) float64 {
	if len(a) == 0 || len(a) != len(b) {
		return 0
	}
	var dot, na, nb float64
	for i := range a {
		dot += float64(a[i]) * float64(b[i])
		na += float64(a[i]) * float64(a[i])
		nb += float64(b[i]) * float64(b[i])
	}
	if na == 0 || nb == 0 {
		return 0
	}
	return dot / (math.Sqrt(na) * math.Sqrt(nb))
}

func (r *MemoryRepository) ListMaterials(_ context.Context, cursor *httpapi.Cursor, limit int) ([]Material, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []Material
	for _, m := range r.materials {
		out = append(out, m)
	}
	sortDesc(out, func(m Material) (time.Time, string) { return m.CreatedAt, m.ID })
	out = afterCursor(out, cursor, func(m Material) (time.Time, string) { return m.CreatedAt, m.ID })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryRepository) SetMaterialReview(_ context.Context, id, reviewStatus string) (Material, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for key, m := range r.materials {
		if m.ID == id {
			m.ReviewStatus = reviewStatus
			r.materials[key] = m
			return m, nil
		}
	}
	return Material{}, ErrNotFound
}

func (r *MemoryRepository) UpsertMaterialRequest(_ context.Context, req MaterialRequest) (MaterialRequest, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for id, existing := range r.requests {
		if existing.Status == RequestOpen && existing.Domain == req.Domain && existing.GapKey == req.GapKey {
			existing.SeenCount++
			existing.Detail = req.Detail
			existing.LastForgeID = req.LastForgeID
			existing.UpdatedAt = req.UpdatedAt
			r.requests[id] = existing
			return existing, nil
		}
	}
	r.requests[req.ID] = req
	return req, nil
}

func (r *MemoryRepository) ListMaterialRequests(_ context.Context, status string, limit int) ([]MaterialRequest, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []MaterialRequest
	for _, req := range r.requests {
		if status != "" && req.Status != status {
			continue
		}
		out = append(out, req)
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].SeenCount == out[j].SeenCount {
			return out[i].UpdatedAt.After(out[j].UpdatedAt)
		}
		return out[i].SeenCount > out[j].SeenCount
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryRepository) SetMaterialRequestStatus(_ context.Context, id, status, fulfilledBy string) (MaterialRequest, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	req, ok := r.requests[id]
	if !ok {
		return MaterialRequest{}, ErrNotFound
	}
	req.Status = status
	if fulfilledBy != "" {
		req.FulfilledBy = fulfilledBy
	}
	r.requests[id] = req
	return req, nil
}

// ---- intake attachments (forge-0008 §A) ----

func (r *MemoryRepository) InsertAttachment(_ context.Context, a Attachment) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.attaches[a.ID] = a
	return nil
}

func (r *MemoryRepository) GetAttachment(_ context.Context, id string) (Attachment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	a, ok := r.attaches[id]
	if !ok {
		return Attachment{}, ErrNotFound
	}
	return a, nil
}

func (r *MemoryRepository) ListAttachmentsByDraft(_ context.Context, accountID, draftID string) ([]Attachment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []Attachment
	for _, a := range r.attaches {
		if a.AccountID == accountID && a.DraftID == draftID {
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (r *MemoryRepository) ListAttachmentsByForge(_ context.Context, forgeID string) ([]Attachment, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []Attachment
	for _, a := range r.attaches {
		if a.ForgeID == forgeID {
			out = append(out, a)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	return out, nil
}

func (r *MemoryRepository) CountAttachmentsByDraft(_ context.Context, accountID, draftID string) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n := 0
	for _, a := range r.attaches {
		if a.AccountID == accountID && a.DraftID == draftID {
			n++
		}
	}
	return n, nil
}

func (r *MemoryRepository) DeleteAttachment(_ context.Context, id, accountID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a, ok := r.attaches[id]
	if !ok || a.AccountID != accountID || a.ForgeID != "" {
		return ErrNotFound
	}
	delete(r.attaches, id)
	return nil
}

func (r *MemoryRepository) BindAttachments(_ context.Context, accountID, draftID, forgeID string) (int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n := 0
	for id, a := range r.attaches {
		if a.AccountID == accountID && a.DraftID == draftID && a.ForgeID == "" {
			a.ForgeID = forgeID
			r.attaches[id] = a
			n++
		}
	}
	return n, nil
}

// ---- intake clarify turns (forge-0008 §B) ----

func (r *MemoryRepository) RaiseClarify(_ context.Context, job ForgeJob, turn ClarifyTurn) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.jobs[job.ID]; !ok {
		return ErrNotFound
	}
	r.clarifies[turn.ForgeID] = append(r.clarifies[turn.ForgeID], turn)
	r.jobs[job.ID] = job
	return nil
}

func (r *MemoryRepository) LatestClarifyTurn(_ context.Context, forgeID string) (ClarifyTurn, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	turns := r.clarifies[forgeID]
	if len(turns) == 0 {
		return ClarifyTurn{}, ErrNotFound
	}
	latest := turns[0]
	for _, t := range turns {
		if t.TurnSeq > latest.TurnSeq {
			latest = t
		}
	}
	return latest, nil
}

func (r *MemoryRepository) ClarifyTurns(_ context.Context, forgeID string) ([]ClarifyTurn, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	turns := append([]ClarifyTurn(nil), r.clarifies[forgeID]...)
	sort.SliceStable(turns, func(i, j int) bool { return turns[i].TurnSeq < turns[j].TurnSeq })
	return turns, nil
}

func (r *MemoryRepository) updateTurnLocked(turn ClarifyTurn) {
	turns := r.clarifies[turn.ForgeID]
	for i, t := range turns {
		if t.ID == turn.ID {
			turns[i] = turn
			return
		}
	}
}

func (r *MemoryRepository) AnswerClarify(_ context.Context, turn ClarifyTurn, job ForgeJob) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.jobs[job.ID]; !ok {
		return ErrNotFound
	}
	r.updateTurnLocked(turn)
	r.jobs[job.ID] = job
	return nil
}

func (r *MemoryRepository) ExpireClarify(_ context.Context, turn ClarifyTurn, job ForgeJob, events []bus.OutboxRow) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.jobs[job.ID]; !ok {
		return ErrNotFound
	}
	r.updateTurnLocked(turn)
	r.jobs[job.ID] = job
	r.Outbox = append(r.Outbox, events...)
	return nil
}

func (r *MemoryRepository) PendingClarifyJobs(_ context.Context, before time.Time, limit int) ([]ClarifyTurn, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []ClarifyTurn
	for forgeID, turns := range r.clarifies {
		job, ok := r.jobs[forgeID]
		if !ok || job.Status != StatusClarifying {
			continue
		}
		for _, t := range turns {
			if t.Status == ClarifyPending && t.CreatedAt.Before(before) {
				out = append(out, t)
			}
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].CreatedAt.Before(out[j].CreatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func (r *MemoryRepository) PendingDecompositionJobs(_ context.Context, before time.Time, limit int) ([]ForgeJob, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []ForgeJob
	for _, job := range r.jobs {
		if job.Status != StatusClarifying || job.Decomposition == nil {
			continue
		}
		if job.Decomposition.Status != DecompPending {
			continue
		}
		if job.UpdatedAt.Before(before) {
			out = append(out, job)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].UpdatedAt.Before(out[j].UpdatedAt) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func excerpt(description, content string) string {
	text := strings.TrimSpace(description)
	if text == "" {
		text = strings.TrimSpace(content)
	}
	if runes := []rune(text); len(runes) > 280 {
		return string(runes[:280])
	}
	return text
}

// EventsOfType is a test helper.
func (r *MemoryRepository) EventsOfType(eventType string) []bus.OutboxRow {
	r.mu.RLock()
	defer r.mu.RUnlock()
	var out []bus.OutboxRow
	for _, row := range r.Outbox {
		if row.EventType == eventType {
			out = append(out, row)
		}
	}
	return out
}

func sortDesc[T any](items []T, key func(T) (time.Time, string)) {
	sort.SliceStable(items, func(i, j int) bool {
		ai, idi := key(items[i])
		aj, idj := key(items[j])
		if ai.Equal(aj) {
			return idi > idj
		}
		return ai.After(aj)
	})
}

func afterCursor[T any](items []T, cursor *httpapi.Cursor, key func(T) (time.Time, string)) []T {
	if cursor == nil {
		return items
	}
	out := items[:0:0]
	for _, item := range items {
		at, id := key(item)
		if at.Before(cursor.CreatedAt) || (at.Equal(cursor.CreatedAt) && id < cursor.ID) {
			out = append(out, item)
		}
	}
	return out
}
