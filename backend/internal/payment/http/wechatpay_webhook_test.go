package http

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/windborne/backend/internal/payment/domain"
	"github.com/windborne/backend/internal/payment/provider"
	"github.com/windborne/backend/internal/payment/repository"
	"github.com/windborne/backend/internal/payment/usecase"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/events"
	"github.com/windborne/backend/internal/shared/service"
	"github.com/windborne/backend/internal/testsupport/wechatpaymock"
)

const wechatTestAPIv3Key = "0123456789abcdef0123456789abcdef"

// wechatFixture wires the real WechatPay adapter against the APIv3 mock
// server, so the webhook test exercises the full official-rail loop:
// 下单 (signed prepay) → notify (verify + decrypt) → settle-once.
type wechatFixture struct {
	mux  http.Handler
	repo *repository.Memory
	mock *wechatpaymock.Mock
}

func newWechatFixture(t *testing.T) *wechatFixture {
	t.Helper()
	mchKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	mock, err := wechatpaymock.New(&mchKey.PublicKey, wechatTestAPIv3Key)
	if err != nil {
		t.Fatalf("wechatpaymock.New: %v", err)
	}
	srv := httptest.NewServer(mock.Handler())
	t.Cleanup(srv.Close)

	der, err := x509.MarshalPKCS8PrivateKey(mchKey)
	if err != nil {
		t.Fatalf("MarshalPKCS8PrivateKey: %v", err)
	}
	adapter, err := provider.NewWechatPay(provider.WechatPayConfig{
		BaseURL:        srv.URL,
		MchID:          "1900000001",
		AppID:          "wx0123456789abcdef",
		MchSerialNo:    "MCHSERIAL01",
		MchPrivateKey:  string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		APIv3Key:       wechatTestAPIv3Key,
		WxPubKey:       mock.WxPublicKeyPEM(),
		WxPubKeySerial: mock.Serial(),
		NotifyURL:      "https://example.com/webhooks/wechatpay",
		Expiry:         5 * time.Minute,
	})
	if err != nil {
		t.Fatalf("NewWechatPay: %v", err)
	}

	repo := repository.NewMemory()
	svc := usecase.New(repo, provider.Set{VMQ: adapter, BTCPay: provider.NewMock()}, nil, usecase.Config{
		IntentTTLCNY: 5 * time.Minute, IntentTTLUSDT: 30 * time.Minute,
		FXUSDTCNY: 6, AmountLockGrace: 24 * time.Hour,
	})
	handler := New(svc, repository.NewMemoryIdem(), nil, nil, "", "btcpay-secret", adapter.Verifier(), nil)
	mux := service.NewMux(config.Config{Service: config.ServicePayment, InternalToken: "secret"}, func(m *http.ServeMux, cfg config.Config) {
		handler.Register(m)
	})
	return &wechatFixture{mux: mux, repo: repo, mock: mock}
}

func (f *wechatFixture) postNotify(t *testing.T, headers map[string]string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/webhooks/wechatpay", bytes.NewReader(body))
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	return rec
}

func TestWechatpayOrderNotifySettlesIntent(t *testing.T) {
	f := newWechatFixture(t)

	// 下单: the intent provisions through the real signed prepay call.
	createReq := httptest.NewRequest(http.MethodPost, "/internal/intents",
		bytes.NewBufferString(`{"order_no":"ORD-WX-1","expected_amount":"600.00","provider":"wechat_vmq"}`))
	createReq.Header.Set("X-Internal-Token", "secret")
	createRec := httptest.NewRecorder()
	f.mux.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create intent status = %d body=%s", createRec.Code, createRec.Body.String())
	}
	var intent struct {
		IntentID    string `json:"intent_id"`
		ProviderRef string `json:"provider_ref"`
		PayInfo     struct {
			PayAmount string `json:"pay_amount"`
			QR        string `json:"qr"`
			IsAuto    int    `json:"is_auto"`
		} `json:"pay_info"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &intent); err != nil {
		t.Fatalf("Unmarshal intent: %v", err)
	}
	if len(intent.ProviderRef) > 32 {
		t.Fatalf("provider_ref %q is %d chars, exceeds the 32-char out_trade_no cap", intent.ProviderRef, len(intent.ProviderRef))
	}
	if intent.PayInfo.QR == "" || intent.PayInfo.PayAmount != "600.00" || intent.PayInfo.IsAuto != 0 {
		t.Fatalf("pay_info = %#v", intent.PayInfo)
	}

	// 回调: encrypted TRANSACTION.SUCCESS notify settles exactly once.
	f.mock.SetPaid(intent.ProviderRef)
	headers, body, err := f.mock.Notify(intent.ProviderRef)
	if err != nil {
		t.Fatalf("Notify: %v", err)
	}
	rec := f.postNotify(t, headers, body)
	if rec.Code != http.StatusOK {
		t.Fatalf("notify status = %d body=%s", rec.Code, rec.Body.String())
	}
	var ack struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &ack); err != nil || ack.Code != "SUCCESS" {
		t.Fatalf("notify ack = %s err=%v", rec.Body.String(), err)
	}

	settled, err := f.repo.IntentByOrderNo(t.Context(), "ORD-WX-1")
	if err != nil || settled.State != domain.IntentStateSettled || settled.PaidAmount != "600.00" {
		t.Fatalf("intent after notify = %#v err=%v, want settled 600.00", settled, err)
	}
	if rows := f.repo.EventsOfType(events.EventPaymentSettled); len(rows) != 1 {
		t.Fatalf("PaymentSettled events = %d, want 1", len(rows))
	}

	// Replay is a noop ack, never a double settle.
	if rec := f.postNotify(t, headers, body); rec.Code != http.StatusOK {
		t.Fatalf("replay status = %d", rec.Code)
	}
	if rows := f.repo.EventsOfType(events.EventPaymentSettled); len(rows) != 1 {
		t.Fatalf("PaymentSettled events after replay = %d, want 1", len(rows))
	}
}

func TestWechatpayNotifyRejectsBadSignatureAndUnconfiguredRail(t *testing.T) {
	f := newWechatFixture(t)
	createReq := httptest.NewRequest(http.MethodPost, "/internal/intents",
		bytes.NewBufferString(`{"order_no":"ORD-WX-2","expected_amount":"10.00","provider":"wechat_vmq"}`))
	createReq.Header.Set("X-Internal-Token", "secret")
	createRec := httptest.NewRecorder()
	f.mux.ServeHTTP(createRec, createReq)
	var intent struct {
		ProviderRef string `json:"provider_ref"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &intent)
	f.mock.SetPaid(intent.ProviderRef)

	headers, body, err := f.mock.Notify(intent.ProviderRef)
	if err != nil {
		t.Fatalf("Notify: %v", err)
	}
	headers["Wechatpay-Signature"] = "aW52YWxpZA=="
	if rec := f.postNotify(t, headers, body); rec.Code != http.StatusUnauthorized {
		t.Fatalf("bad signature status = %d, want 401", rec.Code)
	}
	if unsettled, err := f.repo.IntentByOrderNo(t.Context(), "ORD-WX-2"); err != nil || unsettled.State == domain.IntentStateSettled {
		t.Fatalf("intent settled on bad signature: %#v err=%v", unsettled, err)
	}

	// Rail not configured -> 404 (route exists, verifier nil).
	bare := newFixture(t)
	req := httptest.NewRequest(http.MethodPost, "/webhooks/wechatpay", bytes.NewReader(body))
	rec := httptest.NewRecorder()
	bare.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("unconfigured rail status = %d, want 404", rec.Code)
	}
}
