// Package http exposes the Payment BC endpoints: /internal/intents,
// the two provider webhooks, payout P1, and the §9 ops surface.
package http

import (
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/payment/provider"
	"github.com/windborne/backend/internal/payment/usecase"
	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/idem"
)

// IdemStore is the Idempotency-Key dedup floor (see repository.PGIdem).
type IdemStore interface {
	Begin(ctx context.Context, key, endpoint, accountID, requestHash string) (replay bool, response []byte, err error)
	Complete(ctx context.Context, key string, response any) error
	Forget(ctx context.Context, key string) error
}

// OutboxStats feeds GET /internal/ops/outbox.
type OutboxStats func(ctx context.Context) (unsent int64, oldestAge time.Duration, err error)

type Handler struct {
	service             *usecase.Service
	idem                IdemStore
	outboxStats         OutboxStats
	logger              *slog.Logger
	vmqKey              string
	btcpayWebhookSecret string
	wechatVerifier      *provider.WechatVerifier // nil = official rail not configured
	onReplay            func(endpoint string)
}

func New(service *usecase.Service, idemStore IdemStore, outboxStats OutboxStats, logger *slog.Logger, vmqKey, btcpayWebhookSecret string, wechatVerifier *provider.WechatVerifier, onReplay func(string)) *Handler {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handler{
		service: service, idem: idemStore, outboxStats: outboxStats, logger: logger,
		vmqKey: vmqKey, btcpayWebhookSecret: btcpayWebhookSecret,
		wechatVerifier: wechatVerifier, onReplay: onReplay,
	}
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /internal/intents", h.createIntent)
	mux.HandleFunc("GET /internal/intents/{intent_id}", h.getIntent)
	mux.HandleFunc("GET /webhooks/wechat", h.wechatWebhook)
	mux.HandleFunc("POST /webhooks/wechatpay", h.wechatpayWebhook)
	mux.HandleFunc("POST /webhooks/usdt", h.usdtWebhook)
	mux.HandleFunc("POST /v1/payout", h.createPayout)
	mux.HandleFunc("GET /v1/payout/{payout_no}", h.getPayout)
	mux.HandleFunc("POST /internal/payout/{payout_no}/confirm", h.confirmPayout)

	mux.HandleFunc("GET /internal/ops/quarantine", h.opsQuarantine)
	mux.HandleFunc("GET /internal/ops/intents/{intent_id}", h.opsIntent)
	mux.HandleFunc("GET /internal/ops/payouts", h.opsPayouts)
	mux.HandleFunc("POST /internal/ops/intents/{intent_id}/mark-reviewed", h.opsMarkReviewed)
	mux.HandleFunc("POST /internal/ops/payouts/{payout_no}/freeze", h.opsFreezePayout)
	mux.HandleFunc("POST /internal/ops/payouts/{payout_no}/mark-failed", h.opsFailPayout)
	mux.HandleFunc("GET /internal/ops/outbox", h.opsOutbox)
}

// --- intents ---

type intentResponse struct {
	IntentID    string          `json:"intent_id"`
	ProviderRef string          `json:"provider_ref"`
	PayInfo     *domain.PayInfo `json:"pay_info,omitempty"`
	ExpiresAt   time.Time       `json:"expires_at"`
	State       string          `json:"state"`
}

func toIntentResponse(intent domain.PaymentIntent) intentResponse {
	return intentResponse{
		IntentID:    intent.IntentID,
		ProviderRef: intent.ProviderRef,
		PayInfo:     intent.PayInfo,
		ExpiresAt:   intent.ExpiresAt,
		State:       intent.State,
	}
}

