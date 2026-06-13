package provider_test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/windborne/backend/internal/payment/provider"
	"github.com/windborne/backend/internal/testsupport/wechatpaymock"
)

const testAPIv3Key = "0123456789abcdef0123456789abcdef" // 32 bytes

func newWechatFixture(t *testing.T) (*provider.WechatPay, *wechatpaymock.Mock, *httptest.Server) {
	t.Helper()
	mchKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	mock, err := wechatpaymock.New(&mchKey.PublicKey, testAPIv3Key)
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
		APIv3Key:       testAPIv3Key,
		WxPubKey:       mock.WxPublicKeyPEM(),
		WxPubKeySerial: mock.Serial(),
		NotifyURL:      "https://example.com/webhooks/wechatpay",
		Expiry:         5 * time.Minute,
	})
	if err != nil {
		t.Fatalf("NewWechatPay: %v", err)
	}
	return adapter, mock, srv
}

func TestWechatPayCreateAndGetOrder(t *testing.T) {
	adapter, mock, _ := newWechatFixture(t)
	ctx := context.Background()

	result, err := adapter.CreateOrder(ctx, "dGVzdDAwMDAwMDAwMDAwMDAwMDA-1", "8.50")
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if !strings.HasPrefix(result.PayURL, "weixin://wxpay/bizpayurl") {
		t.Fatalf("PayURL = %q, want weixin:// code_url", result.PayURL)
	}
	if result.ReallyPrice != "8.50" || result.ProviderOrderID != "dGVzdDAwMDAwMDAwMDAwMDAwMDA-1" {
		t.Fatalf("CreateOrder result = %#v", result)
	}
	if result.IsAuto != 0 {
		t.Fatalf("IsAuto = %d, want 0 (official rail embeds the amount)", result.IsAuto)
	}
	order, ok := mock.Order("dGVzdDAwMDAwMDAwMDAwMDAwMDA-1")
	if !ok || order.TotalCents != 850 {
		t.Fatalf("mock order = %#v ok=%v, want total 850 分", order, ok)
	}

	status, err := adapter.GetOrder(ctx, result.ProviderOrderID)
	if err != nil || status.State != 0 {
		t.Fatalf("GetOrder before payment = %#v err=%v, want state 0", status, err)
	}

	mock.SetPaid(result.ProviderOrderID)
	status, err = adapter.GetOrder(ctx, result.ProviderOrderID)
	if err != nil || !status.Paid() || status.ReallyPrice != "8.50" {
		t.Fatalf("GetOrder after payment = %#v err=%v, want paid 8.50", status, err)
	}

	// out_trade_no reuse -> retryable so the caller bumps the attempt.
	_, err = adapter.CreateOrder(ctx, "dGVzdDAwMDAwMDAwMDAwMDAwMDA-1", "8.50")
	if err == nil || !provider.IsRetryable(err) {
		t.Fatalf("dup out_trade_no err = %v, want retryable", err)
	}

	// Sub-cent precision is a programming error, never sent upstream.
	_, err = adapter.CreateOrder(ctx, "dGVzdDAwMDAwMDAwMDAwMDAwMDA-2", "8.505")
	if err == nil || provider.IsRetryable(err) {
		t.Fatalf("3dp amount err = %v, want non-retryable", err)
	}
}

func TestWechatPayErrorClassification(t *testing.T) {
	adapter, _, _ := newWechatFixture(t)

	srv502 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv502.Close()
	adapter.BaseURL = srv502.URL
	_, err := adapter.CreateOrder(context.Background(), "dGVzdDAwMDAwMDAwMDAwMDAwMDA-1", "1.00")
	if err == nil || !provider.IsRetryable(err) {
		t.Fatalf("5xx err = %v, want retryable", err)
	}

	srv400 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"code":"PARAM_ERROR","message":"bad param"}`, http.StatusBadRequest)
	}))
	defer srv400.Close()
	adapter.BaseURL = srv400.URL
	_, err = adapter.CreateOrder(context.Background(), "dGVzdDAwMDAwMDAwMDAwMDAwMDA-1", "1.00")
	if err == nil || provider.IsRetryable(err) {
		t.Fatalf("4xx err = %v, want non-retryable", err)
	}

	// Unsigned 200 response (e.g. an interposed proxy) must be rejected.
	srvUnsigned := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code_url":"weixin://forged"}`))
	}))
	defer srvUnsigned.Close()
	adapter.BaseURL = srvUnsigned.URL
	_, err = adapter.CreateOrder(context.Background(), "dGVzdDAwMDAwMDAwMDAwMDAwMDA-1", "1.00")
	if err == nil || !strings.Contains(err.Error(), "signature") {
		t.Fatalf("unsigned response err = %v, want signature failure", err)
	}
}

