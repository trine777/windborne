package admin

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/idem"
	"github.com/windborne/backend/internal/shared/internalclient"
)

const (
	maxContentChars = 4000
	maxContactChars = 200
)

var validCategories = map[string]bool{
	"general": true, "bug": true, "billing": true, "feature": true, "abuse": true,
}

var validStatuses = map[string]bool{
	"new": true, "triaged": true, "resolved": true,
}

// IdemStore is the shared Idempotency-Key dedup floor (api_spec §0).
type IdemStore interface {
	Begin(ctx context.Context, key, endpoint, accountID, requestHash string) (replay bool, response []byte, err error)
	Complete(ctx context.Context, key string, response any) error
	// Forget releases an in-flight key after the handler failed before any
	// side effect, so the client can retry with the same key (else the key is
	// poisoned for the 24h window -> all retries 409).
	Forget(ctx context.Context, key string) error
}

type Handler struct {
	cfg      config.Config
	store    FeedbackStore
	idem     IdemStore
	prom     PromQuerier
	forge    *internalclient.Client // nailforge proxy (SetForgeClient); nil = 503
	notifier FeedbackNotifier       // feedback->Discord relay (SetFeedbackNotifier); nil = dormant
	logger   *slog.Logger
	now      func() time.Time
	newID    func() string
}

func New(cfg config.Config, store FeedbackStore, idemStore IdemStore, prom PromQuerier, logger *slog.Logger) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		cfg:    cfg,
		store:  store,
		idem:   idemStore,
		prom:   prom,
		logger: logger,
		now:    time.Now,
		newID:  uuid.NewString,
	}
}

// SetFeedbackNotifier wires the dormant feedback->Discord relay. When
// unset, feedback creation simply skips the push.
func (h *Handler) SetFeedbackNotifier(n FeedbackNotifier) {
	h.notifier = n
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /v1/feedback", h.createFeedback)
	// User-side read-back (admin_console_spec §3 U1/U2): same trust model
	// as the intake endpoint -- gateway-verified X-Account-Id.
	mux.HandleFunc("GET /v1/feedback", h.listMyFeedback)
	mux.HandleFunc("GET /v1/feedback/{id}", h.getMyFeedback)
	mux.HandleFunc("GET /admin/feedback", h.listFeedback)
	mux.HandleFunc("GET /admin/feedback/{id}", h.getFeedback)
	mux.HandleFunc("POST /admin/feedback/{id}/status", h.updateFeedbackStatus)
	mux.HandleFunc("GET /admin/llm/keys", h.llmKeys)
	mux.HandleFunc("GET /admin/overview", h.overview)
	// Quality-source supply observation (forge_order_loop_spec §10.3):
	// which domains are short of ore, ranked by recurrence.
	mux.HandleFunc("GET /admin/material-requests", h.materialRequests)
}

