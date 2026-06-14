package nailforge

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"time"

	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/idem"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler { return &Handler{service: service} }

func (h *Handler) Register(mux *http.ServeMux) {
	// Customer surface (api_spec §5).
	mux.HandleFunc("POST /v1/forge", h.createForge)
	mux.HandleFunc("GET /v1/forge/{id}", h.getForge)
	mux.HandleFunc("POST /v1/forge/{id}/abandon", h.abandonForge)
	// Intent clarification, now routed (forge-0008 §B). SSE stream stays P1.
	mux.HandleFunc("POST /v1/forge/{id}/clarify", h.answerClarify)
	// Decomposition selection gate (forge_order_loop_spec §13.4): the owner
	// resolves the tier (continue) or trims a subset before charged forging.
	mux.HandleFunc("POST /v1/forge/{id}/decomposition", h.decideDecomposition)
	mux.HandleFunc("GET /v1/forge/{id}/stream", h.notRoutedP1)
	// Forge intake attachments (forge-0008 §A): upload/list/delete are
	// keyed by draft_id and owned by the JWT subject.
	mux.HandleFunc("POST /v1/forge/attachments", h.uploadAttachment)
	mux.HandleFunc("GET /v1/forge/attachments", h.listDraftAttachments)
	mux.HandleFunc("DELETE /v1/forge/attachments/{id}", h.deleteAttachment)
	mux.HandleFunc("POST /v1/skills/{id}/publish", h.publishSkill)
	mux.HandleFunc("POST /v1/skills/{id}/unpublish", h.unpublishSkill)
	mux.HandleFunc("POST /v1/skills/{id}/rename", h.renameSkill)
	mux.HandleFunc("DELETE /v1/skills/{id}", h.deleteSkill)

	// Worker callbacks (api_spec §5.2 + forge_order_loop_spec §4).
	mux.HandleFunc("POST /internal/forge/{id}/phase", h.phase)
	mux.HandleFunc("POST /internal/forge/{id}/billing", h.billing)
	mux.HandleFunc("GET /internal/forge/{id}/billing-state", h.billingState)
	mux.HandleFunc("POST /internal/forge/{id}/acceptance", h.acceptance)
	// Intake worker reads/callbacks (forge-0008): bound attachments with
	// extracted text, raise a clarify turn, read clarify history.
	mux.HandleFunc("GET /internal/forge/{id}/attachments", h.forgeAttachments)
	mux.HandleFunc("POST /internal/forge/{id}/clarify-request", h.raiseClarify)
	mux.HandleFunc("GET /internal/forge/{id}/clarify-turns", h.clarifyHistory)
	// Decomposition node (forge_order_loop_spec §13.4): the worker records
	// the proposed packages (tier verdict + gate decision) and reads the
	// settled plan back on resume.
	mux.HandleFunc("POST /internal/forge/{id}/decompose", h.recordDecomposition)
	mux.HandleFunc("GET /internal/forge/{id}/decomposition", h.getDecomposition)
	mux.HandleFunc("GET /internal/materials/search", h.searchMaterials)
	// Quality-source supply loop (forge_order_loop_spec §10): gap report
	// from the confirm node (fire-and-forget on the worker side).
	mux.HandleFunc("POST /internal/forge/{id}/material-gaps", h.materialGaps)

	// Gateway BFF downstream reads (O8).
	mux.HandleFunc("GET /internal/forge-jobs", h.listForgeJobs)
	mux.HandleFunc("GET /internal/skills", h.listSkills)
	mux.HandleFunc("GET /internal/skills/{id}", h.getSkill)
	mux.HandleFunc("GET /internal/skills/{id}/artifact-url", h.artifactURL)

	// Operator surface (api_spec §9).
	mux.HandleFunc("GET /internal/ops/forge-jobs", h.opsForgeJobs)
	mux.HandleFunc("GET /internal/ops/artifacts", h.opsArtifacts)
	mux.HandleFunc("POST /internal/ops/forge-jobs/{id}/retry", h.opsRetryJob)
	mux.HandleFunc("POST /internal/ops/forge-jobs/{id}/abandon", h.opsAbandonJob)
	mux.HandleFunc("POST /internal/ops/skills/{id}/re-sign-url", h.opsReSignURL)
	mux.HandleFunc("GET /internal/ops/outbox", h.opsOutbox)
	mux.HandleFunc("POST /internal/ops/materials", h.opsUpsertMaterial)
	mux.HandleFunc("GET /internal/ops/materials", h.opsListMaterials)
	// Quality-source supply loop operator surface (§10.3/§10.5).
	mux.HandleFunc("GET /internal/ops/material-requests", h.opsMaterialRequests)
	mux.HandleFunc("POST /internal/ops/material-requests/{id}/status", h.opsRequestStatus)
	mux.HandleFunc("POST /internal/ops/materials/{id}/review", h.opsReviewMaterial)
}

