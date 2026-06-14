package entitlement

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/httpapi"
)

// OutboxStats powers GET /internal/ops/outbox (api_spec §9.1);
// bus.PGOutboxStore satisfies it.
type OutboxStats interface {
	Stats(ctx context.Context) (unsent int64, oldestAge time.Duration, err error)
}

type Handler struct {
	service *Service
	outbox  OutboxStats
	logger  *slog.Logger
}

func InstallRoutes(svc *Service, outbox OutboxStats, logger *slog.Logger) func(*http.ServeMux, config.Config) {
	if logger == nil {
		logger = slog.Default()
	}
	handler := Handler{service: svc, outbox: outbox, logger: logger}
	return func(mux *http.ServeMux, _ config.Config) {
		mux.HandleFunc("GET /v1/entitlements/check", handler.check)
		mux.HandleFunc("POST /internal/entitlements/grant", handler.grant)
		mux.HandleFunc("GET /v1/assets/{asset_ref}/download", handler.download)
		mux.HandleFunc("GET /internal/entitlements", handler.listEntitlements)
		mux.HandleFunc("POST /internal/assets/assetize", handler.assetize)
		mux.HandleFunc("GET /internal/assets", handler.assetDetail)
		mux.HandleFunc("DELETE /internal/assets", handler.removeAsset)
		mux.HandleFunc("GET /internal/access-log", handler.listAccessLog)
		mux.HandleFunc("POST /internal/ops/assets/{asset_ref}/re-sign-url", handler.opsReSignURL)
		mux.HandleFunc("GET /internal/ops/outbox", handler.opsOutbox)
	}
}

type validityBody struct {
	From *time.Time `json:"from,omitempty"`
	To   *time.Time `json:"to,omitempty"`
}

type checkResponse struct {
	Active   bool          `json:"active"`
	Validity *validityBody `json:"validity,omitempty"`
}

func (h Handler) check(w http.ResponseWriter, r *http.Request) {
	accountID, ok := accountIDFromHeader(w, r)
	if !ok {
		return
	}
	ent, active, err := h.service.Check(r.Context(), accountID, Kind(r.URL.Query().Get("kind")), r.URL.Query().Get("ref"))
	if err != nil {
		writeError(w, err)
		return
	}
	resp := checkResponse{Active: active}
	if active && (ent.ValidityFrom != nil || ent.ValidityTo != nil) {
		resp.Validity = &validityBody{From: ent.ValidityFrom, To: ent.ValidityTo}
	}
	httpapi.JSON(w, http.StatusOK, resp)
}

type grantRequest struct {
	AccountID string `json:"account_id"`
	Kind      Kind   `json:"kind"`
	Ref       string `json:"ref"`
}

type entitlementResponse struct {
	ID        string    `json:"id"`
	AccountID string    `json:"account_id"`
	Kind      Kind      `json:"kind"`
	Ref       string    `json:"ref"`
	Status    Status    `json:"status"`
	GrantedAt time.Time `json:"granted_at"`
}

func (h Handler) grant(w http.ResponseWriter, r *http.Request) {
	var req grantRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	ent, err := h.service.Grant(r.Context(), req.AccountID, req.Kind, req.Ref)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, entitlementDTO(ent))
}

