// Package wechatpaymock emulates the 微信支付 APIv3 Native surface the
// payment service touches: Native prepay, out-trade-no query, request
// signature verification, signed responses and encrypted notifies. It
// exists so adapter and webhook tests can run the official-rail crypto
// end to end against self-generated keypairs.
package wechatpaymock

import (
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
	"sync"
	"time"
)

// Order is one Native order held by the mock.
type Order struct {
	OutTradeNo string
	TotalCents int64
	TradeState string // NOTPAY|SUCCESS|CLOSED
}

type Mock struct {
	mu     sync.Mutex
	orders map[string]*Order

	mchPub   *rsa.PublicKey
	wxPriv   *rsa.PrivateKey
	wxSerial string
	apiv3Key []byte
}

// New builds a mock that verifies merchant request signatures against
// mchPub and signs everything outbound with a freshly generated 微信支付
// keypair (serial "PUB_KEY_ID_MOCK").
func New(mchPub *rsa.PublicKey, apiv3Key string) (*Mock, error) {
	if len(apiv3Key) != 32 {
		return nil, errors.New("apiv3 key must be 32 bytes")
	}
	wxPriv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, err
	}
	return &Mock{
		orders:   map[string]*Order{},
		mchPub:   mchPub,
		wxPriv:   wxPriv,
		wxSerial: "PUB_KEY_ID_MOCK",
		apiv3Key: []byte(apiv3Key),
	}, nil
}

// WxPublicKeyPEM returns the mock 微信支付公钥 for verifier construction.
func (m *Mock) WxPublicKeyPEM() string {
	der, _ := x509.MarshalPKIXPublicKey(&m.wxPriv.PublicKey)
	return string(pem.EncodeToMemory(&pem.Block{Type: "PUBLIC KEY", Bytes: der}))
}

func (m *Mock) Serial() string { return m.wxSerial }

// SetPaid flips an order to SUCCESS so query/notify report payment.
func (m *Mock) SetPaid(outTradeNo string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if order, ok := m.orders[outTradeNo]; ok {
		order.TradeState = "SUCCESS"
	}
}

// Order returns a copy of the stored order (zero Order when missing).
func (m *Mock) Order(outTradeNo string) (Order, bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if order, ok := m.orders[outTradeNo]; ok {
		return *order, true
	}
	return Order{}, false
}

func (m *Mock) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /v3/pay/transactions/native", m.prepay)
	mux.HandleFunc("GET /v3/pay/transactions/out-trade-no/{out_trade_no}", m.query)
	return mux
}

func (m *Mock) prepay(w http.ResponseWriter, r *http.Request) {
	body, ok := m.verifyRequest(w, r)
	if !ok {
		return
	}
	var req struct {
		AppID      string `json:"appid"`
		MchID      string `json:"mchid"`
		OutTradeNo string `json:"out_trade_no"`
		NotifyURL  string `json:"notify_url"`
		Amount     struct {
			Total int64 `json:"total"`
		} `json:"amount"`
	}
	if err := json.Unmarshal(body, &req); err != nil || req.OutTradeNo == "" || req.Amount.Total <= 0 {
		m.fail(w, http.StatusBadRequest, "INVALID_REQUEST", "bad prepay body")
		return
	}
	if len(req.OutTradeNo) < 6 || len(req.OutTradeNo) > 32 {
		m.fail(w, http.StatusBadRequest, "INVALID_REQUEST", "out_trade_no must be 6-32 chars")
		return
	}
	m.mu.Lock()
	if _, exists := m.orders[req.OutTradeNo]; exists {
		m.mu.Unlock()
		m.fail(w, http.StatusForbidden, "OUT_TRADE_NO_USED", "out_trade_no already used")
		return
	}
	m.orders[req.OutTradeNo] = &Order{OutTradeNo: req.OutTradeNo, TotalCents: req.Amount.Total, TradeState: "NOTPAY"}
	m.mu.Unlock()
	m.signedJSON(w, http.StatusOK, map[string]any{
		"code_url": "weixin://wxpay/bizpayurl?pr=" + req.OutTradeNo,
	})
}

func (m *Mock) query(w http.ResponseWriter, r *http.Request) {
	if _, ok := m.verifyRequest(w, r); !ok {
		return
	}
	outTradeNo := r.PathValue("out_trade_no")
	m.mu.Lock()
	order, exists := m.orders[outTradeNo]
	var snapshot Order
	if exists {
		snapshot = *order
	}
	m.mu.Unlock()
	if !exists {
		m.fail(w, http.StatusNotFound, "ORDER_NOT_EXIST", "order does not exist")
		return
	}
	m.signedJSON(w, http.StatusOK, m.transactionBody(snapshot))
}

func (m *Mock) transactionBody(order Order) map[string]any {
	body := map[string]any{
		"out_trade_no": order.OutTradeNo,
		"trade_state":  order.TradeState,
		"amount":       map[string]any{"total": order.TotalCents, "payer_total": order.TotalCents, "currency": "CNY"},
	}
	if order.TradeState == "SUCCESS" {
		body["transaction_id"] = "4200" + order.OutTradeNo
	}
	return body
}

