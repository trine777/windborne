package provider

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// VMQ is the V免签 HTTP adapter (payment_integration_spec §1).
type VMQ struct {
	BaseURL   string
	Key       string
	NotifyURL string // {PUBLIC_BASE_URL}/webhooks/wechat
	Client    *http.Client
}

func NewVMQ(baseURL, key, notifyURL string) *VMQ {
	return &VMQ{
		BaseURL:   strings.TrimRight(baseURL, "/"),
		Key:       key,
		NotifyURL: notifyURL,
		Client:    &http.Client{Timeout: 10 * time.Second},
	}
}

// vmqOrderData decodes the weakly-typed createOrder/getOrder data
// (§1.6: PHP echoes strings, Java emits numbers -> json.Number).
type vmqOrderData struct {
	PayID       string      `json:"payId"`
	OrderID     string      `json:"orderId"`
	PayType     json.Number `json:"payType"`
	Price       json.Number `json:"price"`
	ReallyPrice json.Number `json:"reallyPrice"`
	PayURL      string      `json:"payUrl"`
	IsAuto      json.Number `json:"isAuto"`
	State       json.Number `json:"state"`
	TimeOut     json.Number `json:"timeOut"`
	Date        json.Number `json:"date"`
}

type vmqResponse struct {
	Code json.Number     `json:"code"`
	Msg  string          `json:"msg"`
	Data json.RawMessage `json:"data"`
}

// CreateOrder posts /createOrder with sign=md5(payId+param+type+price+key)
// (param empty, type=1 wechat, isHtml=0, per-order notifyUrl).
func (v *VMQ) CreateOrder(ctx context.Context, payID, price string) (CreateOrderResult, error) {
	sign := md5Hex(payID + "" + "1" + price + v.Key)
	form := url.Values{}
	form.Set("payId", payID)
	form.Set("type", "1")
	form.Set("price", price)
	form.Set("sign", sign)
	form.Set("isHtml", "0")
	if v.NotifyURL != "" {
		form.Set("notifyUrl", v.NotifyURL)
	}

	data, err := v.do(ctx, http.MethodPost, "/createOrder", form)
	if err != nil {
		return CreateOrderResult{}, err
	}
	var order vmqOrderData
	if err := json.Unmarshal(data, &order); err != nil {
		return CreateOrderResult{}, &Error{Retryable: true, Msg: "createOrder data decode: " + err.Error()}
	}
	result := CreateOrderResult{
		ProviderOrderID: order.OrderID,
		ReallyPrice:     order.ReallyPrice.String(),
		PayURL:          order.PayURL,
	}
	if isAuto, err := order.IsAuto.Int64(); err == nil {
		result.IsAuto = int(isAuto)
	}
	created, errDate := order.Date.Int64()
	timeoutMin, errTimeout := order.TimeOut.Int64()
	if errDate == nil && errTimeout == nil {
		result.ExpiresAt = time.Unix(created, 0).UTC().Add(time.Duration(timeoutMin) * time.Minute)
	}
	if result.ReallyPrice == "" || result.PayURL == "" {
		return CreateOrderResult{}, &Error{Retryable: false, Msg: "createOrder response missing reallyPrice/payUrl"}
	}
	return result, nil
}

// GetOrder polls /getOrder?orderId= (no signature, §1.2).
func (v *VMQ) GetOrder(ctx context.Context, providerOrderID string) (OrderStatus, error) {
	form := url.Values{}
	form.Set("orderId", providerOrderID)
	data, err := v.do(ctx, http.MethodGet, "/getOrder?"+form.Encode(), nil)
	if err != nil {
		return OrderStatus{}, err
	}
	var order vmqOrderData
	if err := json.Unmarshal(data, &order); err != nil {
		return OrderStatus{}, &Error{Retryable: true, Msg: "getOrder data decode: " + err.Error()}
	}
	state, err := order.State.Int64()
	if err != nil {
		return OrderStatus{}, &Error{Retryable: true, Msg: "getOrder state not a number"}
	}
	return OrderStatus{State: int(state), ReallyPrice: order.ReallyPrice.String()}, nil
}

// NeedsCNYAmountLock: V免签 disambiguates payers by the CNY 尾差, so the
// (currency, locked_amount) held lock is required (payment_integration_spec
// §4.1).
func (v *VMQ) NeedsCNYAmountLock() bool { return true }

func (v *VMQ) CreateInvoice(context.Context, CreateInvoiceRequest) (CreateInvoiceResult, error) {
	return CreateInvoiceResult{}, &Error{Msg: "vmq adapter does not issue invoices"}
}

func (v *VMQ) GetInvoice(context.Context, string) (InvoiceStatus, error) {
	return InvoiceStatus{}, &Error{Msg: "vmq adapter does not read invoices"}
}

func (v *VMQ) do(ctx context.Context, method, path string, form url.Values) (json.RawMessage, error) {
	var req *http.Request
	var err error
	if form != nil {
		req, err = http.NewRequestWithContext(ctx, method, v.BaseURL+path, strings.NewReader(form.Encode()))
		if err == nil {
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		}
	} else {
		req, err = http.NewRequestWithContext(ctx, method, v.BaseURL+path, nil)
	}
	if err != nil {
		return nil, &Error{Retryable: false, Msg: err.Error()}
	}
	resp, err := v.client().Do(req)
	if err != nil {
		// Network timeout: retryable, but the order may exist upstream
		// (P5 residue is covered by notify -> late_after_expire).
		return nil, &Error{Retryable: true, Msg: "vmq request failed: " + err.Error()}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &Error{Retryable: true, Msg: fmt.Sprintf("vmq http status %d", resp.StatusCode)}
	}
	dec := json.NewDecoder(resp.Body)
	dec.UseNumber()
	var body vmqResponse
	if err := dec.Decode(&body); err != nil {
		return nil, &Error{Retryable: true, Msg: "vmq response decode: " + err.Error()}
	}
	if body.Code.String() != "1" {
		return nil, classifyVMQFailure(body.Msg)
	}
	return body.Data, nil
}

// classifyVMQFailure implements the §1.1 msg disposition matrix.
func classifyVMQFailure(msg string) *Error {
	switch {
	case strings.Contains(msg, "监控端状态异常"):
		return &Error{Retryable: false, Msg: "vmq monitor down: " + msg}
	case strings.Contains(msg, "订单超出负荷"):
		return &Error{Retryable: true, Msg: "vmq busy: " + msg}
	case strings.Contains(msg, "商户订单号已存在"):
		// Never retry with the same payId; caller bumps attempt.
		return &Error{Retryable: true, Msg: "vmq payId collision: " + msg}
	default:
		// Signature/parameter/config errors: not retryable.
		return &Error{Retryable: false, Msg: "vmq rejected: " + msg}
	}
}

func (v *VMQ) client() *http.Client {
	if v.Client != nil {
		return v.Client
	}
	return http.DefaultClient
}

func md5Hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}