func (h *Handler) createIntent(w http.ResponseWriter, r *http.Request) {
	var req struct {
		OrderNo        string `json:"order_no"`
		ExpectedAmount string `json:"expected_amount"`
		Provider       string `json:"provider"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, domain.ErrValidation)
		return
	}
	intent, err := h.service.CreateIntent(r.Context(), usecase.CreateIntentInput{
		OrderNo:        req.OrderNo,
		ExpectedAmount: req.ExpectedAmount,
		Provider:       req.Provider,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusCreated, toIntentResponse(intent))
}

func (h *Handler) getIntent(w http.ResponseWriter, r *http.Request) {
	intent, err := h.service.Intent(r.Context(), r.PathValue("intent_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"intent_id":       intent.IntentID,
		"order_no":        intent.OrderNo,
		"provider":        intent.Provider,
		"provider_ref":    intent.ProviderRef,
		"state":           intent.State,
		"expected_amount": intent.ExpectedAmount,
		"paid_amount":     intent.PaidAmount,
		"mismatch_kind":   intent.MismatchKind,
		"expires_at":      intent.ExpiresAt,
	})
}

// --- webhooks ---

// wechatWebhook is the V免签 notify (GET, X3). The signature is computed
// over the raw query literals, never re-formatted values (P2):
// md5(payId + param + type + price + reallyPrice + key).
func (h *Handler) wechatWebhook(w http.ResponseWriter, r *http.Request) {
	rawQuery := r.URL.RawQuery
	payID := rawQueryValue(rawQuery, "payId")
	param := rawQueryValue(rawQuery, "param")
	payType := rawQueryValue(rawQuery, "type")
	price := rawQueryValue(rawQuery, "price")
	reallyPrice := rawQueryValue(rawQuery, "reallyPrice")
	sign := r.URL.Query().Get("sign")

	if payID == "" || reallyPrice == "" || !validVMQSignature(payID, param, payType, price, reallyPrice, h.vmqKey, sign) {
		h.service.Metrics().WebhookSigInvalid(domain.ProviderWechatVMQ)
		writeLiteral(w, "fail")
		return
	}
	rawHash := sha256Hex([]byte(rawQuery))
	outcome, err := h.service.SettleWechat(r.Context(), payID, reallyPrice, rawHash)
	if err != nil {
		// payId is ours; an unknown ref is incident-grade (§1.5).
		h.logger.ErrorContext(r.Context(), "wechat notify did not settle",
			slog.String("pay_id", payID), slog.String("error", err.Error()))
		writeLiteral(w, "fail")
		return
	}
	switch outcome {
	case domain.OutcomeSettled, domain.OutcomeSettledNoop:
		// HTTP 200 + body exactly lowercase "success" (X4).
		writeLiteral(w, "success")
	default:
		writeLiteral(w, "fail")
	}
}

// wechatpayWebhook is the official 微信支付 APIv3 notify (POST JSON):
// verify Wechatpay-* signature headers against the 微信支付公钥, decrypt
// the AES-256-GCM resource with the APIv3 key, then converge on the same
// settle-once point as the VMQ notify. Success ack = 200 {"code":"SUCCESS"};
// any 4xx/5xx makes 微信支付 retry the notify.
func (h *Handler) wechatpayWebhook(w http.ResponseWriter, r *http.Request) {
	if h.wechatVerifier == nil {
		httpapi.ErrorCode(w, httpapi.CodeErrNotFound, "official wechatpay rail is not configured")
		return
	}
	raw, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		writeWechatAck(w, http.StatusBadRequest, "FAIL", "unreadable body")
		return
	}
	notify, err := h.wechatVerifier.VerifyNotify(provider.WechatNotifyHeaders{
		Serial:    r.Header.Get("Wechatpay-Serial"),
		Timestamp: r.Header.Get("Wechatpay-Timestamp"),
		Nonce:     r.Header.Get("Wechatpay-Nonce"),
		Signature: r.Header.Get("Wechatpay-Signature"),
	}, raw)
	if err != nil {
		h.service.Metrics().WebhookSigInvalid(domain.ProviderWechatVMQ)
		writeWechatAck(w, http.StatusUnauthorized, "FAIL", "signature verification failed")
		return
	}
	if notify.EventType != "TRANSACTION.SUCCESS" || notify.Transaction.TradeState != "SUCCESS" {
		// Other event families (refunds etc.) are acked and ignored in v0.2.
		writeWechatAck(w, http.StatusOK, "SUCCESS", "")
		return
	}
	paid := provider.CentsToCNY(notify.Transaction.Amount.Total)
	rawHash := sha256Hex(raw)
	if _, err := h.service.SettleWechat(r.Context(), notify.Transaction.OutTradeNo, paid, rawHash); err != nil {
		// out_trade_no is ours; an unknown ref is incident-grade (§1.5).
		h.logger.ErrorContext(r.Context(), "wechatpay notify did not settle",
			slog.String("out_trade_no", notify.Transaction.OutTradeNo), slog.String("error", err.Error()))
		writeWechatAck(w, http.StatusInternalServerError, "FAIL", "settle failed")
		return
	}
	// Settled, noop replay and quarantine are all recorded states: ack so
	// 微信支付 stops retrying (the poller remains the floor).
	writeWechatAck(w, http.StatusOK, "SUCCESS", "")
}

// usdtWebhook is the BTCPay webhook: HMAC-SHA256 over the raw body
// (header BTCPay-Sig, value "sha256=<hex>"); verify before unmarshal.
func (h *Handler) usdtWebhook(w http.ResponseWriter, r *http.Request) {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		writeError(w, domain.ErrValidation)
		return
	}
	if !validBTCPaySignature(raw, h.btcpayWebhookSecret, r.Header.Get("BTCPay-Sig")) {
		h.service.Metrics().WebhookSigInvalid(domain.ProviderUSDTBTCPay)
		httpapi.Error(w, http.StatusBadRequest, "SignatureInvalid", "webhook signature is invalid")
		return
	}
	var evt struct {
		Type            string `json:"type"`
		InvoiceID       string `json:"invoiceId"`
		AfterExpiration bool   `json:"afterExpiration"`
		PartiallyPaid   bool   `json:"partiallyPaid"`
		ManuallyMarked  bool   `json:"manuallyMarked"`
	}
	if err := json.Unmarshal(raw, &evt); err != nil {
		writeError(w, domain.ErrValidation)
		return
	}
	err = h.service.HandleBTCPayEvent(r.Context(), usecase.BTCPayEvent{
		Type:            evt.Type,
		InvoiceID:       evt.InvoiceID,
		AfterExpiration: evt.AfterExpiration,
		PartiallyPaid:   evt.PartiallyPaid,
		ManuallyMarked:  evt.ManuallyMarked,
	}, sha256Hex(raw))
	if err != nil && !errors.Is(err, domain.ErrNotFound) {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusOK)
}

// --- payout P1 ---

func (h *Handler) createPayout(w http.ResponseWriter, r *http.Request) {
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
		PayoutNo  string `json:"payout_no"`
		ToAddress string `json:"to_address"`
		Amount    string `json:"amount"`
	}
	if err := json.Unmarshal(raw, &req); err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "request body is not valid JSON")
		return
	}

	requestHash := idem.HashRequest(append([]byte(accountID+"\x00"), raw...))
	replay, saved, err := h.idem.Begin(r.Context(), key, "/v1/payout", accountID, requestHash)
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
			h.onReplay("/v1/payout")
		}
		writeRawJSON(w, http.StatusAccepted, saved)
		return
	}

	payout, _, err := h.service.CreatePayout(r.Context(), usecase.CreatePayoutInput{
		AccountID: accountID,
		PayoutNo:  req.PayoutNo,
		ToAddress: req.ToAddress,
		Amount:    req.Amount,
	})
	if err != nil {
		_ = h.idem.Forget(r.Context(), key)
		writeError(w, err)
		return
	}
	_ = h.idem.Complete(r.Context(), key, payout)
	httpapi.JSON(w, http.StatusAccepted, payout)
}

func (h *Handler) getPayout(w http.ResponseWriter, r *http.Request) {
	accountID := strings.TrimSpace(r.Header.Get("X-Account-Id"))
	if accountID == "" {
		httpapi.ErrorCode(w, httpapi.CodeAuthFailed, "missing account identity")
		return
	}
	payout, err := h.service.PayoutFor(r.Context(), accountID, r.PathValue("payout_no"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, payout)
}

func (h *Handler) confirmPayout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Confirmations int `json:"confirmations"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	payout, err := h.service.ConfirmPayout(r.Context(), r.PathValue("payout_no"), req.Confirmations)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{"state": payout.State})
}

