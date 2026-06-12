package provider_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/windborne/backend/internal/payment/provider"
	"github.com/windborne/backend/internal/testsupport/btcpaymock"
	"github.com/windborne/backend/internal/testsupport/vmqmock"
)

func TestVMQAdapterCreateAndGetOrder(t *testing.T) {
	mock := vmqmock.New("vmq-key", "http://unused/webhooks/wechat")
	srv := httptest.NewServer(mock.Handler())
	defer srv.Close()

	adapter := provider.NewVMQ(srv.URL, "vmq-key", "http://payment/webhooks/wechat")
	ctx := context.Background()

	result, err := adapter.CreateOrder(ctx, "intent-1-1", "8.50")
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if result.ProviderOrderID == "" || result.ReallyPrice != "8.50" || result.PayURL == "" {
		t.Fatalf("CreateOrder result = %#v", result)
	}

	status, err := adapter.GetOrder(ctx, result.ProviderOrderID)
	if err != nil || status.State != 0 {
		t.Fatalf("GetOrder = %#v err=%v", status, err)
	}

	// Wrong key -> signature rejected, not retryable.
	bad := provider.NewVMQ(srv.URL, "wrong-key", "")
	_, err = bad.CreateOrder(ctx, "intent-2-1", "8.50")
	if err == nil || provider.IsRetryable(err) {
		t.Fatalf("bad-sign CreateOrder err = %v, want non-retryable", err)
	}

	// payId collision -> retryable so the caller bumps the attempt suffix.
	_, err = adapter.CreateOrder(ctx, "intent-1-1", "8.50")
	if err == nil || !provider.IsRetryable(err) {
		t.Fatalf("dup-payId CreateOrder err = %v, want retryable", err)
	}
}

func TestBTCPayAdapterCreateAndGetInvoice(t *testing.T) {
	mock := btcpaymock.New("btcpay-secret", "http://unused/webhooks/usdt")
	srv := httptest.NewServer(mock.Handler())
	defer srv.Close()

	adapter := provider.NewBTCPay(srv.URL, "store1", "apikey1", "")
	ctx := context.Background()

	result, err := adapter.CreateInvoice(ctx, provider.CreateInvoiceRequest{
		IntentID: "int-1", OrderNo: "ORD-1", Amount: "100.000001", ExpirationMinutes: 30,
	})
	if err != nil {
		t.Fatalf("CreateInvoice: %v", err)
	}
	if result.InvoiceID == "" || result.CheckoutLink == "" || result.ExpiresAt.IsZero() {
		t.Fatalf("CreateInvoice result = %#v", result)
	}

	invoice, err := adapter.GetInvoice(ctx, result.InvoiceID)
	if err != nil || invoice.Status != "New" || invoice.AdditionalStatus != "None" {
		t.Fatalf("GetInvoice = %#v err=%v", invoice, err)
	}
}

func TestBTCPayAdapterErrorClassification(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer srv.Close()
	adapter := provider.NewBTCPay(srv.URL, "store1", "apikey1", "")
	_, err := adapter.CreateInvoice(context.Background(), provider.CreateInvoiceRequest{Amount: "1"})
	if err == nil || !provider.IsRetryable(err) {
		t.Fatalf("5xx err = %v, want retryable", err)
	}

	srv400 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"code":"validation"}`, http.StatusBadRequest)
	}))
	defer srv400.Close()
	adapter = provider.NewBTCPay(srv400.URL, "store1", "apikey1", "")
	_, err = adapter.CreateInvoice(context.Background(), provider.CreateInvoiceRequest{Amount: "1"})
	if err == nil || provider.IsRetryable(err) {
		t.Fatalf("4xx err = %v, want non-retryable", err)
	}
}
