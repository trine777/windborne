package app

import (
	"bytes"
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	sharedconfig "github.com/windborne/backend/internal/shared/config"
	sharedservice "github.com/windborne/backend/internal/shared/service"
)

var testPasswordParams = PasswordParams{Memory: 64, Time: 1, Threads: 1, KeyLen: 32}

func newTestServer(t *testing.T) (http.Handler, *MemStore) {
	t.Helper()
	store := NewMemStore()
	m := NewTestMetrics()
	_, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	authSvc := NewAuthService(store, m, nil, AuthConfig{
		PrivateKey:     privateKey,
		KeyID:          "kid-test",
		AccessTTL:      time.Minute,
		RefreshTTL:     time.Hour,
		PasswordParams: testPasswordParams,
	})
	wallets := NewWalletService(store, m, nil, 15*time.Minute)
	mux := http.NewServeMux()
	NewServer(authSvc, wallets, store, nil).Install(mux)
	return mux, store
}

func registerBody(email, password, code string) string {
	return `{"provider":"account","provider_uid":"` + email + `","credential":{"password":"` + password + `"},"email_verification_code":"` + code + `"}`
}

func verifiedRegister(t *testing.T, mux http.Handler, store Store, email, password string, status int, dst any) {
	t.Helper()
	seedEmailVerification(t, store, email, testEmailVerificationCode, time.Now())
	if dst != nil {
		postJSONDecode(t, mux, "/v1/auth/register", registerBody(email, password, testEmailVerificationCode), status, dst)
		return
	}
	postJSON(t, mux, "/v1/auth/register", registerBody(email, password, testEmailVerificationCode), status)
}

func TestWalletHandlersReserveCreditCommitAndIdempotency(t *testing.T) {
	mux, _ := newTestServer(t)

	postJSON(t, mux, "/internal/wallet/credit", `{"account_id":"acct_1","amount":1000,"ref_no":"order_1"}`, http.StatusOK)
	postJSON(t, mux, "/internal/wallet/credit", `{"account_id":"acct_1","amount":1000,"ref_no":"order_1"}`, http.StatusOK)

	var bal map[string]any
	getJSON(t, mux, "/v1/wallet/balance?account_id=acct_1", http.StatusOK, &bal)
	if bal["balance"].(float64) != 1000 {
		t.Fatalf("balance after duplicate credit = %v, want 1000", bal["balance"])
	}

	var reserve map[string]any
	postJSONDecode(t, mux, "/internal/wallet/reserve", `{"account_id":"acct_1","amount":500,"ref_no":"forge_1"}`, http.StatusOK, &reserve)
	postJSON(t, mux, "/internal/wallet/reserve", `{"account_id":"acct_1","amount":500,"ref_no":"forge_1"}`, http.StatusOK)

	getJSON(t, mux, "/v1/wallet/balance?account_id=acct_1", http.StatusOK, &bal)
	if bal["reserved"].(float64) != 500 {
		t.Fatalf("reserved after duplicate reserve = %v, want 500", bal["reserved"])
	}

	resID := reserve["reservation_id"].(string)
	postJSON(t, mux, "/internal/wallet/commit", `{"reservation_id":"`+resID+`"}`, http.StatusOK)
	getJSON(t, mux, "/v1/wallet/balance?account_id=acct_1", http.StatusOK, &bal)
	if bal["balance"].(float64) != 500 || bal["reserved"].(float64) != 0 {
		t.Fatalf("wallet after commit = balance:%v reserved:%v", bal["balance"], bal["reserved"])
	}
	postJSON(t, mux, "/internal/wallet/release", `{"reservation_id":"`+resID+`"}`, http.StatusConflict)
	postJSON(t, mux, "/internal/wallet/commit", `{"reservation_id":"unknown-res"}`, http.StatusConflict)
	postJSON(t, mux, "/internal/wallet/reserve", `{"account_id":"acct_1","amount":9999,"ref_no":"forge_2"}`, http.StatusPaymentRequired)
}

