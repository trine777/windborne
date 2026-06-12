// Package vmqmock is the V免签 mock server of ops_and_deploy §6.1:
// createOrder/getOrder/getState with programmable failures, plus a test
// trigger that pushes a really-signed GET notify to the payment service.
package vmqmock

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"sync"
	"time"
)

// Order is one provider-side order created via createOrder.
type Order struct {
	PayID       string `json:"payId"`
	OrderID     string `json:"orderId"`
	Type        string `json:"type"`
	Price       string `json:"price"`       // merchant price literal
	ReallyPrice string `json:"reallyPrice"` // shifted amount literal
	State       int    `json:"state"`       // -1|0|1|2 (vmq semantics)
	CreatedAt   int64  `json:"date"`
}

// Config is the programmable failure surface (§6.1 key behaviors).
type Config struct {
	// NextCreateMsg, when set, makes the next createOrder fail with
	// code=-1 and this msg (e.g. "监控端状态异常，请检查"), then resets.
	NextCreateMsg string `json:"next_create_msg"`
	// PriceShift is added to price to produce reallyPrice (e.g. "0.01").
	PriceShift string `json:"price_shift"`
	// MonitorState is what getState reports (1 online, 0 dead, -1 unbound).
	MonitorState int `json:"monitor_state"`
	// TimeoutMinutes is the timeOut field returned by createOrder.
	TimeoutMinutes int `json:"timeout_minutes"`
}

type Server struct {
	key        string
	webhookURL string // payment's GET /webhooks/wechat
	client     *http.Client

	mu     sync.Mutex
	cfg    Config
	orders map[string]*Order // by orderId
	byPay  map[string]*Order // by payId
	seq    int
}

func New(vmqKey, paymentWebhookURL string) *Server {
	return &Server{
		key:        vmqKey,
		webhookURL: paymentWebhookURL,
		client:     &http.Client{Timeout: 10 * time.Second},
		cfg:        Config{MonitorState: 1, TimeoutMinutes: 5},
		orders:     map[string]*Order{},
		byPay:      map[string]*Order{},
	}
}

func md5hex(s string) string {
	sum := md5.Sum([]byte(s))
	return hex.EncodeToString(sum[:])
}

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/createOrder", s.createOrder)
	mux.HandleFunc("/getOrder", s.getOrder)
	mux.HandleFunc("/getState", s.getState)
	mux.HandleFunc("/_test/config", s.testConfig)
	mux.HandleFunc("/_test/pay", s.testPay)
	mux.HandleFunc("/_test/orders", s.testOrders)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(200) })
	return mux
}

func reply(w http.ResponseWriter, code int, msg string, data any) {
	w.Header().Set("Content-Type", "application/json")
	// VMQ always answers HTTP 200; success is body code=1.
	json.NewEncoder(w).Encode(map[string]any{"code": code, "msg": msg, "data": data})
}

func (s *Server) createOrder(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		reply(w, -1, "参数错误", nil)
		return
	}
	payID := r.Form.Get("payId")
	param := r.Form.Get("param")
	typ := r.Form.Get("type")
	price := r.Form.Get("price")
	sign := r.Form.Get("sign")

	if payID == "" {
		reply(w, -1, "请传入商户订单号", nil)
		return
	}
	if md5hex(payID+param+typ+price+s.key) != sign {
		reply(w, -1, "签名错误", nil)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if msg := s.cfg.NextCreateMsg; msg != "" {
		s.cfg.NextCreateMsg = ""
		reply(w, -1, msg, nil)
		return
	}
	if s.cfg.MonitorState != 1 {
		reply(w, -1, "监控端状态异常，请检查", nil)
		return
	}
	if _, dup := s.byPay[payID]; dup {
		reply(w, -1, "商户订单号已存在", nil)
		return
	}

	really := price
	if s.cfg.PriceShift != "" {
		p, _ := strconv.ParseFloat(price, 64)
		d, _ := strconv.ParseFloat(s.cfg.PriceShift, 64)
		really = fmt.Sprintf("%.2f", p+d)
	}
	s.seq++
	o := &Order{
		PayID:       payID,
		OrderID:     fmt.Sprintf("%018d", s.seq),
		Type:        typ,
		Price:       price,
		ReallyPrice: really,
		State:       0,
		CreatedAt:   time.Now().Unix(),
	}
	s.orders[o.OrderID] = o
	s.byPay[payID] = o

	reply(w, 1, "成功", map[string]any{
		"payId": o.PayID, "orderId": o.OrderID, "payType": typ,
		"price": o.Price, "reallyPrice": o.ReallyPrice,
		"payUrl": "wxp://mock-" + o.OrderID, "isAuto": 0, "state": 0,
		"timeOut": s.cfg.TimeoutMinutes, "date": o.CreatedAt,
	})
}