func (h *Handler) createForge(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, ErrValidation)
		return
	}
	var req struct {
		IntentBrief       string `json:"intent_brief"`
		MaterialsRef      string `json:"materials_ref"`
		AttachmentDraftID string `json:"attachment_draft_id"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	res, err := h.service.CreateForge(r.Context(), CreateForgeInput{
		AccountID:         r.Header.Get("X-Account-Id"),
		IntentBrief:       req.IntentBrief,
		MaterialsRef:      req.MaterialsRef,
		AttachmentDraftID: req.AttachmentDraftID,
		IdempotencyKey:    r.Header.Get("Idempotency-Key"),
		RequestHash:       idem.HashRequest(body),
	})
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusAccepted, map[string]string{"forge_id": res.ForgeID, "status": res.Status})
}

func (h *Handler) getForge(w http.ResponseWriter, r *http.Request) {
	view, err := h.service.Job(r.Context(), r.Header.Get("X-Account-Id"), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, view)
}

func (h *Handler) abandonForge(w http.ResponseWriter, r *http.Request) {
	job, err := h.service.Abandon(r.Context(), r.Header.Get("X-Account-Id"), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{"status": job.Status})
}

func (h *Handler) notRoutedP1(w http.ResponseWriter, _ *http.Request) {
	httpapi.Error(w, http.StatusNotFound, httpapi.CodeErrNotFound, "endpoint is registered for P1 and not routed in v0.2")
}

// ---- intake: attachments (forge-0008 §A) ----

func (h *Handler) uploadAttachment(w http.ResponseWriter, r *http.Request) {
	accountID := r.Header.Get("X-Account-Id")
	if accountID == "" {
		writeError(w, ErrValidation)
		return
	}
	// Cap the multipart parse at the configured per-file limit (+headroom
	// for the multipart envelope) so an oversized body is rejected early.
	maxBytes := h.service.cfg.AttachmentMaxBytes
	if maxBytes <= 0 {
		maxBytes = 5 << 20
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes+(1<<16))
	if err := r.ParseMultipartForm(maxBytes + (1 << 16)); err != nil {
		writeError(w, ErrUploadNotSupported)
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, coded(httpapi.CodeValidationError, "file field is required"))
		return
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		writeError(w, ErrUploadNotSupported)
		return
	}
	contentType := header.Header.Get("Content-Type")
	res, err := h.service.UploadAttachment(r.Context(), UploadAttachmentInput{
		AccountID:   accountID,
		DraftID:     r.FormValue("draft_id"),
		Filename:    header.Filename,
		ContentType: contentType,
		Data:        data,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusCreated, res)
}

func (h *Handler) listDraftAttachments(w http.ResponseWriter, r *http.Request) {
	items, err := h.service.ListDraftAttachments(r.Context(), r.Header.Get("X-Account-Id"), r.URL.Query().Get("draft_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	if items == nil {
		items = []AttachmentView{}
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) deleteAttachment(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteAttachment(r.Context(), r.Header.Get("X-Account-Id"), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]bool{"deleted": true})
}

// attachmentWire is the internal worker view of a bound attachment: the
// extracted text rides along so the worker injects user-brought ore
// without an object-store round trip.
type attachmentWire struct {
	ID            string `json:"id"`
	Filename      string `json:"filename"`
	ContentType   string `json:"content_type"`
	Kind          string `json:"kind"`
	SizeBytes     int64  `json:"size_bytes"`
	ExtractedText string `json:"extracted_text,omitempty"`
}

func (h *Handler) forgeAttachments(w http.ResponseWriter, r *http.Request) {
	attaches, err := h.service.ForgeAttachments(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]attachmentWire, 0, len(attaches))
	for _, a := range attaches {
		items = append(items, attachmentWire{
			ID: a.ID, Filename: a.Filename, ContentType: a.ContentType,
			Kind: a.Kind, SizeBytes: a.SizeBytes, ExtractedText: a.ExtractedText,
		})
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{"items": items})
}

// ---- intake: clarification (forge-0008 §B) ----

func (h *Handler) answerClarify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TurnID string `json:"turn_id"`
		Answer string `json:"answer"`
		Skip   bool   `json:"skip"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	view, err := h.service.AnswerClarify(r.Context(), r.Header.Get("X-Account-Id"), r.PathValue("id"), AnswerClarifyInput{
		TurnID: req.TurnID, Answer: req.Answer, Skip: req.Skip,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, view)
}

func (h *Handler) raiseClarify(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Questions []string `json:"questions"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	turn, err := h.service.RaiseClarify(r.Context(), r.PathValue("id"), req.Questions)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"turn_id": turn.ID, "turn_seq": turn.TurnSeq, "questions": turn.Questions, "status": turn.Status,
	})
}

// ---- decomposition selection gate (forge_order_loop_spec §13.4) ----

func (h *Handler) recordDecomposition(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Packages []DecompositionPackage `json:"packages"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	res, err := h.service.RecordDecomposition(r.Context(), r.PathValue("id"), req.Packages)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, res)
}