// --- ops (§9) ---

type quarantineItem struct {
	IntentID     string    `json:"intent_id"`
	OrderNo      string    `json:"order_no"`
	Provider     string    `json:"provider"`
	Expected     string    `json:"expected"`
	Paid         string    `json:"paid"`
	MismatchKind string    `json:"mismatch_kind"`
	CreatedAt    time.Time `json:"created_at"`
}

func (h *Handler) opsQuarantine(w http.ResponseWriter, r *http.Request) {
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, err.Error())
		return
	}
	intents, err := h.service.ListQuarantine(r.Context(), usecase.ListQuery{Cursor: cursor, Limit: limit})
	if err != nil {
		writeError(w, err)
		return
	}
	items := make([]quarantineItem, 0, len(intents))
	for _, intent := range intents {
		items = append(items, quarantineItem{
			IntentID: intent.IntentID, OrderNo: intent.OrderNo, Provider: intent.Provider,
			Expected: intent.ExpectedAmount, Paid: intent.PaidAmount,
			MismatchKind: intent.MismatchKind, CreatedAt: intent.CreatedAt,
		})
	}
	page := httpapi.NewPage(items, limit, func(item quarantineItem) (time.Time, string) {
		return item.CreatedAt, item.IntentID
	})
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *Handler) opsIntent(w http.ResponseWriter, r *http.Request) {
	intentID := r.PathValue("intent_id")
	intent, err := h.service.Intent(r.Context(), intentID)
	if err != nil {
		writeError(w, err)
		return
	}
	lock, err := h.service.IntentLock(r.Context(), intentID)
	if err != nil {
		writeError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"intent_id":        intent.IntentID,
		"order_no":         intent.OrderNo,
		"provider":         intent.Provider,
		"state":            intent.State,
		"provider_ref":     intent.ProviderRef,
		"expected_amount":  intent.ExpectedAmount,
		"paid_amount":      intent.PaidAmount,
		"mismatch_kind":    intent.MismatchKind,
		"amount_lock":      lock,
		"webhook_attempts": intent.WebhookAttempts,
		"raw_event_hash":   intent.RawEventHash,
		"reviewed_at":      intent.ReviewedAt,
		"expires_at":       intent.ExpiresAt,
	})
}

