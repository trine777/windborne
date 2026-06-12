package btcpaymock

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func createInvoice(t *testing.T, ts *httptest.Server) string {
	t.Helper()
	req, _ := http.NewRequest(http.MethodPost,
		ts.URL+"/api/v1/stores/teststore/invoices",
		strings.NewReader(`{"amount":"100.000123","currency":"USD","metadata":{"orderId":"o1","intentId":"i1"}}`))
	req.Header.Set("Authorization", "token test-key")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var inv Invoice
	json.NewDecoder(resp.Body).Decode(&inv)
	if inv.ID == "" || inv.CheckoutLink == "" {
		t.Fatalf("bad invoice: %+v", inv)
	}
	return inv.ID
}

func TestInvoiceLifecycleAndWebhookSig(t *testing.T) {
	var gotBody []byte
	var gotSig string
	payment := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotBody, _ = io.ReadAll(r.Body)
		gotSig = r.Header.Get("BTCPay-Sig")
		w.WriteHeader(200)
	}))
	defer payment.Close()

	srv := New("whsec", payment.URL+"/webhooks/usdt")
	ts := httptest.NewServer(srv.Handler())
	defer ts.Close()

	id := createInvoice(t, ts)

	// program settled state
	http.Post(ts.URL+"/_test/invoice", "application/json",
		strings.NewReader(`{"invoice_id":"`+id+`","status":"Settled","paid_amount":"100.000123"}`))

	// read back via Greenfield GET
	req, _ := http.NewRequest(http.MethodGet, ts.URL+"/api/v1/stores/teststore/invoices/"+id, nil)
	req.Header.Set("Authorization", "token test-key")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	var inv Invoice
	json.NewDecoder(resp.Body).Decode(&inv)
	resp.Body.Close()
	if inv.Status != "Settled" || inv.PaidAmount != "100.000123" {
		t.Fatalf("invoice not programmed: %+v", inv)
	}

	// push webhook and verify raw-body HMAC
	http.Post(ts.URL+"/_test/webhook", "application/json",
		strings.NewReader(`{"invoice_id":"`+id+`","type":"InvoiceSettled"}`))
	mac := hmac.New(sha256.New, []byte("whsec"))
	mac.Write(gotBody)
	want := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if gotSig != want {
		t.Fatalf("BTCPay-Sig mismatch: got %s want %s", gotSig, want)
	}

	// tampered push must NOT verify against the delivered body
	http.Post(ts.URL+"/_test/webhook", "application/json",
		strings.NewReader(`{"invoice_id":"`+id+`","type":"InvoiceSettled","tamper":true}`))
	mac = hmac.New(sha256.New, []byte("whsec"))
	mac.Write(gotBody)
	if gotSig == "sha256="+hex.EncodeToString(mac.Sum(nil)) {
		t.Fatal("tampered body unexpectedly verified")
	}
}

func TestAuthRequired(t *testing.T) {
	ts := httptest.NewServer(New("whsec", "").Handler())
	defer ts.Close()
	resp, err := http.Post(ts.URL+"/api/v1/stores/teststore/invoices", "application/json",
		strings.NewReader(`{"amount":"1"}`))
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 401 {
		t.Fatalf("expected 401, got %d", resp.StatusCode)
	}
}
