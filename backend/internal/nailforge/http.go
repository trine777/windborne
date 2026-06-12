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
	// P1-registered contracts, not routed in v0.2 (FORGE_DOMAIN_RESOLUTION
	// R7): answered with a uniform JSON 404 instead of a bare mux miss.
	mux.HandleFunc("POST /v1/forge/{id}/clarify", h.notRoutedP1)
	mux.HandleFunc("GET /v1/forge/{id}/stream", h.notRoutedP1)
	mux.HandleFunc("POST /v1/skills/{id}/publish", h.publishSkill)
	mux.HandleFunc("POST /v1/skills/{id}/unpublish", h.unpublishSkill)

	// Worker callbacks (api_spec §5.2 + forge_order_loop_spec §4).
	mux.HandleFunc("POST /internal/forge/{id}/phase", h.phase)
	mux.HandleFunc("POST /internal/forge/{id}/billing", h.billing)
	mux.HandleFunc("GET /internal/forge/{id}/billing-state", h.billingState)
	mux.HandleFunc("POST /internal/forge/{id}/acceptance", h.acceptance)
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
		IntentBrief  string `json:"intent_brief"`
		MaterialsRef string `json:"materials_ref"`
	}
	if err := json.Unmarshal(body, &req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	res, err := h.service.CreateForge(r.Context(), CreateForgeInput{
		AccountID:      r.Header.Get("X-Account-Id"),
		IntentBrief:    req.IntentBrief,
		MaterialsRef:   req.MaterialsRef,
		IdempotencyKey: r.Header.Get("Idempotency-Key"),
		RequestHash:    idem.HashRequest(body),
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