func TestWalletMutationsAreInternalTokenOnly(t *testing.T) {
	accountMux, _ := newTestServer(t)
	guarded := sharedservice.NewMux(sharedconfig.Config{
		Service:       sharedconfig.ServiceAccount,
		InternalToken: "secret",
	}, func(mux *http.ServeMux, _ sharedconfig.Config) {
		mux.Handle("/", accountMux)
	})

	body := `{"account_id":"acct_1","amount":1000,"ref_no":"order_1"}`
	for _, token := range []string{"", "wrong"} {
		req := httptest.NewRequest(http.MethodPost, "/internal/wallet/credit", bytes.NewBufferString(body))
		if token != "" {
			req.Header.Set("X-Internal-Token", token)
		}
		rec := httptest.NewRecorder()
		guarded.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("token %q status = %d, want 403", token, rec.Code)
		}
	}

	req := httptest.NewRequest(http.MethodPost, "/internal/wallet/credit", bytes.NewBufferString(body))
	req.Header.Set("X-Internal-Token", "secret")
	rec := httptest.NewRecorder()
	guarded.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("internal credit status = %d body=%s", rec.Code, rec.Body.String())
	}

	// The former public path must stay absent even when a caller knows the
	// internal token; network and route boundaries are independent layers.
	req = httptest.NewRequest(http.MethodPost, "/v1/wallet/credit", bytes.NewBufferString(body))
	req.Header.Set("X-Internal-Token", "secret")
	rec = httptest.NewRecorder()
	guarded.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("legacy public credit status = %d, want 404", rec.Code)
	}
}

func TestFreeReservationReleaseDoesNotConsumeQuotaOverHTTP(t *testing.T) {
	mux, _ := newTestServer(t)

	var reserve map[string]any
	postJSONDecode(t, mux, "/internal/wallet/reserve-free", `{"account_id":"acct_1","ref_no":"forge_free"}`, http.StatusOK, &reserve)
	postJSON(t, mux, "/internal/wallet/reserve-free", `{"account_id":"acct_1","ref_no":"forge_free_2"}`, http.StatusConflict)
	postJSON(t, mux, "/internal/wallet/release-free", `{"reservation_id":"`+reserve["reservation_id"].(string)+`"}`, http.StatusOK)
	postJSON(t, mux, "/internal/wallet/reserve-free", `{"account_id":"acct_1","ref_no":"forge_free_3"}`, http.StatusOK)

	var bal map[string]any
	getJSON(t, mux, "/v1/wallet/balance?account_id=acct_1", http.StatusOK, &bal)
	if bal["free_forge_quota"].(float64) != 1 {
		t.Fatalf("free quota = %v, want 1", bal["free_forge_quota"])
	}
}

func TestAuthRegisterLoginRefreshLogoutAndPasswordChange(t *testing.T) {
	mux, store := newTestServer(t)

	var registered map[string]any
	verifiedRegister(t, mux, store, "alice@example.com", "old-password", http.StatusCreated, &registered)
	if registered["account_id"] == "" || registered["jwt"] == "" || registered["refresh"] == "" {
		t.Fatalf("registered response = %#v", registered)
	}
	accountID := registered["account_id"].(string)
	refresh1 := registered["refresh"].(string)

	// duplicate identity -> 409 IdentityConflict
	postJSON(t, mux, "/v1/auth/register", registerBody("alice@example.com", "other-password", testEmailVerificationCode), http.StatusConflict)

	var login map[string]any
	postJSONDecode(t, mux, "/v1/auth/login/password", `{"provider_uid":"alice@example.com","password":"old-password"}`, http.StatusOK, &login)
	if login["jwt"] == "" || login["refresh"] == "" {
		t.Fatalf("login response = %#v", login)
	}

	var refreshed map[string]any
	postJSONDecode(t, mux, "/v1/auth/refresh", `{"refresh":"`+refresh1+`"}`, http.StatusOK, &refreshed)
	refresh2 := refreshed["refresh"].(string)
	if refresh2 == "" || refresh2 == refresh1 {
		t.Fatalf("refresh rotation returned %q from old %q", refresh2, refresh1)
	}
	// Reuse of the consumed token revokes the whole family.
	postJSON(t, mux, "/v1/auth/refresh", `{"refresh":"`+refresh1+`"}`, http.StatusUnauthorized)
	postJSON(t, mux, "/v1/auth/refresh", `{"refresh":"`+refresh2+`"}`, http.StatusUnauthorized)

	var secondLogin map[string]any
	postJSONDecode(t, mux, "/v1/auth/login/password", `{"provider_uid":"alice@example.com","password":"old-password"}`, http.StatusOK, &secondLogin)
	refresh3 := secondLogin["refresh"].(string)
	postJSONWithAccount(t, mux, "/v1/auth/password/change", `{"old_password":"old-password","new_password":"new-password"}`, accountID, http.StatusOK)
	postJSON(t, mux, "/v1/auth/refresh", `{"refresh":"`+refresh3+`"}`, http.StatusUnauthorized)
	postJSON(t, mux, "/v1/auth/login/password", `{"provider_uid":"alice@example.com","password":"old-password"}`, http.StatusUnauthorized)
	postJSON(t, mux, "/v1/auth/login/password", `{"provider_uid":"alice@example.com","password":"new-password"}`, http.StatusOK)

	var finalLogin map[string]any
	postJSONDecode(t, mux, "/v1/auth/login/password", `{"provider_uid":"alice@example.com","password":"new-password"}`, http.StatusOK, &finalLogin)
	postJSON(t, mux, "/v1/auth/logout", `{"refresh":"`+finalLogin["refresh"].(string)+`"}`, http.StatusOK)
	postJSON(t, mux, "/v1/auth/logout", `{"refresh":"`+finalLogin["refresh"].(string)+`"}`, http.StatusOK)

	var profile map[string]any
	getJSON(t, mux, "/internal/profile?account_id="+accountID, http.StatusOK, &profile)
	if profile["status"] != "active" {
		t.Fatalf("profile status = %v, want active", profile["status"])
	}
	identities := profile["identities"].([]any)
	if len(identities) != 1 {
		t.Fatalf("profile identities = %#v, want 1", identities)
	}
}

