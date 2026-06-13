package provider

import (
	"bytes"
	"context"
	"crypto"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// WechatPay is the official 微信支付 APIv3 Native adapter (直连商户模式,
// 公钥模式验签). It serves the same CNY rail as the VMQ adapter behind the
// Adapter port: CreateOrder = POST /v3/pay/transactions/native (code_url),
// GetOrder = GET /v3/pay/transactions/out-trade-no/{id} (查单兜底).
//
// Crypto contract (https://pay.weixin.qq.com/doc/v3/merchant/4012791891):
//   - outbound requests sign method\nurl\ntimestamp\nnonce\nbody\n with the
//     merchant API certificate private key (RSA-SHA256 PKCS#1 v1.5);
//   - inbound responses/notifies verify timestamp\nnonce\nbody\n against
//     微信支付公钥 (serial "PUB_KEY_ID_..."), notify resource decrypts with
//     the APIv3 key (AES-256-GCM).
type WechatPay struct {
	BaseURL     string
	MchID       string
	AppID       string
	SerialNo    string // merchant API certificate serial (request signing)
	Description string // goods description shown in the user's bill
	NotifyURL   string // {PUBLIC_BASE_URL}/webhooks/wechatpay
	Expiry      time.Duration

	privateKey *rsa.PrivateKey
	verifier   *WechatVerifier // nil = skip response verification (tests)
	Client     *http.Client
	now        func() time.Time
}

// WechatPayConfig carries the WECHATPAY_* keys (config_reference §8).
type WechatPayConfig struct {
	BaseURL        string
	MchID          string
	AppID          string
	MchSerialNo    string
	MchPrivateKey  string // PEM or base64(PKCS#8/PKCS#1 DER)
	APIv3Key       string
	WxPubKey       string // 微信支付公钥, PEM or base64(PKIX DER)
	WxPubKeySerial string // "PUB_KEY_ID_..."
	Description    string
	NotifyURL      string
	Expiry         time.Duration
}

const wechatPayDefaultBaseURL = "https://api.mch.weixin.qq.com"

func NewWechatPay(cfg WechatPayConfig) (*WechatPay, error) {
	key, err := parseRSAPrivateKey(cfg.MchPrivateKey)
	if err != nil {
		return nil, fmt.Errorf("wechatpay merchant private key: %w", err)
	}
	verifier, err := NewWechatVerifier(cfg.WxPubKey, cfg.WxPubKeySerial, cfg.APIv3Key)
	if err != nil {
		return nil, err
	}
	baseURL := cfg.BaseURL
	if baseURL == "" {
		baseURL = wechatPayDefaultBaseURL
	}
	description := cfg.Description
	if description == "" {
		description = "windborne 数字商品"
	}
	expiry := cfg.Expiry
	if expiry <= 0 {
		expiry = 5 * time.Minute
	}
	return &WechatPay{
		BaseURL:     strings.TrimRight(baseURL, "/"),
		MchID:       cfg.MchID,
		AppID:       cfg.AppID,
		SerialNo:    cfg.MchSerialNo,
		Description: description,
		NotifyURL:   cfg.NotifyURL,
		Expiry:      expiry,
		privateKey:  key,
		verifier:    verifier,
		Client:      &http.Client{Timeout: 10 * time.Second},
		now:         time.Now,
	}, nil
}

// Verifier exposes the notify/response verifier for the webhook handler.
func (w *WechatPay) Verifier() *WechatVerifier { return w.verifier }

// CreateOrder places a Native order; payID is the out_trade_no (≤32 chars,
// charset [0-9A-Za-z_\-|*] — see usecase.cnyPayID) and price the exact CNY
// decimal string. The official rail charges the exact amount, so
// ReallyPrice echoes price unchanged (no V免签 尾差).
func (w *WechatPay) CreateOrder(ctx context.Context, payID, price string) (CreateOrderResult, error) {
	cents, err := CNYToCents(price)
	if err != nil {
		return CreateOrderResult{}, &Error{Retryable: false, Msg: "invalid CNY amount: " + err.Error()}
	}
	expiresAt := w.clock().UTC().Add(w.Expiry)
	body, err := json.Marshal(map[string]any{
		"appid":        w.AppID,
		"mchid":        w.MchID,
		"description":  w.Description,
		"out_trade_no": payID,
		"time_expire":  expiresAt.In(beijing).Format(time.RFC3339),
		"notify_url":   w.NotifyURL,
		"amount":       map[string]any{"total": cents, "currency": "CNY"},
	})
	if err != nil {
		return CreateOrderResult{}, &Error{Retryable: false, Msg: err.Error()}
	}
	raw, err := w.do(ctx, http.MethodPost, "/v3/pay/transactions/native", body)
	if err != nil {
		return CreateOrderResult{}, err
	}
	var resp struct {
		CodeURL string `json:"code_url"`
	}
	if err := json.Unmarshal(raw, &resp); err != nil || resp.CodeURL == "" {
		return CreateOrderResult{}, &Error{Retryable: false, Msg: "native prepay response missing code_url"}
	}
	return CreateOrderResult{
		ProviderOrderID: payID, // poll/close key = out_trade_no (transaction_id unknown until paid)
		ReallyPrice:     price,
		PayURL:          resp.CodeURL,
		IsAuto:          0, // official rail: amount is embedded in the QR, user never types it
		ExpiresAt:       expiresAt,
	}, nil
}

// GetOrder is the 查单兜底: query by out_trade_no and map trade_state onto
// the rail-neutral OrderStatus (paid = SUCCESS/REFUND, -1 = terminal
// non-payable, 0 = still payable).
func (w *WechatPay) GetOrder(ctx context.Context, providerOrderID string) (OrderStatus, error) {
	path := "/v3/pay/transactions/out-trade-no/" + providerOrderID + "?mchid=" + w.MchID
	raw, err := w.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return OrderStatus{}, err
	}
	var tx WechatTransaction
	if err := json.Unmarshal(raw, &tx); err != nil {
		return OrderStatus{}, &Error{Retryable: true, Msg: "query response decode: " + err.Error()}
	}
	status := OrderStatus{ReallyPrice: CentsToCNY(tx.Amount.Total)}
	switch tx.TradeState {
	case "SUCCESS", "REFUND":
		status.State = 1
	case "CLOSED", "REVOKED", "PAYERROR":
		status.State = -1
	default: // NOTPAY, USERPAYING, ACCEPT
		status.State = 0
	}
	return status, nil
}