func (h *Handler) getDecomposition(w http.ResponseWriter, r *http.Request) {
	d, err := h.service.GetDecomposition(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, newDecompositionView(d))
}

func (h *Handler) decideDecomposition(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action      string `json:"action"`
		KeepIndices []int  `json:"keep_indices"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	view, err := h.service.DecideDecomposition(r.Context(), r.Header.Get("X-Account-Id"), r.PathValue("id"), DecideDecompositionInput{
		Action: req.Action, KeepIndices: req.KeepIndices,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, view)
}

func (h *Handler) clarifyHistory(w http.ResponseWriter, r *http.Request) {
	turns, err := h.service.ClarifyHistory(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	if turns == nil {
		turns = []ClarifyTurn{}
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{"items": turns})
}

func (h *Handler) phase(w http.ResponseWriter, r *http.Request) {
	var input PhaseInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		writeError(w, ErrValidation)
		return
	}
	if err := h.service.ApplyPhase(r.Context(), r.PathValue("id"), input); err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]bool{"accepted": true})
}

func (h *Handler) billing(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action         string `json:"action"`
		IdempotencyKey string `json:"idempotency_key"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	view, err := h.service.Bill(r.Context(), r.PathValue("id"), req.Action, req.IdempotencyKey)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, view)
}

func (h *Handler) billingState(w http.ResponseWriter, r *http.Request) {
	view, err := h.service.BillingState(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, view)
}

func (h *Handler) acceptance(w http.ResponseWriter, r *http.Request) {
	view, err := h.service.Acceptance(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, view)
}

func (h *Handler) searchMaterials(w http.ResponseWriter, r *http.Request) {
	limit := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			writeError(w, ErrValidation)
			return
		}
		limit = n
	}
	hits, err := h.service.SearchMaterials(r.Context(), r.URL.Query().Get("q"), r.URL.Query().Get("category"), limit)
	if err != nil {
		writeError(w, err)
		return
	}
	if hits == nil {
		hits = []MaterialHit{}
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{"items": hits})
}

