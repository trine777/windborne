package app

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/windborne/backend/internal/account/domain"
	"github.com/windborne/backend/internal/shared/httpapi"
)

// Server installs the account BC endpoint surface (api_spec §1 + §9
// account rows).
type Server struct {
	auth    *AuthService
	wallets *WalletService
	store   Store
	logger  *slog.Logger
}

func NewServer(auth *AuthService, wallets *WalletService, store Store, logger *slog.Logger) *Server {
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}
	return &Server{auth: auth, wallets: wallets, store: store, logger: logger}
}

func (s *Server) Install(mux *http.ServeMux) {
	// §1.1 identity
	mux.HandleFunc("POST /v1/auth/register", s.register)
	mux.HandleFunc("POST /v1/auth/email/verification/start", s.emailVerificationStart)
	mux.HandleFunc("POST /v1/auth/login/password", s.loginPassword)
	mux.HandleFunc("POST /v1/auth/login/wallet/challenge", s.walletChallenge)
	mux.HandleFunc("POST /v1/auth/login/wallet/verify", s.walletVerify)
	mux.HandleFunc("POST /v1/auth/refresh", s.refresh)
	mux.HandleFunc("POST /v1/auth/logout", s.logout)
	mux.HandleFunc("POST /v1/auth/password/change", s.changePassword)
	mux.HandleFunc("POST /v1/auth/password/reset", s.passwordReset)
	mux.HandleFunc("POST /v1/auth/password/forgot", s.passwordForgot)
	mux.HandleFunc("GET /internal/profile", s.profile)
	// §7.2 linkIdentity downstream (gateway BFF POST /me/profile/identities)
	mux.HandleFunc("POST /v1/profile/identities", s.bindIdentity)

	// §1.2 wallet. Settlement mutations are internal-only: the shared
	// service guard requires X-Internal-Token for every path below.
	mux.HandleFunc("POST /internal/wallet/reserve", s.reservePaid)
	mux.HandleFunc("POST /internal/wallet/reserve-free", s.reserveFree)
	mux.HandleFunc("POST /internal/wallet/commit", s.commitPaid)
	mux.HandleFunc("POST /internal/wallet/commit-free", s.commitFree)
	mux.HandleFunc("POST /internal/wallet/release", s.releasePaid)
	mux.HandleFunc("POST /internal/wallet/release-free", s.releaseFree)
	mux.HandleFunc("POST /internal/wallet/credit", s.credit)
	mux.HandleFunc("GET /v1/wallet/balance", s.balance)
	mux.HandleFunc("GET /internal/ledger", s.ledger)

	// §9 operator surface (account rows)
	mux.HandleFunc("GET /internal/ops/wallet/{account_id}", s.opsWallet)
	mux.HandleFunc("POST /internal/ops/reservations/{reservation_id}/force-release", s.opsForceRelease)
	mux.HandleFunc("POST /internal/ops/accounts/{id}/suspend", s.opsSuspend)
	mux.HandleFunc("POST /internal/ops/accounts/{id}/unsuspend", s.opsUnsuspend)
	mux.HandleFunc("POST /internal/ops/accounts/{id}/reset-credential", s.opsResetCredential)
	mux.HandleFunc("GET /internal/ops/outbox", s.opsOutbox)
}

// ---- request bodies ----

type registerRequest struct {
	Provider              string          `json:"provider"`
	ProviderUID           string          `json:"provider_uid"`
	Credential            json.RawMessage `json:"credential"`
	EmailVerificationCode string          `json:"email_verification_code"`
}

type emailVerificationStartRequest struct {
	Email string `json:"email"`
}

type loginPasswordRequest struct {
	ProviderUID string `json:"provider_uid"`
	Password    string `json:"password"`
}

type walletChallengeRequest struct {
	Address string `json:"address"`
	Chain   string `json:"chain"`
}

type walletVerifyRequest struct {
	Address   string `json:"address"`
	Chain     string `json:"chain"`
	Nonce     string `json:"nonce"`
	Signature string `json:"signature"`
}

type bindIdentityRequest struct {
	Provider  string `json:"provider"`
	Address   string `json:"address"`
	Chain     string `json:"chain"`
	Nonce     string `json:"nonce"`
	Signature string `json:"signature"`
}