// NeedsCNYAmountLock: the official Native rail identifies each order by
// out_trade_no, so it skips the V免签 (currency, locked_amount) held lock —
// concurrent same-amount intents no longer collide.
func (w *WechatPay) NeedsCNYAmountLock() bool { return false }

func (w *WechatPay) CreateInvoice(context.Context, CreateInvoiceRequest) (CreateInvoiceResult, error) {
	return CreateInvoiceResult{}, &Error{Msg: "wechatpay adapter does not issue invoices"}
}

func (w *WechatPay) GetInvoice(context.Context, string) (InvoiceStatus, error) {
	return InvoiceStatus{}, &Error{Msg: "wechatpay adapter does not read invoices"}
}

// WechatRefundResult is the v0.2 refund skeleton read-back subset.
type WechatRefundResult struct {
	RefundID string `json:"refund_id"`
	Status   string `json:"status"` // SUCCESS|CLOSED|PROCESSING|ABNORMAL
}

// Refund is the v0.2 退款骨架 (POST /v3/refund/domestic/refunds): wired and
// signed but not reachable from any HTTP route — refunds stay 人工 until
// the ops surface grows a refund action. Amounts are CNY decimal strings.
func (w *WechatPay) Refund(ctx context.Context, outTradeNo, outRefundNo, refundAmount, totalAmount, reason string) (WechatRefundResult, error) {
	refundCents, err := CNYToCents(refundAmount)
	if err != nil {
		return WechatRefundResult{}, &Error{Retryable: false, Msg: "invalid refund amount: " + err.Error()}
	}
	totalCents, err := CNYToCents(totalAmount)
	if err != nil {
		return WechatRefundResult{}, &Error{Retryable: false, Msg: "invalid total amount: " + err.Error()}
	}
	body, err := json.Marshal(map[string]any{
		"out_trade_no":  outTradeNo,
		"out_refund_no": outRefundNo,
		"reason":        reason,
		"amount": map[string]any{
			"refund":   refundCents,
			"total":    totalCents,
			"currency": "CNY",
		},
	})
	if err != nil {
		return WechatRefundResult{}, &Error{Retryable: false, Msg: err.Error()}
	}
	raw, err := w.do(ctx, http.MethodPost, "/v3/refund/domestic/refunds", body)
	if err != nil {
		return WechatRefundResult{}, err
	}
	var result WechatRefundResult
	if err := json.Unmarshal(raw, &result); err != nil {
		return WechatRefundResult{}, &Error{Retryable: false, Msg: "refund response decode: " + err.Error()}
	}
	return result, nil
}