func (h *Handler) opsPayouts(w http.ResponseWriter, r *http.Request) {
	cursor, limit, err := httpapi.ParsePage(r)
	if err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, err.Error())
		return
	}
	payouts, err := h.service.ListPayouts(r.Context(), usecase.ListQuery{
		State: r.URL.Query().Get("state"), Cursor: cursor, Limit: limit,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	page := httpapi.NewPage(payouts, limit, func(po domain.Payout) (time.Time, string) {
		return po.CreatedAt, po.PayoutNo
	})
	httpapi.JSON(w, http.StatusOK, page)
}

func (h *Handler) opsMarkReviewed(w http.ResponseWriter, r *http.Request) {
	note, ok := h.requireNote(w, r, "mark-reviewed")
	if !ok {
		return
	}
	intent, err := h.service.MarkReviewed(r.Context(), r.PathValue("intent_id"))
	if err != nil {
		writeError(w, err)
		return
	}
	h.audit(r, "intent_mark_reviewed", intent.IntentID, note)
	httpapi.JSON(w, http.StatusOK, map[string]any{"state": intent.State, "reviewed": true})
}

func (h *Handler) opsFreezePayout(w http.ResponseWriter, r *http.Request) {
	note, ok := h.requireNote(w, r, "freeze")
	if !ok {
		return
	}
	payout, err := h.service.FreezePayout(r.Context(), r.PathValue("payout_no"))
	if err != nil {
		writeError(w, err)
		return
	}
	h.audit(r, "payout_freeze", payout.PayoutNo, note)
	httpapi.JSON(w, http.StatusOK, map[string]any{"state": payout.State})
}

func (h *Handler) opsFailPayout(w http.ResponseWriter, r *http.Request) {
	note, ok := h.requireNote(w, r, "mark-failed")
	if !ok {
		return
	}
	payout, err := h.service.FailPayout(r.Context(), r.PathValue("payout_no"), "broadcast_failed")
	if err != nil {
		writeError(w, err)
		return
	}
	h.audit(r, "payout_mark_failed", payout.PayoutNo, note)
	httpapi.JSON(w, http.StatusOK, map[string]any{"state": payout.State})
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
		"service":                   "payment",
		"unsent_count":              unsent,
		"oldest_unsent_age_seconds": int64(oldest.Seconds()),
	})
}