type downloadResponse struct {
	SignedURL string    `json:"signed_url"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (h Handler) download(w http.ResponseWriter, r *http.Request) {
	accountID, ok := accountIDFromHeader(w, r)
	if !ok {
		return
	}
	signed, err := h.service.Download(r.Context(), accountID, r.PathValue("asset_ref"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, downloadResponse{SignedURL: signed.URL, ExpiresAt: signed.ExpiresAt})
}

type libraryEntitlement struct {
	AssetRef  string    `json:"asset_ref"`
	GrantedAt time.Time `json:"granted_at"`
	// Assetized form fields (LEFT JOIN asset_details); omitted when the
	// row has no filled detail (purchased asset → frontend catalog fallback).
	Title         string   `json:"title,omitempty"`
	Summary       string   `json:"summary,omitempty"`
	Category      string   `json:"category,omitempty"`
	Tags          []string `json:"tags,omitempty"`
	Positioning   string   `json:"positioning,omitempty"`
	SourceSkillID string   `json:"source_skill_id,omitempty"`
}

// assetDetailResponse is the owner-scoped GET /internal/assets shape and
// the POST /internal/assets/assetize echo.
type assetDetailResponse struct {
	AssetRef      string            `json:"asset_ref"`
	Title         string            `json:"title,omitempty"`
	Summary       string            `json:"summary,omitempty"`
	Category      string            `json:"category,omitempty"`
	Tags          []string          `json:"tags"`
	Positioning   string            `json:"positioning,omitempty"`
	SourceSkillID string            `json:"source_skill_id,omitempty"`
	GrantedAt     time.Time         `json:"granted_at"`
	UpdatedAt     time.Time         `json:"updated_at,omitempty"`
	Manifest      *manifestResponse `json:"manifest,omitempty"`
}

// manifestResponse carries the real per-file content listing from the nail
// package manifest. Omitted entirely for non-nail assets (the frontend
// then falls back to the standardized structure description).
type manifestResponse struct {
	Files []assetFileResponse `json:"files"`
}

type assetFileResponse struct {
	Path   string `json:"path"`
	Bytes  int64  `json:"bytes"`
	SHA256 string `json:"sha256"`
	Mode   string `json:"mode,omitempty"`
	Role   string `json:"role,omitempty"`
}

func assetDetailDTO(d AssetDetail) assetDetailResponse {
	tags := d.Tags
	if tags == nil {
		tags = []string{}
	}
	resp := assetDetailResponse{
		AssetRef: d.AssetRef, Title: d.Title, Summary: d.Summary, Category: d.Category,
		Tags: tags, Positioning: d.Positioning, SourceSkillID: d.SourceSkillID,
		GrantedAt: d.GrantedAt, UpdatedAt: d.UpdatedAt,
	}
	if len(d.Files) > 0 {
		files := make([]assetFileResponse, 0, len(d.Files))
		for _, f := range d.Files {
			files = append(files, assetFileResponse{
				Path: f.Path, Bytes: f.Bytes, SHA256: f.SHA256, Mode: f.Mode, Role: f.Role,
			})
		}
		resp.Manifest = &manifestResponse{Files: files}
	}
	return resp
}

type assetizeRequest struct {
	AccountID     string   `json:"account_id"`
	AssetRef      string   `json:"asset_ref"`
	SourceSkillID string   `json:"source_skill_id"`
	Title         string   `json:"title"`
	Summary       string   `json:"summary"`
	Category      string   `json:"category"`
	Tags          []string `json:"tags"`
	Positioning   string   `json:"positioning"`
}

func (h Handler) assetize(w http.ResponseWriter, r *http.Request) {
	var req assetizeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	detail, err := h.service.Assetize(r.Context(), AssetDetail{
		AccountID: req.AccountID, AssetRef: req.AssetRef, SourceSkillID: req.SourceSkillID,
		Title: req.Title, Summary: req.Summary, Category: req.Category,
		Tags: req.Tags, Positioning: req.Positioning,
	}, time.Time{})
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, assetDetailDTO(detail))
}

func (h Handler) assetDetail(w http.ResponseWriter, r *http.Request) {
	detail, err := h.service.AssetDetailFor(r.Context(),
		r.URL.Query().Get("account_id"), r.URL.Query().Get("asset_ref"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, assetDetailDTO(detail))
}

// removeAsset soft-removes an owner's library entry (entitlement-0003
// §决策2). account_id + asset_ref ride the query (gateway forces account_id
// to the JWT subject, asset_ref via query avoids object-key '/' path
// splitting — same shape as GET /internal/assets). 204 on success (incl.
// idempotent re-remove); the grant row + asset_details are retained.
func (h Handler) removeAsset(w http.ResponseWriter, r *http.Request) {
	if err := h.service.RemoveFromLibrary(r.Context(),
		r.URL.Query().Get("account_id"), r.URL.Query().Get("asset_ref")); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h Handler) listEntitlements(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("account_id")
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		writeError(w, ErrValidation)
		return
	}
	ents, err := h.service.ListEntitlements(r.Context(), accountID, cursor, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	page := httpapi.NewPage(ents, limit, func(e Entitlement) (time.Time, string) {
		return e.GrantedAt, e.ID
	})
	items := make([]libraryEntitlement, 0, len(page.Items))
	for _, ent := range page.Items {
		item := libraryEntitlement{AssetRef: ent.Ref, GrantedAt: ent.GrantedAt}
		if ent.Detail != nil {
			item.Title = ent.Detail.Title
			item.Summary = ent.Detail.Summary
			item.Category = ent.Detail.Category
			item.Tags = ent.Detail.Tags
			item.Positioning = ent.Detail.Positioning
			item.SourceSkillID = ent.Detail.SourceSkillID
		}
		items = append(items, item)
	}
	httpapi.JSON(w, http.StatusOK, httpapi.Page[libraryEntitlement]{Items: items, Cursor: page.Cursor})
}

type accessLogItem struct {
	AssetRef string    `json:"asset_ref"`
	IssuedAt time.Time `json:"issued_at"`
}

func (h Handler) listAccessLog(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("account_id")
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		writeError(w, ErrValidation)
		return
	}
	log, err := h.service.ListAccessLog(r.Context(), accountID, cursor, limit)
	if err != nil {
		writeError(w, err)
		return
	}
	page := httpapi.NewPage(log, limit, func(e AccessLogEntry) (time.Time, string) {
		return e.IssuedAt, e.ID
	})
	items := make([]accessLogItem, 0, len(page.Items))
	for _, entry := range page.Items {
		items = append(items, accessLogItem{AssetRef: entry.AssetRef, IssuedAt: entry.IssuedAt})
	}
	httpapi.JSON(w, http.StatusOK, httpapi.Page[accessLogItem]{Items: items, Cursor: page.Cursor})
}

type opsReSignRequest struct {
	AccountID string `json:"account_id"`
	Note      string `json:"note"`
}

// opsReSignURL re-runs the buyer entitlement predicate (never bypasses
// authorization, api_spec §9.2) and audits the operator action.
func (h Handler) opsReSignURL(w http.ResponseWriter, r *http.Request) {
	var req opsReSignRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, ErrValidation)
		return
	}
	assetRef := r.PathValue("asset_ref")
	if strings.TrimSpace(req.AccountID) == "" || strings.TrimSpace(req.Note) == "" {
		writeError(w, ErrValidation)
		return
	}
	h.logger.InfoContext(r.Context(), "ops re-sign-url",
		slog.Bool("audit", true),
		slog.String("asset_ref", assetRef),
		slog.String("account_id", req.AccountID),
		slog.String("note", req.Note))
	signed, err := h.service.Download(r.Context(), req.AccountID, assetRef)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, downloadResponse{SignedURL: signed.URL, ExpiresAt: signed.ExpiresAt})
}

func (h Handler) opsOutbox(w http.ResponseWriter, r *http.Request) {
	if h.outbox == nil {
		httpapi.Error(w, http.StatusInternalServerError, "InternalError", "outbox stats unavailable")
		return
	}
	unsent, oldest, err := h.outbox.Stats(r.Context())
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "InternalError", "outbox stats failed")
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"service":                   string(config.ServiceEntitlement),
		"unsent_count":              unsent,
		"oldest_unsent_age_seconds": int64(oldest.Seconds()),
	})
}

func accountIDFromHeader(w http.ResponseWriter, r *http.Request) (string, bool) {
	accountID := strings.TrimSpace(r.Header.Get("X-Account-Id"))
	if accountID == "" {
		httpapi.Error(w, http.StatusUnauthorized, httpapi.CodeAuthFailed, "missing account identity")
		return "", false
	}
	return accountID, true
}

func entitlementDTO(ent Entitlement) entitlementResponse {
	return entitlementResponse{
		ID:        ent.ID,
		AccountID: ent.AccountID,
		Kind:      ent.Kind,
		Ref:       ent.Ref,
		Status:    ent.Status,
		GrantedAt: ent.GrantedAt,
	}
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrValidation):
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "request validation failed")
	case errors.Is(err, ErrDownloadPending):
		w.Header().Set("Retry-After", strconv.Itoa(int(DownloadPendingRetryAfter.Seconds())))
		httpapi.ErrorCode(w, httpapi.CodeDownloadPending, "asset entitlement grant is pending")
	case errors.Is(err, ErrAssetNotEntitled):
		httpapi.ErrorCode(w, httpapi.CodeAssetNotEntitled, "asset entitlement is required")
	case errors.Is(err, ErrAssetGone):
		httpapi.ErrorCode(w, httpapi.CodeAssetGone, "asset blob is no longer available")
	case errors.Is(err, ErrObjectStoreUnavailable):
		httpapi.ErrorCode(w, httpapi.CodeObjectStoreUnavail, "object store is unavailable")
	default:
		httpapi.Error(w, http.StatusInternalServerError, "InternalError", "internal error")
	}
}