type refreshRequest struct {
	Refresh string `json:"refresh"`
}

type passwordChangeRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

type passwordResetRequest struct {
	OneTimeToken string `json:"one_time_token"`
	NewPassword  string `json:"new_password"`
}

type passwordForgotRequest struct {
	ProviderUID string `json:"provider_uid"`
}

type reservePaidRequest struct {
	AccountID string `json:"account_id"`
	Amount    int64  `json:"amount"`
	RefNo     string `json:"ref_no"`
}

type reserveFreeRequest struct {
	AccountID string `json:"account_id"`
	RefNo     string `json:"ref_no"`
}

type reservationIDRequest struct {
	ReservationID string `json:"reservation_id"`
}

type creditRequest struct {
	AccountID string `json:"account_id"`
	Amount    int64  `json:"amount"`
	RefNo     string `json:"ref_no"`
}

type noteRequest struct {
	Note string `json:"note"`
}

// ---- identity handlers ----

func (s *Server) register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	password, _ := passwordFromCredential(req.Credential)
	account, pair, err := s.auth.Register(r.Context(), req.Provider, req.ProviderUID, password, req.EmailVerificationCode)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusCreated, map[string]any{
		"account_id": account.ID,
		"jwt":        pair.JWT,
		"refresh":    pair.Refresh,
	})
}

func (s *Server) emailVerificationStart(w http.ResponseWriter, r *http.Request) {
	var req emailVerificationStartRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, err := s.auth.RequestEmailVerification(r.Context(), req.Email, requestIP(r))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"masked_email": res.MaskedEmail,
		"expires_in":   res.ExpiresIn,
		"resend_after": res.ResendAfter,
	})
}

func (s *Server) loginPassword(w http.ResponseWriter, r *http.Request) {
	var req loginPasswordRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	pair, err := s.auth.LoginPassword(r.Context(), req.ProviderUID, req.Password)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, tokenResponse(pair))
}

func (s *Server) walletChallenge(w http.ResponseWriter, r *http.Request) {
	var req walletChallengeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	nonce, message, expiresAt, err := s.auth.WalletChallenge(r.Context(), req.Address, req.Chain)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"nonce":      nonce,
		"message":    message,
		"expires_at": expiresAt.UTC(),
	})
}

func (s *Server) walletVerify(w http.ResponseWriter, r *http.Request) {
	var req walletVerifyRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	pair, err := s.auth.WalletVerify(r.Context(), req.Address, req.Chain, req.Nonce, req.Signature)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, tokenResponse(pair))
}

func (s *Server) refresh(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	pair, err := s.auth.Refresh(r.Context(), req.Refresh)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, tokenResponse(pair))
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	var req refreshRequest
	_ = json.NewDecoder(r.Body).Decode(&req)
	if err := s.auth.Logout(r.Context(), req.Refresh); err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	accountID := r.Header.Get("X-Account-Id")
	var req passwordChangeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := s.auth.ChangePassword(r.Context(), accountID, req.OldPassword, req.NewPassword); err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{})
}

func (s *Server) passwordReset(w http.ResponseWriter, r *http.Request) {
	var req passwordResetRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := s.auth.ResetPassword(r.Context(), req.OneTimeToken, req.NewPassword); err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{})
}

// passwordForgot is the S11.2 anti-enumeration surface: anything past
// field validation answers 200 {} regardless of outcome.
func (s *Server) passwordForgot(w http.ResponseWriter, r *http.Request) {
	var req passwordForgotRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if err := s.auth.RequestPasswordReset(r.Context(), req.ProviderUID); err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{})
}

// bindIdentity links a signature-verified wallet address to the
// authenticated account (subject = X-Account-Id injected by the
// gateway). v0.2 only accepts provider=wallet.
func (s *Server) bindIdentity(w http.ResponseWriter, r *http.Request) {
	accountID := r.Header.Get("X-Account-Id")
	var req bindIdentityRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.Provider != domain.ProviderWallet {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "provider must be wallet")
		return
	}
	identity, err := s.auth.BindWalletIdentity(r.Context(), accountID, req.Address, req.Chain, req.Nonce, req.Signature)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"provider":     identity.Provider,
		"provider_uid": identity.ProviderUID,
		"linked_at":    identity.LinkedAt.UTC(),
	})
}

