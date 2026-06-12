// Package btcpaymock is the BTCPay Greenfield mock of ops_and_deploy
// §6.1: invoice create/read with programmable status/additionalStatus/
// paidAmount, plus webhook pushes carrying a real BTCPay-Sig HMAC
// (raw-bytes signing so re-serialization negatives genuinely fail).
package btcpaymock

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Invoice struct {
	ID               string            `json:"id"`
	Status           string            `json:"status"`           // New|Processing|Expired|Invalid|Settled
	AdditionalStatus string            `json:"additionalStatus"` // None|PaidLate|PaidPartial|Marked|PaidOver
	Amount           string            `json:"amount"`
	Currency         string            `json:"currency"`
	PaidAmount       string            `json:"paidAmount"`
	CheckoutLink     string            `json:"checkoutLink"`
	ExpirationTime   int64             `json:"expirationTime"`
	Metadata         map[string]string `json:"metadata"`
}

type Server struct {
	webhookSecret string
	webhookURL    string // payment's POST /webhooks/usdt
	client        *http.Client

	mu       sync.Mutex
	invoices map[string]*Invoice
	seq      int
}

func New(webhookSecret, paymentWebhookURL string) *Server {
	return &Server{
		webhookSecret: webhookSecret,
		webhookURL:    paymentWebhookURL,
		client:        &http.Client{Timeout: 15 * time.Second},
		invoices:      map[string]*Invoice{},
	}
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/stores/", s.storesAPI)
	mux.HandleFunc("/_test/invoice", s.testInvoice)
	mux.HandleFunc("/_test/webhook", s.testWebhook)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	return mux
}

// storesAPI covers POST .../invoices and GET .../invoices/{id}.
func (s *Server) storesAPI(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	// api v1 stores {sid} invoices [id]
	if len(parts) < 5 || parts[4] != "invoices" {
		http.NotFound(w, r)
		return
	}
	if !strings.HasPrefix(r.Header.Get("Authorization"), "token ") {
		http.Error(w, `{"code":"unauthenticated"}`, 401)
		return
	}

	switch {
	case r.Method == http.MethodPost && len(parts) == 5:
		var req struct {
			Amount   string            `json:"amount"`
			Currency string            `json:"currency"`
			Metadata map[string]string `json:"metadata"`
			Checkout struct {
				ExpirationMinutes int `json:"expirationMinutes"`
			} `json:"checkout"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Amount == "" {
			http.Error(w, `{"code":"validation"}`, 400)
			return
		}
		exp := req.Checkout.ExpirationMinutes
		if exp == 0 {
			exp = 30
		}
		s.mu.Lock()
		s.seq++
		inv := &Invoice{
			ID:               fmt.Sprintf("mockinv%06d", s.seq),
			Status:           "New",
			AdditionalStatus: "None",
			Amount:           req.Amount,
			Currency:         req.Currency,
			PaidAmount:       "0",
			Metadata:         req.Metadata,
			ExpirationTime:   time.Now().Add(time.Duration(exp) * time.Minute).Unix(),
		}
		inv.CheckoutLink = "http://btcpay-mock/i/" + inv.ID
		s.invoices[inv.ID] = inv
		s.mu.Unlock()
		w.WriteHeader(200)
		json.NewEncoder(w).Encode(inv)

	case r.Method == http.MethodGet && len(parts) == 6:
		s.mu.Lock()
		inv, ok := s.invoices[parts[5]]
		s.mu.Unlock()
		if !ok {
			http.NotFound(w, r)
			return
		}
		json.NewEncoder(w).Encode(inv)

	default:
		http.NotFound(w, r)
	}
}

// testInvoice (POST) programs an invoice's state:
// {"invoice_id","status","additional_status","paid_amount"}.
func (s *Server) testInvoice(w http.ResponseWriter, r *http.Request) {
	var req struct {
		InvoiceID        string `json:"invoice_id"`
		Status           string `json:"status"`
		AdditionalStatus string `json:"additional_status"`
		PaidAmount       string `json:"paid_amount"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	inv, ok := s.invoices[req.InvoiceID]
	if !ok {
		http.Error(w, "unknown invoice", 404)
		return
	}
	if req.Status != "" {
		inv.Status = req.Status
	}
	if req.AdditionalStatus != "" {
		inv.AdditionalStatus = req.AdditionalStatus
	}
	if req.PaidAmount != "" {
		inv.PaidAmount = req.PaidAmount
	}
	json.NewEncoder(w).Encode(inv)
}

// testWebhook (POST) pushes a webhook event to the payment service with a
// real BTCPay-Sig: {"invoice_id","type","tamper":bool, extra fields...}.
func (s *Server) testWebhook(w http.ResponseWriter, r *http.Request) {
	var req struct {
		InvoiceID string         `json:"invoice_id"`
		Type      string         `json:"type"`
		Tamper    bool           `json:"tamper"`
		Extra     map[string]any `json:"extra"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	s.mu.Lock()
	inv, ok := s.invoices[req.InvoiceID]
	s.mu.Unlock()
	if !ok {
		http.Error(w, "unknown invoice", 404)
		return
	}

	s.mu.Lock()
	s.seq++
	deliveryID := fmt.Sprintf("mockdel%06d", s.seq)
	s.mu.Unlock()
	payload := map[string]any{
		"deliveryId":         deliveryID,
		"webhookId":          "mockwebhook",
		"originalDeliveryId": deliveryID,
		"isRedelivery":       false,
		"type":               req.Type,
		"timestamp":          time.Now().Unix(),
		"storeId":            "teststore",
		"invoiceId":          inv.ID,
		"metadata":           inv.Metadata,
	}
	for k, v := range req.Extra {
		payload[k] = v
	}
	raw, _ := json.Marshal(payload)

	mac := hmac.New(sha256.New, []byte(s.webhookSecret))
	mac.Write(raw)
	sig := "sha256=" + hex.EncodeToString(mac.Sum(nil))
	if req.Tamper {
		// Mutate body after signing: receiver must reject.
		raw = append(raw[:len(raw)-1], []byte(`,"x":1}`)...)
	}

	httpReq, _ := http.NewRequest(http.MethodPost, s.webhookURL, strings.NewReader(string(raw)))
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("BTCPay-Sig", sig)
	resp, err := s.client.Do(httpReq)
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	defer resp.Body.Close()
	json.NewEncoder(w).Encode(map[string]any{"delivered": true, "status": resp.StatusCode})
}
