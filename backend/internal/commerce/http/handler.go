// Package http exposes the Commerce BC endpoints (api_spec §2 + §9 ops
// reads) over net/http ServeMux.
package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/windborne/backend/internal/commerce/domain"
	"github.com/windborne/backend/internal/commerce/repository"
	"github.com/windborne/backend/internal/commerce/usecase"
	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/idem"
)

// IdemStore is the Idempotency-Key dedup floor (shared idem.Store on
// Postgres; in-memory fake in tests). Forget releases a claimed key when
// the execution failed so the client may retry with the same key.
type IdemStore interface {
	Begin(ctx context.Context, key, endpoint, accountID, requestHash string) (replay bool, response []byte, err error)
	Complete(ctx context.Context, key string, response any) error
	Forget(ctx context.Context, key string) error
}

// OutboxStats feeds GET /internal/ops/outbox.
type OutboxStats func(ctx context.Context) (unsent int64, oldestAge time.Duration, err error)

type Handler struct {
	service     *usecase.Service
	idem        IdemStore
	outboxStats OutboxStats
	onReplay    func(endpoint string)
}

func New(service *usecase.Service, idemStore IdemStore, outboxStats OutboxStats, onReplay func(string)) *Handler {
	return &Handler{service: service, idem: idemStore, outboxStats: outboxStats, onReplay: onReplay}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("GET /v1/products/{id}", h.getProduct)
	mux.HandleFunc("POST /v1/orders", h.createOrder)
	mux.HandleFunc("GET /v1/orders/{order_no}", h.getOrder)
	mux.HandleFunc("POST /internal/orders/{order_no}/mark-paid", h.markPaid)
	mux.HandleFunc("GET /internal/orders/by-asset", h.orderByAsset)
	mux.HandleFunc("GET /internal/orders", h.listOrders)
	mux.HandleFunc("GET /internal/ops/orders", h.opsOrders)
	mux.HandleFunc("GET /internal/ops/outbox", h.opsOutbox)
}

func (h *Handler) getProduct(w http.ResponseWriter, r *http.Request) {
	product, err := h.service.Product(r.Context(), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, product)
}

func (h *Handler) createOrder(w http.ResponseWriter, r *http.Request) {
	accountID := strings.TrimSpace(r.Header.Get("X-Account-Id"))
	if accountID == "" {
		httpapi.ErrorCode(w, httpapi.CodeAuthFailed, "missing account identity")
		return
	}
	key := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if key == "" {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "Idempotency-Key header is required")
		return
	}
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "unreadable request body")
		return
	}
	var req struct {
		ProductID string `json:"product_id"`
		Provider  string `json:"provider"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "request body is not valid JSON")
		return
	}
	if req.ProductID == "" || !domain.ValidProvider(req.Provider) {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "product_id and provider in {wechat_vmq, usdt_btcpay, usdt_bsc} are required")
		return
	}

	requestHash := idem.HashRequest(append([]byte(accountID+"\x00"), raw...))
	replay, saved, err := h.idem.Begin(r.Context(), key, "/v1/orders", accountID, requestHash)
	if errors.Is(err, idem.ErrKeyConflict) {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "Idempotency-Key was reused with a different request")
		return
	}
	if err != nil {
		writeError(w, err)
		return
	}
	if replay {
		if saved == nil {
			httpapi.ErrorCode(w, httpapi.CodeValidationError, "request with this Idempotency-Key is still in flight")
			return
		}
		if h.onReplay != nil {
			h.onReplay("/v1/orders")
		}
		writeRawJSON(w, http.StatusCreated, saved)
		return
	}

	order, err := h.service.CreateOrder(r.Context(), usecase.CreateOrderInput{
		AccountID: accountID,
		ProductID: req.ProductID,
		Provider:  req.Provider,
	})
	if err != nil {
		// Release the key so the client can retry the same order intent.
		_ = h.idem.Forget(r.Context(), key)
		writeError(w, err)
		return
	}
	_ = h.idem.Complete(r.Context(), key, order)
	httpapi.JSON(w, http.StatusCreated, order)
}

func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {
	accountID := strings.TrimSpace(r.Header.Get("X-Account-Id"))
	if accountID == "" {
		httpapi.ErrorCode(w, httpapi.CodeAuthFailed, "missing account identity")
		return
	}
	order, err := h.service.Order(r.Context(), accountID, r.PathValue("order_no"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, order)
}

func (h *Handler) markPaid(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PaidAmount string `json:"paid_amount"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req) // body optional, paid_amount audit-only
	}
	order, err := h.service.MarkPaid(r.Context(), r.PathValue("order_no"), req.PaidAmount)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, order)
}