func TestWechatVerifierNotifyDecryption(t *testing.T) {
	adapter, mock, _ := newWechatFixture(t)
	ctx := context.Background()
	if _, err := adapter.CreateOrder(ctx, "dGVzdDAwMDAwMDAwMDAwMDAwMDA-1", "600.00"); err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	mock.SetPaid("dGVzdDAwMDAwMDAwMDAwMDAwMDA-1")

	headers, body, err := mock.Notify("dGVzdDAwMDAwMDAwMDAwMDAwMDA-1")
	if err != nil {
		t.Fatalf("Notify: %v", err)
	}
	notify, err := adapter.Verifier().VerifyNotify(provider.WechatNotifyHeaders{
		Serial:    headers["Wechatpay-Serial"],
		Timestamp: headers["Wechatpay-Timestamp"],
		Nonce:     headers["Wechatpay-Nonce"],
		Signature: headers["Wechatpay-Signature"],
	}, body)
	if err != nil {
		t.Fatalf("VerifyNotify: %v", err)
	}
	if notify.EventType != "TRANSACTION.SUCCESS" || notify.Transaction.TradeState != "SUCCESS" {
		t.Fatalf("notify = %#v", notify)
	}
	if notify.Transaction.OutTradeNo != "dGVzdDAwMDAwMDAwMDAwMDAwMDA-1" || notify.Transaction.Amount.Total != 60000 {
		t.Fatalf("transaction = %#v", notify.Transaction)
	}

	// Tampered body -> signature mismatch.
	tampered := []byte(strings.Replace(string(body), "TRANSACTION.SUCCESS", "TRANSACTION.HACKED!", 1))
	if _, err := adapter.Verifier().VerifyNotify(provider.WechatNotifyHeaders{
		Serial:    headers["Wechatpay-Serial"],
		Timestamp: headers["Wechatpay-Timestamp"],
		Nonce:     headers["Wechatpay-Nonce"],
		Signature: headers["Wechatpay-Signature"],
	}, tampered); err == nil {
		t.Fatal("tampered notify verified, want error")
	}

	// Wrong APIv3 key -> decryption failure even with a valid signature.
	wrongKey, err := provider.NewWechatVerifier(mock.WxPublicKeyPEM(), mock.Serial(), "ffffffffffffffffffffffffffffffff")
	if err != nil {
		t.Fatalf("NewWechatVerifier: %v", err)
	}
	if _, err := wrongKey.VerifyNotify(provider.WechatNotifyHeaders{
		Serial:    headers["Wechatpay-Serial"],
		Timestamp: headers["Wechatpay-Timestamp"],
		Nonce:     headers["Wechatpay-Nonce"],
		Signature: headers["Wechatpay-Signature"],
	}, body); err == nil || !strings.Contains(err.Error(), "decryption") {
		t.Fatalf("wrong APIv3 key err = %v, want decryption failure", err)
	}
}

func TestCNYCentsConversion(t *testing.T) {
	cases := []struct {
		in    string
		cents int64
		ok    bool
	}{
		{"8.50", 850, true},
		{"10", 1000, true},
		{"0.05", 5, true},
		{"5000.00", 500000, true},
		{"8.505", 0, false},
		{"-1.00", 0, false},
		{"abc", 0, false},
	}
	for _, tc := range cases {
		cents, err := provider.CNYToCents(tc.in)
		if tc.ok && (err != nil || cents != tc.cents) {
			t.Fatalf("CNYToCents(%q) = %d, %v; want %d", tc.in, cents, err, tc.cents)
		}
		if !tc.ok && err == nil {
			t.Fatalf("CNYToCents(%q) = %d, want error", tc.in, cents)
		}
	}
	if got := provider.CentsToCNY(850); got != "8.50" {
		t.Fatalf("CentsToCNY(850) = %q", got)
	}
	if got := provider.CentsToCNY(500000); got != "5000.00" {
		t.Fatalf("CentsToCNY(500000) = %q", got)
	}
}
