package http

import (
	"bytes"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/payment/provider"
	"github.com/windborne/backend/internal/payment/repository"
	"github.com/windborne/backend/internal/payment/usecase"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/service"
)

type fixture struct {
	mux  http.Handler
	repo *repository.Memory
	mock *provider.Mock
	svc  *usecase.Service
}

func newFixture(t *testing.T) *fixture {
	t.Helper()
	now := time.Date(2026, 6, 11, 8, 0, 0, 0, time.UTC)
	repo := repository.NewMemory()
	mock := provider.NewMock()
	mock.Now = func() time.Time { return now }
	svc := usecase.New(repo, mock, nil, usecase.Config{
		IntentTTLCNY:    5 * time.Minute,
		IntentTTLUSDT:   30 * time.Minute,
		FXUSDTCNY:       6,
		AmountLockGrace: 24 * time.Hour,
	}).WithClock(func() time.Time { return now })
	handler := New(svc, repository.NewMemoryIdem(), nil, nil, "vmq-secret", "btcpay-secret", nil, nil)
	mux := service.NewMux(config.Config{Service: config.ServicePayment, InternalToken: "secret"}, func(m *http.ServeMux, cfg config.Config) {
		handler.Register(m)
	})
	return &fixture{mux: mux, repo: repo, mock: mock, svc: svc}
}

type intentResp struct {
	IntentID    string `json:"intent_id"`
	ProviderRef string `json:"provider_ref"`
	State       string `json:"state"`
	PayInfo     struct {
		PayAmount    string `json:"pay_amount"`
		QR           string `json:"qr"`
		CheckoutLink string `json:"checkout_link"`
	} `json:"pay_info"`
}

func (f *fixture) createIntent(t *testing.T, body string) intentResp {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/internal/intents", bytes.NewBufferString(body))
	req.Header.Set("X-Internal-Token", "secret")
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create intent status = %d body=%s", rec.Code, rec.Body.String())
	}
	var intent intentResp
	if err := json.Unmarshal(rec.Body.Bytes(), &intent); err != nil {
		t.Fatalf("Unmarshal intent: %v", err)
	}
	return intent
}

func (f *fixture) intentState(t *testing.T, intentID string) map[string]any {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/internal/ops/intents/"+intentID, nil)
	req.Header.Set("X-Internal-Token", "secret")
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("ops intent status = %d body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("Unmarshal ops intent: %v", err)
	}
	return out
}

func signedVMQQuery(payID, param, payType, price, reallyPrice string) string {
	sum := md5.Sum([]byte(payID + param + payType + price + reallyPrice + "vmq-secret"))
	return fmt.Sprintf("payId=%s&param=%s&type=%s&price=%s&reallyPrice=%s&sign=%x",
		payID, param, payType, price, reallyPrice, sum[:])
}