func (s *Server) profile(w http.ResponseWriter, r *http.Request) {
	accountID := r.URL.Query().Get("account_id")
	if accountID == "" {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "account_id is required")
		return
	}
	account, identities, err := s.auth.Profile(r.Context(), accountID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	items := make([]map[string]any, 0, len(identities))
	for _, id := range identities {
		items = append(items, map[string]any{
			"provider":     id.Provider,
			"provider_uid": id.ProviderUID,
			"linked_at":    id.LinkedAt.UTC(),
		})
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"account_id": account.ID,
		"status":     string(account.Status),
		"identities": items,
	})
}

// ---- wallet handlers ----

func (s *Server) reservePaid(w http.ResponseWriter, r *http.Request) {
	var req reservePaidRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, _, err := s.wallets.ReservePaid(r.Context(), req.AccountID, req.Amount, req.RefNo)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"reservation_id": res.ID,
		"state":          res.State,
		"expires_at":     res.ExpiresAt.UTC(),
	})
}

func (s *Server) reserveFree(w http.ResponseWriter, r *http.Request) {
	var req reserveFreeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	res, _, err := s.wallets.ReserveFree(r.Context(), req.AccountID, req.RefNo)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"reservation_id": res.ID,
		"state":          res.State,
		"kind":           res.Kind,
		"expires_at":     res.ExpiresAt.UTC(),
	})
}

func (s *Server) commitPaid(w http.ResponseWriter, r *http.Request) {
	s.transition(w, r, domain.ReservationKindPaid, true)
}

func (s *Server) commitFree(w http.ResponseWriter, r *http.Request) {
	s.transition(w, r, domain.ReservationKindFree, true)
}

func (s *Server) releasePaid(w http.ResponseWriter, r *http.Request) {
	s.transition(w, r, domain.ReservationKindPaid, false)
}

func (s *Server) releaseFree(w http.ResponseWriter, r *http.Request) {
	s.transition(w, r, domain.ReservationKindFree, false)
}

func (s *Server) transition(w http.ResponseWriter, r *http.Request, kind domain.ReservationKind, commit bool) {
	var req reservationIDRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	var (
		res domain.Reservation
		err error
	)
	if commit {
		res, _, err = s.wallets.Commit(r.Context(), req.ReservationID, kind)
	} else {
		res, _, err = s.wallets.Release(r.Context(), req.ReservationID, &kind, ReleaseCauseForgeFail, ReleaseCauseForgeFail)
	}
	if err != nil {
		writeServiceError(w, err)
		return
	}
	body := map[string]any{"state": res.State}
	if kind == domain.ReservationKindFree {
		body["kind"] = res.Kind
	}
	httpapi.JSON(w, http.StatusOK, body)
}

func (s *Server) credit(w http.ResponseWriter, r *http.Request) {
	var req creditRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	wallet, entry, _, err := s.wallets.Credit(r.Context(), req.AccountID, req.Amount, req.RefNo)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"balance":   wallet.Balance,
		"ledger_id": entry.ID,
	})
}

func (s *Server) balance(w http.ResponseWriter, r *http.Request) {
	accountID := accountIDFromRequest(r)
	if accountID == "" {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "account_id is required")
		return
	}
	wallet, err := s.wallets.Balance(r.Context(), accountID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"balance":          wallet.Balance,
		"reserved":         wallet.Reserved,
		"available":        wallet.Available(),
		"free_forge_quota": wallet.FreeForgeQuota,
	})
}

type ledgerItem struct {
	Delta  int64     `json:"delta"`
	Reason string    `json:"reason"`
	RefNo  string    `json:"ref_no"`
	At     time.Time `json:"at"`

	createdAt time.Time
	id        string
}