func (h *Handler) orderByAsset(w http.ResponseWriter, r *http.Request) {
	order, err := h.service.PaidOrderByAsset(
		r.Context(),
		r.URL.Query().Get("account_id"),
		r.URL.Query().Get("asset_ref"),
	)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, order)
}

type orderListItem struct {
	OrderNo string    `json:"order_no"`
	Kind    string    `json:"kind"`
	Status  string    `json:"status"`
	Amount  string    `json:"amount"`
	At      time.Time `json:"at"`
}

func (h *Handler) listOrders(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("account_id")
	if accountID == "" {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "account_id is required")
		return
	}
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, err.Error())
		return
	}
	orders, err := h.service.ListOrders(r.Context(), repository.ListQuery{
		AccountID: accountID, Cursor: cursor, Limit: limit,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]orderListItem, 0, len(orders))
	for _, order := range orders {
		items = append(items, orderListItem{
			OrderNo: order.OrderNo, Kind: order.Kind, Status: order.Status,
			Amount: order.Amount, At: order.CreatedAt,
		})
	}
	page := httpapi.NewPage(items, limit, func(item orderListItem) (time.Time, string) {
		return item.At, item.OrderNo
	})
	httpapi.JSON(w, http.StatusOK, page)
}

type opsOrderItem struct {
	OrderNo   string `json:"order_no"`
	AccountID string `json:"account_id"`
	Kind      string `json:"kind"`
	Status    string `json:"status"`
	Amount    string `json:"amount"`
	IntentID  string `json:"intent_id,omitempty"`
	At        time.Time `json:"at"`
}

func (h *Handler) opsOrders(w http.ResponseWriter, r *http.Request) {
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, err.Error())
		return
	}
	orders, err := h.service.ListOrders(r.Context(), repository.ListQuery{
		Status: r.URL.Query().Get("status"), Cursor: cursor, Limit: limit,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]opsOrderItem, 0, len(orders))
	for _, order := range orders {
		items = append(items, opsOrderItem{
			OrderNo: order.OrderNo, AccountID: order.AccountID, Kind: order.Kind,
			Status: order.Status, Amount: order.Amount, IntentID: order.IntentID,
			At: order.CreatedAt,
		})
	}
	page := httpapi.NewPage(items, limit, func(item opsOrderItem) (time.Time, string) {
		return item.At, item.OrderNo
	})
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *Handler) opsOutbox(w http.ResponseWriter, r *http.Request) {
	if h.outboxStats == nil {
		httpapi.ErrorCode(w, httpapi.CodeErrNotFound, "outbox stats unavailable")
		return
	}
	unsent, oldest, err := h.outboxStats(r.Context())
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"service":                    "commerce",
		"unsent_count":               unsent,
		"oldest_unsent_age_seconds":  int64(oldest.Seconds()),
	})
}

func writeRawJSON(w http.ResponseWriter, status int, raw []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrValidation):
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "request validation failed")
	case errors.Is(err, domain.ErrProductDelisted):
		httpapi.ErrorCode(w, httpapi.CodeProductDelisted, "product is not purchasable")
	case errors.Is(err, domain.ErrProviderUnavailable):
		httpapi.ErrorCode(w, httpapi.CodeProviderUnavailable, "payment provider unavailable, please retry")
	case errors.Is(err, domain.ErrNotFound):
		httpapi.ErrorCode(w, httpapi.CodeErrNotFound, "resource not found")
	default:
		httpapi.Error(w, http.StatusInternalServerError, "InternalError", "internal error")
	}
}