// GuardAdmin enforces X-Admin-Token on /admin/** (admin_console_spec §2:
// a dedicated secret, deliberately distinct from INTERNAL_TOKEN).
func GuardAdmin(token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/admin/") || r.URL.Path == "/admin" {
			if token == "" || r.Header.Get("X-Admin-Token") != token {
				httpapi.ErrorCode(w, httpapi.CodeForbidden, "admin token required")
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (h *Handler) createFeedback(w http.ResponseWriter, r *http.Request) {
	accountID := strings.TrimSpace(r.Header.Get("X-Account-Id"))
	if accountID == "" {
		httpapi.ErrorCode(w, httpapi.CodeAuthFailed, "missing account identity")
		return
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "unreadable request body")
		return
	}
	var req struct {
		Category string `json:"category"`
		Content  string `json:"content"`
		Contact  string `json:"contact"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "request body is not valid JSON")
		return
	}
	req.Content = strings.TrimSpace(req.Content)
	req.Contact = strings.TrimSpace(req.Contact)
	if req.Category == "" {
		req.Category = "general"
	}
	switch {
	case req.Content == "" || len([]rune(req.Content)) > maxContentChars:
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "content must be 1..4000 characters")
		return
	case !validCategories[req.Category]:
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "category must be one of general,bug,billing,feature,abuse")
		return
	case len([]rune(req.Contact)) > maxContactChars:
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "contact must be at most 200 characters")
		return
	}

	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if key != "" {
		requestHash := idem.HashRequest(append([]byte(accountID+"\x00"), raw...))
		replay, saved, err := h.idem.Begin(r.Context(), key, "/v1/feedback", accountID, requestHash)
		if errors.Is(err, idem.ErrKeyConflict) {
			httpapi.ErrorCode(w, httpapi.CodeValidationError, "Idempotency-Key was reused with a different request")
			return
		}
		if err != nil {
			httpapi.Error(w, http.StatusInternalServerError, "InternalError", "internal error")
			return
		}
		if replay {
			if saved == nil {
				httpapi.ErrorCode(w, httpapi.CodeValidationError, "request with this Idempotency-Key is still in flight")
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write(saved)
			return
		}
	}

	fb := Feedback{
		ID:        h.newID(),
		AccountID: accountID,
		Category:  req.Category,
		Content:   req.Content,
		Contact:   req.Contact,
		Status:    "new",
		CreatedAt: h.now().UTC(),
	}
	fb.UpdatedAt = fb.CreatedAt
	if err := h.store.Insert(r.Context(), fb); err != nil {
		// Insert failed before any side effect -> release the in-flight key so
		// the client can retry the same Idempotency-Key (otherwise it's poisoned
		// for the 24h window and every retry returns 409 'still in flight',
		// losing the feedback). Mirrors commerce's Forget-on-early-failure.
		if key != "" {
			_ = h.idem.Forget(r.Context(), key)
		}
		httpapi.Error(w, http.StatusInternalServerError, "InternalError", "internal error")
		return
	}
	resp := map[string]any{
		"feedback_id": fb.ID,
		"status":      fb.Status,
		"created_at":  fb.CreatedAt,
	}
	if key != "" {
		_ = h.idem.Complete(r.Context(), key, resp)
	}
	// Best-effort out-of-band relay (e.g. Discord). Fire-and-forget so a
	// slow/failing webhook never delays or fails the submitter response;
	// the feedback is already durably persisted above.
	h.dispatchFeedbackNotify(fb)
	httpapi.JSON(w, http.StatusCreated, resp)
}

// dispatchFeedbackNotify pushes the feedback to the operator channel in
// the background. Failures are logged, never surfaced to the caller.
func (h *Handler) dispatchFeedbackNotify(fb Feedback) {
	if h.notifier == nil {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), discordTimeout+2*time.Second)
		defer cancel()
		if err := h.notifier.Notify(ctx, fb); err != nil {
			h.logger.Warn("feedback notify push failed (non-blocking)",
				slog.String("feedback_id", fb.ID),
				slog.String("error", err.Error()))
		}
	}()
}

// userFeedback is the submitter-facing projection: no account_id and no
// contact echo; admin_note surfaces as `reply` and the field is omitted
// entirely while no operator note exists yet.
type userFeedback struct {
	ID        string    `json:"id"`
	Category  string    `json:"category"`
	Content   string    `json:"content"`
	Status    string    `json:"status"`
	Reply     string    `json:"reply,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func toUserFeedback(fb Feedback) userFeedback {
	return userFeedback{
		ID:        fb.ID,
		Category:  fb.Category,
		Content:   fb.Content,
		Status:    fb.Status,
		Reply:     fb.AdminNote,
		CreatedAt: fb.CreatedAt,
		UpdatedAt: fb.UpdatedAt,
	}
}

func (h *Handler) listMyFeedback(w http.ResponseWriter, r *http.Request) {
	accountID := strings.TrimSpace(r.Header.Get("X-Account-Id"))
	if accountID == "" {
		httpapi.ErrorCode(w, httpapi.CodeAuthFailed, "missing account identity")
		return
	}
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, err.Error())
		return
	}
	items, err := h.store.ListByAccount(r.Context(), accountID, cursor, limit)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "InternalError", "internal error")
		return
	}
	page := httpapi.NewPage(items, limit, func(fb Feedback) (time.Time, string) {
		return fb.CreatedAt, fb.ID
	})
	out := httpapi.Page[userFeedback]{
		Items:  make([]userFeedback, 0, len(page.Items)),
		Cursor: page.Cursor,
	}
	for _, fb := range page.Items {
		out.Items = append(out.Items, toUserFeedback(fb))
	}
	httpapi.JSON(w, http.StatusOK, out)
}

func (h *Handler) getMyFeedback(w http.ResponseWriter, r *http.Request) {
	accountID := strings.TrimSpace(r.Header.Get("X-Account-Id"))
	if accountID == "" {
		httpapi.ErrorCode(w, httpapi.CodeAuthFailed, "missing account identity")
		return
	}
	// Foreign rows come back as ErrNotFound -> 404, indistinguishable
	// from a missing id (no existence leak).
	fb, err := h.store.GetForAccount(r.Context(), r.PathValue("id"), accountID)
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, toUserFeedback(fb))
}

func (h *Handler) listFeedback(w http.ResponseWriter, r *http.Request) {
	status := strings.TrimSpace(r.URL.Query().Get("status"))
	if status != "" && !validStatuses[status] {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "status must be one of new,triaged,resolved")
		return
	}
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, err.Error())
		return
	}
	items, err := h.store.List(r.Context(), status, cursor, limit)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "InternalError", "internal error")
		return
	}
	page := httpapi.NewPage(items, limit, func(fb Feedback) (time.Time, string) {
		return fb.CreatedAt, fb.ID
	})
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *Handler) getFeedback(w http.ResponseWriter, r *http.Request) {
	fb, err := h.store.Get(r.Context(), r.PathValue("id"))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, fb)
}

func (h *Handler) updateFeedbackStatus(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Status string `json:"status"`
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "request body is not valid JSON")
		return
	}
	if !validStatuses[req.Status] {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "status must be one of new,triaged,resolved")
		return
	}
	fb, err := h.store.UpdateStatus(r.Context(), r.PathValue("id"), req.Status, strings.TrimSpace(req.Note))
	if err != nil {
		writeStoreError(w, err)
		return
	}
	// Operator action audit line (SECURITY_DESIGN S3 precedent). The
	// note is operator-authored, not user PII.
	h.logger.Info("feedback status transition",
		slog.Bool("audit", true),
		slog.String("feedback_id", fb.ID),
		slog.String("status", fb.Status),
		slog.String("note", strings.TrimSpace(req.Note)))
	httpapi.JSON(w, http.StatusOK, fb)
}

func writeStoreError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		httpapi.ErrorCode(w, httpapi.CodeErrNotFound, "feedback not found")
	case errors.Is(err, ErrInvalidTransition):
		httpapi.ErrorCode(w, httpapi.CodeIdentityConflict, err.Error())
	default:
		httpapi.Error(w, http.StatusInternalServerError, "InternalError", "internal error")
	}
}