func (s *Server) ledger(w http.ResponseWriter, r *http.Request) {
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
	var cursorAt *time.Time
	var cursorID string
	if cursor != nil {
		cursorAt = &cursor.CreatedAt
		cursorID = cursor.ID
	}
	entries, err := s.store.LedgerPage(r.Context(), accountID, cursorAt, cursorID, limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	items := make([]ledgerItem, 0, len(entries))
	for _, e := range entries {
		items = append(items, ledgerItem{
			Delta:     e.Delta,
			Reason:    e.Reason,
			RefNo:     e.RefNo,
			At:        e.CreatedAt.UTC(),
			createdAt: e.CreatedAt,
			id:        e.ID,
		})
	}
	page := httpapi.NewPage(items, limit, func(it ledgerItem) (time.Time, string) {
		return it.createdAt, it.id
	})
	httpapi.JSON(w, http.StatusOK, page)
}

// ---- operator handlers (§9; audit=true logging, note required) ----

func (s *Server) opsWallet(w http.ResponseWriter, r *http.Request) {
	accountID := r.PathValue("account_id")
	wallet, err := s.store.GetWallet(r.Context(), accountID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	recent, err := s.store.RecentLedger(r.Context(), accountID, 20)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	held, err := s.store.HeldReservations(r.Context(), accountID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	ledger := make([]map[string]any, 0, len(recent))
	for _, e := range recent {
		ledger = append(ledger, map[string]any{
			"delta": e.Delta, "reason": e.Reason, "ref_no": e.RefNo, "at": e.CreatedAt.UTC(),
		})
	}
	reservations := make([]map[string]any, 0, len(held))
	for _, res := range held {
		reservations = append(reservations, map[string]any{
			"reservation_id": res.ID, "amount": res.Amount, "kind": res.Kind,
			"ref_no": res.RefNo, "expires_at": res.ExpiresAt.UTC(),
		})
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"balance":           wallet.Balance,
		"reserved":          wallet.Reserved,
		"free_forge_quota":  wallet.FreeForgeQuota,
		"recent_ledger":     ledger,
		"held_reservations": reservations,
	})
}

func (s *Server) opsForceRelease(w http.ResponseWriter, r *http.Request) {
	reservationID := r.PathValue("reservation_id")
	note, ok := requireNote(w, r)
	if !ok {
		return
	}
	// Reuses the E6 closed set: force-release publishes cause=ttl_sweep
	// (api_spec §9.2); the metric distinguishes cause=operator.
	res, _, err := s.wallets.Release(r.Context(), reservationID, nil, ReleaseCauseTTLSweep, ReleaseCauseOperator)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	s.audit(r, "force_release_reservation", reservationID, note, string(res.State))
	httpapi.JSON(w, http.StatusOK, map[string]any{"state": res.State})
}

func (s *Server) opsSuspend(w http.ResponseWriter, r *http.Request) {
	s.opsSetStatus(w, r, domain.AccountStatusSuspended, "suspend_account")
}

func (s *Server) opsUnsuspend(w http.ResponseWriter, r *http.Request) {
	s.opsSetStatus(w, r, domain.AccountStatusActive, "unsuspend_account")
}

func (s *Server) opsSetStatus(w http.ResponseWriter, r *http.Request, status domain.AccountStatus, action string) {
	accountID := r.PathValue("id")
	note, ok := requireNote(w, r)
	if !ok {
		return
	}
	account, err := s.auth.SetAccountStatus(r.Context(), accountID, status)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	s.audit(r, action, accountID, note, string(account.Status))
	httpapi.JSON(w, http.StatusOK, map[string]any{"status": account.Status})
}

func (s *Server) opsResetCredential(w http.ResponseWriter, r *http.Request) {
	accountID := r.PathValue("id")
	note, ok := requireNote(w, r)
	if !ok {
		return
	}
	token, expiresAt, err := s.auth.IssueResetToken(r.Context(), accountID)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	// The one_time_token itself never reaches logs (PII red line §2.3).
	s.audit(r, "reset_credential", accountID, note, "issued")
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"one_time_token": token,
		"expires_at":     expiresAt.UTC(),
	})
}