func (h *Handler) listForgeJobs(w http.ResponseWriter, r *http.Request) {
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		writeError(w, ErrValidation)
		return
	}
	page, err := h.service.ListJobs(r.Context(), r.URL.Query().Get("account_id"), cursor, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *Handler) listSkills(w http.ResponseWriter, r *http.Request) {
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		writeError(w, ErrValidation)
		return
	}
	page, err := h.service.ListSkills(r.Context(), r.URL.Query().Get("account_id"), cursor, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

type skillResponse struct {
	ID           string         `json:"id"`
	AccountID    string         `json:"account_id"`
	Name         string         `json:"name"`
	Version      string         `json:"version"`
	Manifest     map[string]any `json:"manifest"`
	ArtifactRef  string         `json:"artifact_ref,omitempty"`
	PublishState string         `json:"publish_state"`
	ListPrice    string         `json:"list_price,omitempty"`
	DocStatus    string         `json:"doc_status"`
	BundleState  string         `json:"bundle_state"`
	ForgeJobID   string         `json:"forge_job_id"`
	CreatedAt    time.Time      `json:"created_at"`
}

func toSkillResponse(skill Skill) skillResponse {
	return skillResponse{
		ID: skill.ID, AccountID: skill.AccountID, Name: skill.Name, Version: skill.Version,
		Manifest: skill.Manifest, ArtifactRef: skill.ArtifactRef, PublishState: skill.PublishState,
		ListPrice: skill.ListPrice, DocStatus: skill.DocStatus, BundleState: skill.BundleState,
		ForgeJobID: skill.ForgeJobID, CreatedAt: skill.CreatedAt,
	}
}

func (h *Handler) getSkill(w http.ResponseWriter, r *http.Request) {
	skill, err := h.service.Skill(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, toSkillResponse(skill))
}

func (h *Handler) artifactURL(w http.ResponseWriter, r *http.Request) {
	url, expiresAt, err := h.service.ArtifactURL(r.Context(), r.PathValue("id"), r.Header.Get("X-Account-Id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{
		"signed_url": url,
		"expires_at": expiresAt.UTC().Format(time.RFC3339),
	})
}

func (h *Handler) publishSkill(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeError(w, ErrValidation)
		return
	}
	var req struct {
		ListPrice string `json:"list_price"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	skill, err := h.service.Publish(r.Context(), r.Header.Get("X-Account-Id"), r.PathValue("id"),
		req.ListPrice, r.Header.Get("Idempotency-Key"), idem.HashRequest(body))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{
		"id": skill.ID, "publish_state": skill.PublishState, "list_price": skill.ListPrice,
	})
}

func (h *Handler) renameSkill(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	skill, err := h.service.Rename(r.Context(), r.Header.Get("X-Account-Id"), r.PathValue("id"), req.Name)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{
		"id": skill.ID, "name": skill.Name, "version": skill.Version,
	})
}

// deleteSkill soft-deletes the owner's skill (forge-0010 §决策1): account
// id is the gateway-injected X-Account-Id (same trust boundary as
// renameSkill); 204 on success (incl. idempotent re-delete), 404 when the
// skill is missing or owned by someone else.
func (h *Handler) deleteSkill(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteSkill(r.Context(), r.Header.Get("X-Account-Id"), r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) unpublishSkill(w http.ResponseWriter, r *http.Request) {
	skill, err := h.service.Unpublish(r.Context(), r.Header.Get("X-Account-Id"), r.PathValue("id"),
		r.Header.Get("Idempotency-Key"), idem.HashRequest(nil))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{"id": skill.ID, "publish_state": skill.PublishState})
}

// ---- operator handlers ----

type opsNoteBody struct {
	AccountID string `json:"account_id"`
	Note      string `json:"note"`
}

func decodeNote(r *http.Request) (opsNoteBody, error) {
	var body opsNoteBody
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		return opsNoteBody{}, ErrValidation
	}
	if body.Note == "" {
		return opsNoteBody{}, coded(httpapi.CodeValidationError, "note is required")
	}
	return body, nil
}

func (h *Handler) opsForgeJobs(w http.ResponseWriter, r *http.Request) {
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		writeError(w, ErrValidation)
		return
	}
	page, err := h.service.OpsForgeJobs(r.Context(), r.URL.Query().Get("status"), cursor, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *Handler) opsArtifacts(w http.ResponseWriter, r *http.Request) {
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		writeError(w, ErrValidation)
		return
	}
	page, err := h.service.OpsArtifacts(r.Context(), cursor, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *Handler) opsRetryJob(w http.ResponseWriter, r *http.Request) {
	body, err := decodeNote(r)
	if err != nil {
		writeError(w, err)
		return
	}
	job, err := h.service.OpsRetryJob(r.Context(), r.PathValue("id"), body.Note)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{"status": job.Status})
}

func (h *Handler) opsAbandonJob(w http.ResponseWriter, r *http.Request) {
	body, err := decodeNote(r)
	if err != nil {
		writeError(w, err)
		return
	}
	job, err := h.service.OpsAbandonJob(r.Context(), r.PathValue("id"), body.Note)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{"status": job.Status})
}

func (h *Handler) opsReSignURL(w http.ResponseWriter, r *http.Request) {
	body, err := decodeNote(r)
	if err != nil {
		writeError(w, err)
		return
	}
	url, expiresAt, err := h.service.OpsReSignSkillURL(r.Context(), r.PathValue("id"), body.AccountID, body.Note)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{
		"signed_url": url,
		"expires_at": expiresAt.UTC().Format(time.RFC3339),
	})
}

func (h *Handler) opsUpsertMaterial(w http.ResponseWriter, r *http.Request) {
	var m Material
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<20)).Decode(&m); err != nil {
		writeError(w, ErrValidation)
		return
	}
	stored, err := h.service.OpsUpsertMaterial(r.Context(), m)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{"id": stored.ID, "source": stored.Source, "external_id": stored.ExternalID})
}

func (h *Handler) opsListMaterials(w http.ResponseWriter, r *http.Request) {
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		writeError(w, ErrValidation)
		return
	}
	page, err := h.service.OpsListMaterials(r.Context(), cursor, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *Handler) materialGaps(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Items []MaterialGap `json:"items"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<20)).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	landed, err := h.service.ReportMaterialGaps(r.Context(), r.PathValue("id"), req.Items)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]int{"landed": landed})
}