// do signs and sends one APIv3 request, verifies the response signature
// (公钥模式) and classifies failures for the P5 retry discipline.
func (w *WechatPay) do(ctx context.Context, method, pathAndQuery string, body []byte) (json.RawMessage, error) {
	req, err := http.NewRequestWithContext(ctx, method, w.BaseURL+pathAndQuery, bytes.NewReader(body))
	if err != nil {
		return nil, &Error{Retryable: false, Msg: err.Error()}
	}
	timestamp := strconv.FormatInt(w.clock().Unix(), 10)
	nonce, err := randomNonce()
	if err != nil {
		return nil, &Error{Retryable: false, Msg: err.Error()}
	}
	message := method + "\n" + pathAndQuery + "\n" + timestamp + "\n" + nonce + "\n" + string(body) + "\n"
	signature, err := signRSASHA256(w.privateKey, message)
	if err != nil {
		return nil, &Error{Retryable: false, Msg: "request signing: " + err.Error()}
	}
	req.Header.Set("Authorization", fmt.Sprintf(
		`WECHATPAY2-SHA256-RSA2048 mchid="%s",nonce_str="%s",signature="%s",timestamp="%s",serial_no="%s"`,
		w.MchID, nonce, signature, timestamp, w.SerialNo))
	req.Header.Set("Accept", "application/json")
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := w.client().Do(req)
	if err != nil {
		// Network failure: retryable; the caller bumps the out_trade_no so a
		// possibly-created upstream order is never reused (§1.7 (b) analog).
		return nil, &Error{Retryable: true, Msg: "wechatpay request failed: " + err.Error()}
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, &Error{Retryable: true, Msg: "wechatpay response read: " + err.Error()}
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, classifyWechatFailure(resp.StatusCode, raw)
	}
	if w.verifier != nil {
		if err := w.verifier.VerifySignature(
			resp.Header.Get("Wechatpay-Serial"),
			resp.Header.Get("Wechatpay-Timestamp"),
			resp.Header.Get("Wechatpay-Nonce"),
			raw,
			resp.Header.Get("Wechatpay-Signature"),
		); err != nil {
			return nil, &Error{Retryable: true, Msg: "wechatpay response signature: " + err.Error()}
		}
	}
	return raw, nil
}

// classifyWechatFailure: 429/5xx and out_trade_no reuse retry with a fresh
// payId; other 4xx are config/parameter errors and never retried.
func classifyWechatFailure(status int, raw []byte) *Error {
	var body struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	}
	_ = json.Unmarshal(raw, &body)
	msg := fmt.Sprintf("wechatpay http %d %s: %s", status, body.Code, body.Message)
	switch {
	case status == http.StatusTooManyRequests || status >= 500:
		return &Error{Retryable: true, Msg: msg}
	case body.Code == "OUT_TRADE_NO_USED":
		// Never reuse the same out_trade_no; caller bumps the attempt.
		return &Error{Retryable: true, Msg: msg}
	default:
		return &Error{Retryable: false, Msg: msg}
	}
}