// Notify builds a verified+encrypted TRANSACTION.SUCCESS notify for the
// order: returns the Wechatpay-* headers and the JSON body to POST.
func (m *Mock) Notify(outTradeNo string) (map[string]string, []byte, error) {
	order, ok := m.Order(outTradeNo)
	if !ok {
		return nil, nil, fmt.Errorf("order %q not found", outTradeNo)
	}
	plaintext, err := json.Marshal(m.transactionBody(order))
	if err != nil {
		return nil, nil, err
	}
	nonce := make([]byte, 12)
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, err
	}
	nonceStr := hex.EncodeToString(nonce)[:12]
	block, err := aes.NewCipher(m.apiv3Key)
	if err != nil {
		return nil, nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}
	ciphertext := gcm.Seal(nil, []byte(nonceStr), plaintext, []byte("transaction"))
	body, err := json.Marshal(map[string]any{
		"id":            "evt-" + outTradeNo,
		"create_time":   time.Now().Format(time.RFC3339),
		"event_type":    "TRANSACTION.SUCCESS",
		"resource_type": "encrypt-resource",
		"summary":       "支付成功",
		"resource": map[string]any{
			"original_type":   "transaction",
			"algorithm":       "AEAD_AES_256_GCM",
			"ciphertext":      base64.StdEncoding.EncodeToString(ciphertext),
			"associated_data": "transaction",
			"nonce":           nonceStr,
		},
	})
	if err != nil {
		return nil, nil, err
	}
	timestamp, nonceHeader, signature, err := m.sign(body)
	if err != nil {
		return nil, nil, err
	}
	return map[string]string{
		"Wechatpay-Serial":    m.wxSerial,
		"Wechatpay-Timestamp": timestamp,
		"Wechatpay-Nonce":     nonceHeader,
		"Wechatpay-Signature": signature,
	}, body, nil
}

// verifyRequest checks the WECHATPAY2-SHA256-RSA2048 Authorization header
// against the merchant public key. Returns the raw body on success.
func (m *Mock) verifyRequest(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	auth := r.Header.Get("Authorization")
	const scheme = "WECHATPAY2-SHA256-RSA2048 "
	if !strings.HasPrefix(auth, scheme) {
		m.fail(w, http.StatusUnauthorized, "SIGN_ERROR", "missing authorization")
		return nil, false
	}
	fields := map[string]string{}
	for _, part := range strings.Split(strings.TrimPrefix(auth, scheme), ",") {
		key, value, ok := strings.Cut(strings.TrimSpace(part), "=")
		if ok {
			fields[key] = strings.Trim(value, `"`)
		}
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		m.fail(w, http.StatusBadRequest, "INVALID_REQUEST", "unreadable body")
		return nil, false
	}
	pathAndQuery := r.URL.Path
	if r.URL.RawQuery != "" {
		pathAndQuery += "?" + r.URL.RawQuery
	}
	message := r.Method + "\n" + pathAndQuery + "\n" + fields["timestamp"] + "\n" + fields["nonce_str"] + "\n" + string(body) + "\n"
	signature, err := base64.StdEncoding.DecodeString(fields["signature"])
	if err != nil {
		m.fail(w, http.StatusUnauthorized, "SIGN_ERROR", "signature not base64")
		return nil, false
	}
	digest := sha256.Sum256([]byte(message))
	if err := rsa.VerifyPKCS1v15(m.mchPub, crypto.SHA256, digest[:], signature); err != nil {
		m.fail(w, http.StatusUnauthorized, "SIGN_ERROR", "request signature mismatch")
		return nil, false
	}
	return body, true
}

func (m *Mock) signedJSON(w http.ResponseWriter, status int, payload any) {
	body, err := json.Marshal(payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	timestamp, nonce, signature, err := m.sign(body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Wechatpay-Serial", m.wxSerial)
	w.Header().Set("Wechatpay-Timestamp", timestamp)
	w.Header().Set("Wechatpay-Nonce", nonce)
	w.Header().Set("Wechatpay-Signature", signature)
	w.WriteHeader(status)
	_, _ = w.Write(body)
}

func (m *Mock) sign(body []byte) (timestamp, nonce, signature string, err error) {
	timestamp = strconv.FormatInt(time.Now().Unix(), 10)
	buf := make([]byte, 16)
	if _, err = rand.Read(buf); err != nil {
		return
	}
	nonce = hex.EncodeToString(buf)
	digest := sha256.Sum256([]byte(timestamp + "\n" + nonce + "\n" + string(body) + "\n"))
	raw, err := rsa.SignPKCS1v15(rand.Reader, m.wxPriv, crypto.SHA256, digest[:])
	if err != nil {
		return
	}
	signature = base64.StdEncoding.EncodeToString(raw)
	return
}

func (m *Mock) fail(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"code": code, "message": message})
}