func TestRegistrationEmitsOutboxEventsAndWallet(t *testing.T) {
	mux, store := newTestServer(t)

	var registered map[string]any
	verifiedRegister(t, mux, store, "bob@example.com", "bob-password-1", http.StatusCreated, &registered)
	accountID := registered["account_id"].(string)

	var bal map[string]any
	getJSON(t, mux, "/v1/wallet/balance?account_id="+accountID, http.StatusOK, &bal)
	if bal["free_forge_quota"].(float64) != 1 || bal["balance"].(float64) != 0 {
		t.Fatalf("fresh wallet = %#v", bal)
	}

	types := store.OutboxEventTypes()
	if len(types) != 2 || types[0] != "AccountRegistered" || types[1] != "IdentityLinked" {
		t.Fatalf("outbox after register = %v", types)
	}
}

func TestRegisterRequiresEmailVerificationOverHTTP(t *testing.T) {
	mux, _ := newTestServer(t)
	postJSON(t, mux, "/v1/auth/register", `{"provider":"account","provider_uid":"need-code@example.com","credential":{"password":"need-code-pass"}}`, http.StatusBadRequest)
	postJSON(t, mux, "/v1/auth/register", registerBody("need-code@example.com", "need-code-pass", "000000"), http.StatusUnauthorized)
	postJSON(t, mux, "/v1/auth/email/verification/start", `{"email":"need-code@example.com"}`, http.StatusServiceUnavailable)
}

// S11.2: past field validation, forgot is indistinguishable for known
// email / unknown email / non-email identifiers — always 200 {}.
func TestPasswordForgotAlwaysAnswers200(t *testing.T) {
	mux, store := newTestServer(t)
	verifiedRegister(t, mux, store, "gail@example.com", "gail-password", http.StatusCreated, nil)

	postJSON(t, mux, "/v1/auth/password/forgot", `{"provider_uid":"gail@example.com"}`, http.StatusOK)
	postJSON(t, mux, "/v1/auth/password/forgot", `{"provider_uid":"nobody@example.com"}`, http.StatusOK)
	postJSON(t, mux, "/v1/auth/password/forgot", `{"provider_uid":"13800138000"}`, http.StatusOK)
	postJSON(t, mux, "/v1/auth/password/forgot", `{"provider_uid":""}`, http.StatusBadRequest)
}