func (s *Server) getOrder(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	o, ok := s.orders[r.URL.Query().Get("orderId")]
	timeout := s.cfg.TimeoutMinutes
	s.mu.Unlock()
	if !ok {
		reply(w, -1, "云端订单编号不存在", nil)
		return
	}
	reply(w, 1, "成功", map[string]any{
		"payId": o.PayID, "orderId": o.OrderID, "payType": o.Type,
		"price": o.Price, "reallyPrice": o.ReallyPrice,
		"payUrl": "wxp://mock-" + o.OrderID, "isAuto": 0, "state": o.State,
		"timeOut": timeout, "date": o.CreatedAt,
	})
}

func (s *Server) getState(w http.ResponseWriter, r *http.Request) {
	t := r.URL.Query().Get("t")
	if md5hex(t+s.key) != r.URL.Query().Get("sign") {
		reply(w, -1, "签名错误", nil)
		return
	}
	s.mu.Lock()
	state := s.cfg.MonitorState
	s.mu.Unlock()
	now := time.Now().Unix()
	reply(w, 1, "成功", map[string]any{
		"lastpay": now, "lastheart": now, "jkstate": state, "state": state,
	})
}

// testConfig (POST JSON Config) reprograms failure behavior; GET reads it.
func (s *Server) testConfig(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if r.Method == http.MethodPost {
		if err := json.NewDecoder(r.Body).Decode(&s.cfg); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
	}
	json.NewEncoder(w).Encode(s.cfg)
}

// testOrders lists provider-side orders so test drivers can discover the
// payId for a freshly created intent (newest first).
func (s *Server) testOrders(w http.ResponseWriter, _ *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]*Order, 0, len(s.orders))
	for _, o := range s.orders {
		out = append(out, o)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].OrderID > out[j].OrderID })
	json.NewEncoder(w).Encode(out)
}

// testPay simulates a user payment: marks the order paid and pushes the
// notify GET with a real md5 signature (test trigger of §6.1). Body:
// {"pay_id": "...", "paid_amount": "optional override", "tamper": bool,
//  "notify": bool (default true)}.
func (s *Server) testPay(w http.ResponseWriter, r *http.Request) {
	var req struct {
		PayID      string `json:"pay_id"`
		PaidAmount string `json:"paid_amount"`
		Tamper     bool   `json:"tamper"`
		Notify     *bool  `json:"notify"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	s.mu.Lock()
	o, ok := s.byPay[req.PayID]
	if ok {
		o.State = 2 // paid, notify pending
	}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "unknown payId", 404)
		return
	}

	really := o.ReallyPrice
	if req.PaidAmount != "" {
		really = req.PaidAmount
	}
	if req.Notify != nil && !*req.Notify {
		// Webhook-loss injection: order stays state=2 for the poller.
		w.WriteHeader(200)
		fmt.Fprint(w, `{"notified":false}`)
		return
	}

	sign := md5hex(o.PayID + "" + o.Type + o.Price + really + s.key)
	if req.Tamper {
		really = "0.01" // tampered after signing -> must fail verification
	}
	q := url.Values{}
	q.Set("payId", o.PayID)
	q.Set("param", "")
	q.Set("type", o.Type)
	q.Set("price", o.Price)
	q.Set("reallyPrice", really)
	q.Set("sign", sign)

	resp, err := s.client.Get(s.webhookURL + "?" + q.Encode())
	if err != nil {
		http.Error(w, err.Error(), 502)
		return
	}
	defer resp.Body.Close()
	body := make([]byte, 64)
	n, _ := resp.Body.Read(body)
	ok = string(body[:n]) == "success"
	s.mu.Lock()
	if ok {
		o.State = 1
	}
	s.mu.Unlock()
	json.NewEncoder(w).Encode(map[string]any{"notified": true, "accepted": ok})
}
