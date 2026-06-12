package provider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// BTCPay is the Greenfield v1 adapter for the USDT-TRON rail
// (payment_integration_spec §2).
type BTCPay struct {
	BaseURL     string
	StoreID     string
	APIKey      string
	SpeedPolicy string
	Client      *http.Client
}

func NewBTCPay(baseURL, storeID, apiKey, speedPolicy string) *BTCPay {
	if speedPolicy == "" {
		speedPolicy = "LowMediumSpeed"
	}
	return &BTCPay{
		BaseURL:     strings.TrimRight(baseURL, "/"),
		StoreID:     storeID,
		APIKey:      apiKey,
		SpeedPolicy: speedPolicy,
		Client:      &http.Client{Timeout: 15 * time.Second},
	}
}

func (b *BTCPay) CreateOrder(context.Context, string, string) (CreateOrderResult, error) {
	return CreateOrderResult{}, &Error{Msg: "btcpay adapter does not create vmq orders"}
}

func (b *BTCPay) GetOrder(context.Context, string) (OrderStatus, error) {
	return OrderStatus{}, &Error{Msg: "btcpay adapter does not read vmq orders"}
}

// CreateInvoice posts the §2.2 locked invoice shape: currency "USD"
// (plugin USDt_USD = 1), USDT-TRON only, per-invoice expirationMinutes.
func (b *BTCPay) CreateInvoice(ctx context.Context, req CreateInvoiceRequest) (CreateInvoiceResult, error) {
	payload := map[string]any{
		"amount":   req.Amount,
		"currency": "USD",
		"metadata": map[string]string{"orderId": req.OrderNo, "intentId": req.IntentID},
		"checkout": map[string]any{
			"paymentMethods":       []string{"USDT-TRON"},
			"defaultPaymentMethod": "USDT-TRON",
			"expirationMinutes":    req.ExpirationMinutes,
			"speedPolicy":          b.speedPolicy(req.SpeedPolicy),
		},
	}
	var resp struct {
		ID             string      `json:"id"`
		CheckoutLink   string      `json:"checkoutLink"`
		ExpirationTime json.Number `json:"expirationTime"`
	}
	if err := b.do(ctx, http.MethodPost, fmt.Sprintf("/api/v1/stores/%s/invoices", b.StoreID), payload, &resp); err != nil {
		return CreateInvoiceResult{}, err
	}
	if resp.ID == "" || resp.CheckoutLink == "" {
		return CreateInvoiceResult{}, &Error{Retryable: false, Msg: "btcpay invoice response missing id/checkoutLink"}
	}
	result := CreateInvoiceResult{InvoiceID: resp.ID, CheckoutLink: resp.CheckoutLink}
	if unix, err := resp.ExpirationTime.Int64(); err == nil {
		result.ExpiresAt = time.Unix(unix, 0).UTC()
	}
	return result, nil
}

// GetInvoice is the §2.5 authoritative status/paidAmount read-back
// (webhook payloads carry neither, X7).
func (b *BTCPay) GetInvoice(ctx context.Context, invoiceID string) (InvoiceStatus, error) {
	var resp struct {
		Status           string `json:"status"`
		AdditionalStatus string `json:"additionalStatus"`
		PaidAmount       string `json:"paidAmount"`
	}
	if err := b.do(ctx, http.MethodGet, fmt.Sprintf("/api/v1/stores/%s/invoices/%s", b.StoreID, invoiceID), nil, &resp); err != nil {
		return InvoiceStatus{}, err
	}
	return InvoiceStatus{Status: resp.Status, AdditionalStatus: resp.AdditionalStatus, PaidAmount: resp.PaidAmount}, nil
}

func (b *BTCPay) do(ctx context.Context, method, path string, in any, out any) error {
	var body *bytes.Reader
	if in != nil {
		raw, err := json.Marshal(in)
		if err != nil {
			return &Error{Msg: err.Error()}
		}
		body = bytes.NewReader(raw)
	} else {
		body = bytes.NewReader(nil)
	}
	req, err := http.NewRequestWithContext(ctx, method, b.BaseURL+path, body)
	if err != nil {
		return &Error{Msg: err.Error()}
	}
	// Greenfield auth header is "token", not "Bearer" (§2.1).
	req.Header.Set("Authorization", "token "+b.APIKey)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	client := b.Client
	if client == nil {
		client = http.DefaultClient
	}
	resp, err := client.Do(req)
	if err != nil {
		return &Error{Retryable: true, Msg: "btcpay request failed: " + err.Error()}
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode >= 500:
		return &Error{Retryable: true, Msg: fmt.Sprintf("btcpay http status %d", resp.StatusCode)}
	case resp.StatusCode >= 400:
		// 400 validation / 403 permission: P5 failure path, no retry.
		return &Error{Retryable: false, Msg: fmt.Sprintf("btcpay http status %d", resp.StatusCode)}
	}
	dec := json.NewDecoder(resp.Body)
	dec.UseNumber()
	if err := dec.Decode(out); err != nil {
		return &Error{Retryable: true, Msg: "btcpay response decode: " + err.Error()}
	}
	return nil
}

func (b *BTCPay) speedPolicy(override string) string {
	if override != "" {
		return override
	}
	return b.SpeedPolicy
}