func TestOpsEndpointsRequireNoteAndWork(t *testing.T) {
	mux, store := newTestServer(t)

	var registered map[string]any
	verifiedRegister(t, mux, store, "carol@example.com", "carol-password", http.StatusCreated, &registered)
	accountID := registered["account_id"].(string)

	// note is mandatory on every ops POST.
	postJSON(t, mux, "/internal/ops/accounts/"+accountID+"/suspend", `{}`, http.StatusBadRequest)
	postJSON(t, mux, "/internal/ops/accounts/"+accountID+"/suspend", `{"note":"fraud report 123"}`, http.StatusOK)
	postJSON(t, mux, "/v1/auth/login/password", `{"provider_uid":"carol@example.com","password":"carol-password"}`, http.StatusForbidden)
	postJSON(t, mux, "/internal/ops/accounts/"+accountID+"/unsuspend", `{"note":"resolved"}`, http.StatusOK)
	postJSON(t, mux, "/v1/auth/login/password", `{"provider_uid":"carol@example.com","password":"carol-password"}`, http.StatusOK)

	// reset-credential issues a one_time_token consumable by password/reset.
	var reset map[string]any
	postJSONDecode(t, mux, "/internal/ops/accounts/"+accountID+"/reset-credential", `{"note":"user lost password"}`, http.StatusOK, &reset)
	token := reset["one_time_token"].(string)
	if token == "" || reset["expires_at"] == "" {
		t.Fatalf("reset-credential response = %#v", reset)
	}
	postJSON(t, mux, "/v1/auth/password/reset", `{"one_time_token":"`+token+`","new_password":"carol-password-2"}`, http.StatusOK)
	// single use
	postJSON(t, mux, "/v1/auth/password/reset", `{"one_time_token":"`+token+`","new_password":"carol-password-3"}`, http.StatusUnauthorized)
	postJSON(t, mux, "/v1/auth/login/password", `{"provider_uid":"carol@example.com","password":"carol-password-2"}`, http.StatusOK)

	// wallet ops view + force-release
	var reserve map[string]any
	postJSON(t, mux, "/internal/wallet/credit", `{"account_id":"`+accountID+`","amount":1000,"ref_no":"order_x"}`, http.StatusOK)
	postJSONDecode(t, mux, "/internal/wallet/reserve", `{"account_id":"`+accountID+`","amount":400,"ref_no":"forge_x"}`, http.StatusOK, &reserve)

	var walletView map[string]any
	getJSON(t, mux, "/internal/ops/wallet/"+accountID, http.StatusOK, &walletView)
	if walletView["reserved"].(float64) != 400 {
		t.Fatalf("ops wallet view = %#v", walletView)
	}
	if n := len(walletView["held_reservations"].([]any)); n != 1 {
		t.Fatalf("held_reservations = %d, want 1", n)
	}

	resID := reserve["reservation_id"].(string)
	postJSON(t, mux, "/internal/ops/reservations/"+resID+"/force-release", `{}`, http.StatusBadRequest)
	postJSON(t, mux, "/internal/ops/reservations/"+resID+"/force-release", `{"note":"stuck forge"}`, http.StatusOK)

	var bal map[string]any
	getJSON(t, mux, "/v1/wallet/balance?account_id="+accountID, http.StatusOK, &bal)
	if bal["reserved"].(float64) != 0 || bal["balance"].(float64) != 1000 {
		t.Fatalf("wallet after force-release = %#v", bal)
	}

	var outbox map[string]any
	getJSON(t, mux, "/internal/ops/outbox", http.StatusOK, &outbox)
	if outbox["service"] != "account" {
		t.Fatalf("ops outbox = %#v", outbox)
	}
}

func TestLedgerCursorPagination(t *testing.T) {
	mux, _ := newTestServer(t)

	postJSON(t, mux, "/internal/wallet/credit", `{"account_id":"acct_led","amount":100,"ref_no":"o1"}`, http.StatusOK)
	postJSON(t, mux, "/internal/wallet/credit", `{"account_id":"acct_led","amount":200,"ref_no":"o2"}`, http.StatusOK)
	postJSON(t, mux, "/internal/wallet/credit", `{"account_id":"acct_led","amount":300,"ref_no":"o3"}`, http.StatusOK)

	var page1 struct {
		Items  []map[string]any `json:"items"`
		Cursor *string          `json:"cursor"`
	}
	getJSON(t, mux, "/internal/ledger?account_id=acct_led&limit=2", http.StatusOK, &page1)
	if len(page1.Items) != 2 || page1.Cursor == nil {
		t.Fatalf("page1 = %+v", page1)
	}

	var page2 struct {
		Items  []map[string]any `json:"items"`
		Cursor *string          `json:"cursor"`
	}
	getJSON(t, mux, "/internal/ledger?account_id=acct_led&limit=2&cursor="+*page1.Cursor, http.StatusOK, &page2)
	if len(page2.Items) != 1 || page2.Cursor != nil {
		t.Fatalf("page2 = %+v", page2)
	}
	seen := map[string]bool{}
	for _, it := range append(page1.Items, page2.Items...) {
		seen[it["ref_no"].(string)] = true
	}
	if !seen["o1"] || !seen["o2"] || !seen["o3"] {
		t.Fatalf("paged refs = %v", seen)
	}
}

func postJSON(t *testing.T, handler http.Handler, path, body string, want int) {
	t.Helper()
	var ignored map[string]any
	postJSONDecode(t, handler, path, body, want, &ignored)
}

func postJSONWithAccount(t *testing.T, handler http.Handler, path, body string, accountID string, want int) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Account-Id", accountID)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("POST %s status = %d body = %s, want %d", path, rec.Code, rec.Body.String(), want)
	}
}

func postJSONDecode(t *testing.T, handler http.Handler, path, body string, want int, dst any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	if rec.Code != want {
		t.Fatalf("POST %s status = %d body = %s, want %d", path, rec.Code, rec.Body.String(), want)
	}
	_ = json.NewDecoder(rec.Body).Decode(dst)
}

func getJSON(t *testing.T, handler http.Handler, path string, want int, dst any) {
	t.Helper()
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != want {
		t.Fatalf("GET %s status = %d body = %s, want %d", path, rec.Code, rec.Body.String(), want)
	}
	_ = json.NewDecoder(rec.Body).Decode(dst)
}