func btcpaySig(body []byte) string {
	mac := hmac.New(sha256.New, []byte("btcpay-secret"))
	_, _ = mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

func TestCreateIntentReturnsProviderPaymentInfo(t *testing.T) {
	f := newFixture(t)
	intent := f.createIntent(t, `{"order_no":"ORD-1","expected_amount":"600.00","provider":"usdt_btcpay"}`)
	if intent.IntentID == "" || intent.ProviderRef == "" || intent.State != domain.IntentStateProcessing {
		t.Fatalf("intent = %#v", intent)
	}
	// 600 CNY / 6 = 100 USDT base + first free δ slot 0.000001.
	if intent.PayInfo.PayAmount != "100.000001" || intent.PayInfo.CheckoutLink == "" {
		t.Fatalf("pay_info = %#v", intent.PayInfo)
	}
}

func TestCreateIntentIsIdempotentByOrderNo(t *testing.T) {
	f := newFixture(t)
	body := `{"order_no":"ORD-IDEM","expected_amount":"5.00","provider":"wechat_vmq"}`
	first := f.createIntent(t, body)
	second := f.createIntent(t, body)
	if second.IntentID != first.IntentID || second.ProviderRef != first.ProviderRef {
		t.Fatalf("second intent = %#v, want same id/ref as %#v", second, first)
	}
}

func TestInternalIntentReadRequiresTokenAndReturnsContract(t *testing.T) {
	f := newFixture(t)
	intent := f.createIntent(t, `{"order_no":"ORD-READ","expected_amount":"8.50","provider":"wechat_vmq"}`)
	path := "/internal/intents/" + intent.IntentID

	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("read without internal token status = %d, want 403", rec.Code)
	}

	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Header.Set("X-Internal-Token", "secret")
	rec = httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("read status = %d body=%s", rec.Code, rec.Body.String())
	}
	var got map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode intent read: %v", err)
	}
	if got["intent_id"] != intent.IntentID || got["order_no"] != "ORD-READ" ||
		got["state"] != domain.IntentStateProcessing || got["expected_amount"] != "8.50" {
		t.Fatalf("intent read = %#v", got)
	}
	for _, forbidden := range []string{"raw_event_hash", "webhook_attempts", "reviewed_at", "amount_lock"} {
		if _, ok := got[forbidden]; ok {
			t.Fatalf("internal contract leaked ops field %q: %#v", forbidden, got)
		}
	}
}

func TestWechatWebhookLiteralSuccessSettlesIntent(t *testing.T) {
	f := newFixture(t)
	intent := f.createIntent(t, `{"order_no":"ORD-2","expected_amount":"8.50","provider":"wechat_vmq"}`)
	query := signedVMQQuery(intent.ProviderRef, "", "1", "8.50", "8.50")

	req := httptest.NewRequest(http.MethodGet, "/webhooks/wechat?"+query, nil)
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK || rec.Body.String() != "success" {
		t.Fatalf("wechat status/body = %d %q", rec.Code, rec.Body.String())
	}
	got := f.intentState(t, intent.IntentID)
	if got["state"] != domain.IntentStateSettled || got["paid_amount"] != "8.50" {
		t.Fatalf("intent after settle = %#v", got)
	}

	// Replay converges on settle-once and still answers "success".
	rec = httptest.NewRecorder()
	f.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/webhooks/wechat?"+query, nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "success" {
		t.Fatalf("wechat replay status/body = %d %q", rec.Code, rec.Body.String())
	}
}

func TestWechatAmountMismatchQuarantinesAndNeverSettles(t *testing.T) {
	f := newFixture(t)
	intent := f.createIntent(t, `{"order_no":"ORD-3","expected_amount":"9.00","provider":"wechat_vmq"}`)
	query := signedVMQQuery(intent.ProviderRef, "", "1", "9.00", "8.99")

	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/webhooks/wechat?"+query, nil))

	if rec.Code != http.StatusOK || rec.Body.String() != "fail" {
		t.Fatalf("wechat status/body = %d %q", rec.Code, rec.Body.String())
	}
	got := f.intentState(t, intent.IntentID)
	if got["state"] != domain.IntentStateMismatched || got["mismatch_kind"] != domain.MismatchUnderpay {
		t.Fatalf("intent after mismatch = %#v", got)
	}
}

func TestWechatInvalidSignatureDoesNotTouchIntent(t *testing.T) {
	f := newFixture(t)
	intent := f.createIntent(t, `{"order_no":"ORD-4","expected_amount":"9.00","provider":"wechat_vmq"}`)

	url := "/webhooks/wechat?payId=" + intent.ProviderRef + "&param=&type=1&price=9.00&reallyPrice=9.00&sign=bad"
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, url, nil))

	if rec.Code != http.StatusOK || rec.Body.String() != "fail" {
		t.Fatalf("wechat status/body = %d %q", rec.Code, rec.Body.String())
	}
	got := f.intentState(t, intent.IntentID)
	if got["state"] != domain.IntentStateProcessing {
		t.Fatalf("intent after bad sig = %#v", got)
	}
}