// requireNote enforces the §9 rule: every ops action POST carries {note}.
func (h *Handler) requireNote(w http.ResponseWriter, r *http.Request, action string) (string, bool) {
	var req struct {
		Note string `json:"note"`
	}
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&req)
	}
	if strings.TrimSpace(req.Note) == "" {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "ops action requires a non-empty note ("+action+")")
		return "", false
	}
	return req.Note, true
}

func (h *Handler) audit(r *http.Request, action, target, note string) {
	h.logger.InfoContext(r.Context(), "operator action",
		slog.Bool("audit", true),
		slog.String("action", action),
		slog.String("target", target),
		slog.String("note", note))
}

// --- signature helpers ---

func validVMQSignature(payID, param, payType, price, reallyPrice, key, got string) bool {
	if key == "" || got == "" {
		return false
	}
	sum := md5.Sum([]byte(payID + param + payType + price + reallyPrice + key))
	expect := hex.EncodeToString(sum[:])
	return hmac.Equal([]byte(strings.ToLower(got)), []byte(expect))
}

func validBTCPaySignature(raw []byte, secret, got string) bool {
	if secret == "" || got == "" {
		return false
	}
	got = strings.TrimSpace(got)
	got = strings.TrimPrefix(got, "sha256=")
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(raw)
	expect := hex.EncodeToString(mac.Sum(nil))
	return hmac.Equal([]byte(strings.ToLower(got)), []byte(expect))
}

// rawQueryValue extracts the raw literal for key from the query string
// without URL decoding or re-formatting (P2 signature discipline).
func rawQueryValue(rawQuery, key string) string {
	for _, part := range strings.Split(rawQuery, "&") {
		name, value, ok := strings.Cut(part, "=")
		if !ok {
			value = ""
		}
		if name == key {
			return value
		}
	}
	return ""
}

func sha256Hex(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

// writeWechatAck writes the APIv3 notify acknowledgement shape
// {code, message}; non-2xx statuses make 微信支付 retry.
func writeWechatAck(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code, "message": message})
}

func writeLiteral(w http.ResponseWriter, body string) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(body))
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
	case errors.Is(err, domain.ErrNotFound):
		httpapi.ErrorCode(w, httpapi.CodeErrNotFound, "resource not found")
	case errors.Is(err, domain.ErrAmountSlotExhausted):
		httpapi.ErrorCode(w, httpapi.CodeErrAmountSlotExhaust, "no free amount slot, retry later")
	case errors.Is(err, domain.ErrProviderUnavailable):
		httpapi.ErrorCode(w, httpapi.CodeProviderUnavailable, "payment provider unavailable")
	case errors.Is(err, domain.ErrInsufficientHotWallet):
		httpapi.Error(w, http.StatusPaymentRequired, "ErrInsufficientHotWallet", "hot wallet balance insufficient")
	case errors.Is(err, domain.ErrStateConflict):
		httpapi.ErrorCode(w, httpapi.CodeErrResNotHeld, "state transition not allowed")
	default:
		httpapi.Error(w, http.StatusInternalServerError, "InternalError", "internal error")
	}
}