func (s *Server) opsOutbox(w http.ResponseWriter, r *http.Request) {
	unsent, oldestAge, err := s.store.OutboxStats(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpapi.JSON(w, http.StatusOK, map[string]any{
		"service":                   "account",
		"unsent_count":              unsent,
		"oldest_unsent_age_seconds": int64(oldestAge.Seconds()),
	})
}

func (s *Server) audit(r *http.Request, action, target, note, result string) {
	s.logger.InfoContext(r.Context(), "operator action",
		slog.Bool("audit", true),
		slog.String("action", action),
		slog.String("target", target),
		slog.String("note", note),
		slog.String("result", result))
}

// ---- helpers ----

func requireNote(w http.ResponseWriter, r *http.Request) (string, bool) {
	var req noteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Note == "" {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "note is required")
		return "", false
	}
	return req.Note, true
}

func accountIDFromRequest(r *http.Request) string {
	if accountID := r.URL.Query().Get("account_id"); accountID != "" {
		return accountID
	}
	return r.Header.Get("X-Account-Id")
}

func requestIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		first := strings.TrimSpace(strings.SplitN(xff, ",", 2)[0])
		if first != "" {
			return first
		}
	}
	return r.RemoteAddr
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "invalid json body")
		return false
	}
	return true
}

func passwordFromCredential(raw json.RawMessage) (string, bool) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", false
	}
	var obj struct {
		Password string `json:"password"`
	}
	if err := json.Unmarshal(raw, &obj); err == nil && obj.Password != "" {
		return obj.Password, true
	}
	var password string
	if err := json.Unmarshal(raw, &password); err == nil && password != "" {
		return password, true
	}
	return "", false
}

func tokenResponse(pair TokenPair) map[string]any {
	return map[string]any{"jwt": pair.JWT, "refresh": pair.Refresh}
}

// writeServiceError maps service errors onto the api_spec §0.1 table.
// Lockout (423 semantics) surfaces as plain AuthFailed upstream of here.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrValidation):
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "request validation failed")
	case errors.Is(err, ErrIdentityConflict):
		httpapi.ErrorCode(w, httpapi.CodeIdentityConflict, "identity already exists")
	case errors.Is(err, ErrAccountSuspended):
		httpapi.ErrorCode(w, httpapi.CodeAccountSuspended, "account is suspended")
	case errors.Is(err, ErrNonceReplay):
		httpapi.ErrorCode(w, httpapi.CodeNonceReplay, "nonce already used")
	case errors.Is(err, ErrNonceExpired):
		httpapi.ErrorCode(w, httpapi.CodeNonceExpired, "nonce expired")
	case errors.Is(err, ErrAuthFailed):
		httpapi.ErrorCode(w, httpapi.CodeAuthFailed, "authentication failed")
	case errors.Is(err, ErrEmailUnavailable):
		httpapi.ErrorCode(w, httpapi.CodeEmailUnavailable, "email delivery is unavailable")
	case errors.Is(err, ErrEmailVerificationRequired):
		httpapi.ErrorCode(w, httpapi.CodeEmailVerificationRequired, "email verification code is required")
	case errors.Is(err, ErrEmailVerificationInvalid):
		httpapi.ErrorCode(w, httpapi.CodeEmailVerificationInvalid, "email verification code is invalid")
	case errors.Is(err, ErrEmailVerificationExpired):
		httpapi.ErrorCode(w, httpapi.CodeEmailVerificationExpired, "email verification code expired")
	case errors.Is(err, ErrEmailVerificationRateLimited):
		httpapi.Error(w, http.StatusTooManyRequests, "RateLimited", "too many verification requests")
	case errors.Is(err, domain.ErrInsufficient):
		httpapi.ErrorCode(w, httpapi.CodeErrInsufficient, "insufficient credits")
	case errors.Is(err, domain.ErrNoFreeQuota):
		httpapi.Error(w, http.StatusConflict, httpapi.CodeErrNoFreeQuota, "no free forge quota")
	case errors.Is(err, domain.ErrResNotHeld):
		httpapi.ErrorCode(w, httpapi.CodeErrResNotHeld, "reservation is not held")
	case errors.Is(err, ErrUnknownRes):
		httpapi.ErrorCode(w, httpapi.CodeErrUnknownRes, "unknown reservation")
	case errors.Is(err, ErrNotFound):
		httpapi.ErrorCode(w, httpapi.CodeErrNotFound, "resource not found")
	default:
		httpapi.Error(w, http.StatusInternalServerError, "InternalError", "internal error")
	}
}