func TestUSDTWebhookRequiresBTCPaySignature(t *testing.T) {
	f := newFixture(t)
	intent := f.createIntent(t, `{"order_no":"ORD-USDT","expected_amount":"30.00","provider":"usdt_btcpay"}`)
	// Exact amount lands on the invoice: base 5 + δ 0.000001.
	f.mock.SetInvoice(intent.ProviderRef, "Settled", "None", intent.PayInfo.PayAmount)
	body := []byte(`{"type":"InvoiceSettled","invoiceId":"` + intent.ProviderRef + `"}`)

	req := httptest.NewRequest(http.MethodPost, "/webhooks/usdt", bytes.NewReader(body))
	req.Header.Set("BTCPay-Sig", btcpaySig(body))
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("usdt status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := f.intentState(t, intent.IntentID); got["state"] != domain.IntentStateSettled {
		t.Fatalf("intent after usdt settle = %#v", got)
	}

	intent = f.createIntent(t, `{"order_no":"ORD-USDT-BAD","expected_amount":"36.00","provider":"usdt_btcpay"}`)
	body = []byte(`{"type":"InvoiceSettled","invoiceId":"` + intent.ProviderRef + `"}`)
	req = httptest.NewRequest(http.MethodPost, "/webhooks/usdt", bytes.NewReader(body))
	req.Header.Set("BTCPay-Sig", "sha256=bad")
	rec = httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("bad sig status = %d body=%s", rec.Code, rec.Body.String())
	}
	if got := f.intentState(t, intent.IntentID); got["state"] != domain.IntentStateProcessing {
		t.Fatalf("intent after bad usdt sig = %#v", got)
	}
}