func (w *WechatPay) client() *http.Client {
	if w.Client != nil {
		return w.Client
	}
	return http.DefaultClient
}

func (w *WechatPay) clock() time.Time {
	if w.now != nil {
		return w.now()
	}
	return time.Now()
}

// WithClock pins time for tests.
func (w *WechatPay) WithClock(now func() time.Time) *WechatPay {
	w.now = now
	return w
}

// --- notify verification + decryption ---

// WechatVerifier verifies 微信支付公钥 signatures (responses + notifies)
// and decrypts notify resources with the APIv3 key.
type WechatVerifier struct {
	publicKey *rsa.PublicKey
	serialNo  string
	apiv3Key  []byte
	now       func() time.Time
}

const wechatNotifySkew = 5 * time.Minute

func NewWechatVerifier(pubKeyRaw, serialNo, apiv3Key string) (*WechatVerifier, error) {
	pub, err := parseRSAPublicKey(pubKeyRaw)
	if err != nil {
		return nil, fmt.Errorf("wechatpay public key: %w", err)
	}
	if len(apiv3Key) != 32 {
		return nil, errors.New("wechatpay APIv3 key must be exactly 32 bytes")
	}
	return &WechatVerifier{publicKey: pub, serialNo: serialNo, apiv3Key: []byte(apiv3Key), now: time.Now}, nil
}

// WithClock pins time for tests.
func (v *WechatVerifier) WithClock(now func() time.Time) *WechatVerifier {
	v.now = now
	return v
}

// VerifySignature checks serial match, ±5min timestamp skew and the
// RSA-SHA256 signature over timestamp\nnonce\nbody\n.
func (v *WechatVerifier) VerifySignature(serial, timestamp, nonce string, body []byte, signatureB64 string) error {
	if serial != v.serialNo {
		return fmt.Errorf("serial %q does not match configured %q", serial, v.serialNo)
	}
	ts, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return errors.New("invalid timestamp header")
	}
	if skew := v.now().UTC().Sub(time.Unix(ts, 0).UTC()); skew > wechatNotifySkew || skew < -wechatNotifySkew {
		return errors.New("timestamp outside acceptance window")
	}
	signature, err := base64.StdEncoding.DecodeString(signatureB64)
	if err != nil {
		return errors.New("signature is not valid base64")
	}
	digest := sha256.Sum256([]byte(timestamp + "\n" + nonce + "\n" + string(body) + "\n"))
	if err := rsa.VerifyPKCS1v15(v.publicKey, crypto.SHA256, digest[:], signature); err != nil {
		return errors.New("RSA signature mismatch")
	}
	return nil
}

// WechatNotifyHeaders carries the Wechatpay-* notify headers.
type WechatNotifyHeaders struct {
	Serial    string
	Timestamp string
	Nonce     string
	Signature string
}

// WechatTransaction is the decrypted notify/query transaction subset the
// settle path needs.
type WechatTransaction struct {
	OutTradeNo    string `json:"out_trade_no"`
	TransactionID string `json:"transaction_id"`
	TradeState    string `json:"trade_state"`
	Amount        struct {
		Total      int64 `json:"total"`
		PayerTotal int64 `json:"payer_total"`
	} `json:"amount"`
}

// WechatNotify is the verified + decrypted notify envelope.
type WechatNotify struct {
	EventType   string
	Transaction WechatTransaction
}

