package vmqmock

import (
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func sign(parts ...string) string {
	sum := md5.Sum([]byte(strings.Join(parts, "")))
	return hex.EncodeToString(sum[:])
}

func createOrder(t *testing.T, ts *httptest.Server, payID, price string) map[string]any {
	t.Helper()
	form := url.Values{}
	form.Set("payId", payID)
	form.Set("type", "1")
	form.Set("price", price)
	form.Set("sign", sign(payID, "", "1", price, "test-key"))
	resp, err := http.PostForm(ts.URL+"/createOrder", form)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	var body map[string]any
	json.NewDecoder(resp.Body).Decode(&body)
	return body
}

func TestCreateOrderSignAndDuplicate(t *testing.T) {
	ts := httptest.NewServer(New("test-key", "").Handler())
	defer ts.Close()

	body := createOrder(t, ts, "intent1-1", "600.00")
	if body["code"].(float64) != 1 {
		t.Fatalf("create failed: %v", body)
	}
	data := body["data"].(map[string]any)
	if data["reallyPrice"] != "600.00" {
		t.Fatalf("reallyPrice = %v", data["reallyPrice"])
	}

	// duplicate payId rejected
	body = createOrder(t, ts, "intent1-1", "600.00")
	if body["code"].(float64) != -1 || !strings.Contains(body["msg"].(string), "已存在") {
		t.Fatalf("expected duplicate rejection, got %v", body)
	}

	// bad signature rejected
	form := url.Values{}
	form.Set("payId", "intent2-1")
	form.Set("type", "1")
	form.Set("price", "1.00")
	form.Set("sign", "deadbeef")
	resp, _ := http.PostForm(ts.URL+"/createOrder", form)
	var bad map[string]any
	json.NewDecoder(resp.Body).Decode(&bad)
	resp.Body.Close()
	if bad["code"].(float64) != -1 {
		t.Fatalf("expected sign rejection, got %v", bad)
	}
}

func TestNotifyPushCarriesValidSignature(t *testing.T) {
	var gotQuery url.Values
	payment := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.Query()
		io.WriteString(w, "success")
	}))
	defer payment.Close()

	ts := httptest.NewServer(New("test-key", payment.URL+"/webhooks/wechat").Handler())
	defer ts.Close()

	createOrder(t, ts, "intent3-1", "88.00")
	resp, err := http.Post(ts.URL+"/_test/pay", "application/json",
		strings.NewReader(`{"pay_id":"intent3-1"}`))
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]any
	json.NewDecoder(resp.Body).Decode(&out)
	resp.Body.Close()
	if out["accepted"] != true {
		t.Fatalf("notify not accepted: %v", out)
	}

	want := sign(gotQuery.Get("payId"), gotQuery.Get("param"), gotQuery.Get("type"),
		gotQuery.Get("price"), gotQuery.Get("reallyPrice"), "test-key")
	if gotQuery.Get("sign") != want {
		t.Fatalf("notify signature mismatch: got %s want %s", gotQuery.Get("sign"), want)
	}
}