func TestPayoutLifecycleWithPreflight(t *testing.T) {
	f := newFixture(t)
	f.repo.SeedDeposit("deposit-20260611-1", "1000")

	post := func(body, idemKey string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/v1/payout", bytes.NewBufferString(body))
		req.Header.Set("X-Account-Id", "9e0b1f51-0000-4000-8000-000000000001")
		req.Header.Set("Idempotency-Key", idemKey)
		rec := httptest.NewRecorder()
		f.mux.ServeHTTP(rec, req)
		return rec
	}

	rec := post(`{"payout_no":"PO-1","to_address":"TXYZabc","amount":"600"}`, "idem-po-1")
	if rec.Code != http.StatusAccepted {
		t.Fatalf("payout status = %d body=%s", rec.Code, rec.Body.String())
	}
	// Replay with the same key returns the saved 202.
	if rec2 := post(`{"payout_no":"PO-1","to_address":"TXYZabc","amount":"600"}`, "idem-po-1"); rec2.Code != http.StatusAccepted {
		t.Fatalf("payout replay status = %d", rec2.Code)
	}
	// Preflight: 1000 - 600 in flight = 400 < 500 -> ErrInsufficientHotWallet.
	rec = post(`{"payout_no":"PO-2","to_address":"TXYZabc","amount":"500"}`, "idem-po-2")
	if rec.Code != http.StatusPaymentRequired {
		t.Fatalf("insufficient payout status = %d body=%s", rec.Code, rec.Body.String())
	}

	// Confirm debits the ledger once.
	confirmReq := httptest.NewRequest(http.MethodPost, "/internal/payout/PO-1/confirm", bytes.NewBufferString(`{"confirmations":12}`))
	confirmReq.Header.Set("X-Internal-Token", "secret")
	confirmRec := httptest.NewRecorder()
	f.mux.ServeHTTP(confirmRec, confirmReq)
	if confirmRec.Code != http.StatusOK {
		t.Fatalf("confirm status = %d body=%s", confirmRec.Code, confirmRec.Body.String())
	}

	// Owner read.
	getReq := httptest.NewRequest(http.MethodGet, "/v1/payout/PO-1", nil)
	getReq.Header.Set("X-Account-Id", "9e0b1f51-0000-4000-8000-000000000001")
	getRec := httptest.NewRecorder()
	f.mux.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("get payout status = %d", getRec.Code)
	}
	var payout struct {
		State string `json:"state"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &payout); err != nil {
		t.Fatalf("Unmarshal payout: %v", err)
	}
	if payout.State != domain.PayoutStateConfirmed {
		t.Fatalf("payout state = %s", payout.State)
	}

	// Non-owner is indistinguishable from missing.
	foreignReq := httptest.NewRequest(http.MethodGet, "/v1/payout/PO-1", nil)
	foreignReq.Header.Set("X-Account-Id", "9e0b1f51-0000-4000-8000-000000000002")
	foreignRec := httptest.NewRecorder()
	f.mux.ServeHTTP(foreignRec, foreignReq)
	if foreignRec.Code != http.StatusNotFound {
		t.Fatalf("foreign payout status = %d", foreignRec.Code)
	}

	// Freeze after confirm is a state conflict (409).
	freezeReq := httptest.NewRequest(http.MethodPost, "/internal/ops/payouts/PO-1/freeze", bytes.NewBufferString(`{"note":"sus"}`))
	freezeReq.Header.Set("X-Internal-Token", "secret")
	freezeRec := httptest.NewRecorder()
	f.mux.ServeHTTP(freezeRec, freezeReq)
	if freezeRec.Code != http.StatusConflict {
		t.Fatalf("freeze-after-confirm status = %d body=%s", freezeRec.Code, freezeRec.Body.String())
	}
}

func TestOpsActionsRequireNote(t *testing.T) {
	f := newFixture(t)
	req := httptest.NewRequest(http.MethodPost, "/internal/ops/payouts/PO-X/freeze", bytes.NewBufferString(`{}`))
	req.Header.Set("X-Internal-Token", "secret")
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("note-less ops action status = %d", rec.Code)
	}
}

func TestQuarantineListAndMarkReviewed(t *testing.T) {
	f := newFixture(t)
	intent := f.createIntent(t, `{"order_no":"ORD-Q","expected_amount":"9.00","provider":"wechat_vmq"}`)
	query := signedVMQQuery(intent.ProviderRef, "", "1", "9.00", "8.00")
	f.mux.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/webhooks/wechat?"+query, nil))

	listReq := httptest.NewRequest(http.MethodGet, "/internal/ops/quarantine", nil)
	listReq.Header.Set("X-Internal-Token", "secret")
	listRec := httptest.NewRecorder()
	f.mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("quarantine status = %d", listRec.Code)
	}
	var page struct {
		Items []struct {
			IntentID     string `json:"intent_id"`
			MismatchKind string `json:"mismatch_kind"`
		} `json:"items"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &page); err != nil {
		t.Fatalf("Unmarshal quarantine: %v", err)
	}
	if len(page.Items) != 1 || page.Items[0].IntentID != intent.IntentID || page.Items[0].MismatchKind != domain.MismatchUnderpay {
		t.Fatalf("quarantine items = %#v", page.Items)
	}

	reviewReq := httptest.NewRequest(http.MethodPost, "/internal/ops/intents/"+intent.IntentID+"/mark-reviewed", bytes.NewBufferString(`{"note":"handled by mail"}`))
	reviewReq.Header.Set("X-Internal-Token", "secret")
	reviewRec := httptest.NewRecorder()
	f.mux.ServeHTTP(reviewRec, reviewReq)
	if reviewRec.Code != http.StatusOK {
		t.Fatalf("mark-reviewed status = %d body=%s", reviewRec.Code, reviewRec.Body.String())
	}
	var reviewed struct {
		State    string `json:"state"`
		Reviewed bool   `json:"reviewed"`
	}
	if err := json.Unmarshal(reviewRec.Body.Bytes(), &reviewed); err != nil {
		t.Fatalf("Unmarshal reviewed: %v", err)
	}
	if reviewed.State != domain.IntentStateMismatched || !reviewed.Reviewed {
		t.Fatalf("reviewed = %#v", reviewed)
	}
}