// VerifyNotify validates the signature headers, then decrypts the
// AES-256-GCM resource into the transaction payload.
func (v *WechatVerifier) VerifyNotify(headers WechatNotifyHeaders, body []byte) (WechatNotify, error) {
	if err := v.VerifySignature(headers.Serial, headers.Timestamp, headers.Nonce, body, headers.Signature); err != nil {
		return WechatNotify{}, err
	}
	var envelope struct {
		EventType    string `json:"event_type"`
		ResourceType string `json:"resource_type"`
		Resource     struct {
			Algorithm      string `json:"algorithm"`
			Ciphertext     string `json:"ciphertext"`
			AssociatedData string `json:"associated_data"`
			Nonce          string `json:"nonce"`
		} `json:"resource"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return WechatNotify{}, errors.New("notify body is not valid JSON")
	}
	notify := WechatNotify{EventType: envelope.EventType}
	if envelope.ResourceType != "encrypt-resource" {
		return notify, nil
	}
	plaintext, err := v.decrypt(envelope.Resource.AssociatedData, envelope.Resource.Nonce, envelope.Resource.Ciphertext)
	if err != nil {
		return WechatNotify{}, err
	}
	if err := json.Unmarshal(plaintext, &notify.Transaction); err != nil {
		return WechatNotify{}, errors.New("decrypted resource is not valid JSON")
	}
	return notify, nil
}

func (v *WechatVerifier) decrypt(associatedData, nonce, ciphertextB64 string) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(ciphertextB64)
	if err != nil {
		return nil, errors.New("ciphertext is not valid base64")
	}
	block, err := aes.NewCipher(v.apiv3Key)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	plaintext, err := gcm.Open(nil, []byte(nonce), ciphertext, []byte(associatedData))
	if err != nil {
		return nil, errors.New("resource decryption failed (check APIv3 key)")
	}
	return plaintext, nil
}

// --- money + crypto helpers ---

var beijing = time.FixedZone("CST", 8*3600)

// CNYToCents converts an exact ≤2dp CNY decimal string to 分 (the APIv3
// integer amount unit). Anything with sub-cent precision is rejected.
func CNYToCents(s string) (int64, error) {
	s = strings.TrimSpace(s)
	intPart, frac, _ := strings.Cut(s, ".")
	if intPart == "" || len(frac) > 2 {
		return 0, fmt.Errorf("amount %q is not a 2dp CNY value", s)
	}
	for len(frac) < 2 {
		frac += "0"
	}
	yuan, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil || yuan < 0 {
		return 0, fmt.Errorf("amount %q is not a 2dp CNY value", s)
	}
	cents, err := strconv.ParseInt(frac, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("amount %q is not a 2dp CNY value", s)
	}
	return yuan*100 + cents, nil
}

// CentsToCNY renders 分 as the canonical 2dp CNY decimal string.
func CentsToCNY(cents int64) string {
	sign := ""
	if cents < 0 {
		sign = "-"
		cents = -cents
	}
	return fmt.Sprintf("%s%d.%02d", sign, cents/100, cents%100)
}

func randomNonce() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func signRSASHA256(key *rsa.PrivateKey, message string) (string, error) {
	digest := sha256.Sum256([]byte(message))
	signature, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(signature), nil
}

// parseRSAPrivateKey accepts PEM or base64(DER) in PKCS#8 or PKCS#1,
// mirroring the shared/auth key-loading convention.
func parseRSAPrivateKey(raw string) (*rsa.PrivateKey, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("private key is required")
	}
	der := []byte(raw)
	if block, _ := pem.Decode([]byte(raw)); block != nil {
		der = block.Bytes
	} else {
		decoded, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, errors.New("private key is neither PEM nor base64 DER")
		}
		der = decoded
	}
	if parsed, err := x509.ParsePKCS8PrivateKey(der); err == nil {
		key, ok := parsed.(*rsa.PrivateKey)
		if !ok {
			return nil, errors.New("private key is not RSA")
		}
		return key, nil
	}
	if key, err := x509.ParsePKCS1PrivateKey(der); err == nil {
		return key, nil
	}
	return nil, errors.New("private key is not valid PKCS#8/PKCS#1 RSA")
}

func parseRSAPublicKey(raw string) (*rsa.PublicKey, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, errors.New("public key is required")
	}
	der := []byte(raw)
	if block, _ := pem.Decode([]byte(raw)); block != nil {
		der = block.Bytes
	} else {
		decoded, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return nil, errors.New("public key is neither PEM nor base64 DER")
		}
		der = decoded
	}
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, errors.New("public key is not valid PKIX")
	}
	pub, ok := parsed.(*rsa.PublicKey)
	if !ok {
		return nil, errors.New("public key is not RSA")
	}
	return pub, nil
}