func (h *Handler) opsMaterialRequests(w http.ResponseWriter, r *http.Request) {
	limit := 0
	if raw := r.URL.Query().Get("limit"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			writeError(w, ErrValidation)
			return
		}
		limit = n
	}
	items, err := h.service.OpsListMaterialRequests(r.Context(), r.URL.Query().Get("status"), limit)
	if err != nil {
		writeError(w, err)
		return
	}
	if items == nil {
		items = []MaterialRequest{}
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{"items": items})
}

func (h *Handler) opsRequestStatus(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Status      string `json:"status"`
		FulfilledBy string `json:"fulfilled_by"`
		Note        string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	updated, err := h.service.OpsSetMaterialRequestStatus(r.Context(), r.PathValue("id"), req.Status, req.FulfilledBy)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, updated)
}

func (h *Handler) opsReviewMaterial(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Action string `json:"action"`
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	m, err := h.service.OpsReviewMaterial(r.Context(), r.PathValue("id"), req.Action)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]string{
		"id": m.ID, "review_status": m.ReviewStatus, "origin": m.Origin,
	})
}

func (h *Handler) opsOutbox(w http.ResponseWriter, r *http.Request) {
	view, err := h.service.OpsOutbox(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, view)
}

func writeError(w http.ResponseWriter, err error) {
	var apiErr *Error
	if errors.As(err, &apiErr) {
		httpapi.Error(w, apiErr.HTTPStatus(), apiErr.Code, apiErr.Message)
		return
	}
	if errors.Is(err, idem.ErrKeyConflict) {
		httpapi.Error(w, http.StatusConflict, httpapi.CodeIdentityConflict, "idempotency key conflict")
		return
	}
	httpapi.Error(w, http.StatusInternalServerError, "InternalError", "internal error")
}
