package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/windborne/backend/internal/commerce/domain"
	"github.com/windborne/backend/internal/commerce/repository"
	"github.com/windborne/backend/internal/commerce/usecase"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/service"
)

type fakePayments struct{}

func (fakePayments) CreateIntent(_ context.Context, orderNo, expectedAmount, provider string) (usecase.IntentResult, error) {
	pi := domain.PayInfo{
		PayAmount: expectedAmount,
		IsAuto:    1,
		ExpiresAt: time.Date(2026, 6, 11, 8, 30, 0, 0, time.UTC),
	}
	if provider == domain.ProviderWechatVMQ {
		pi.QR = "wxp://pay-" + orderNo
	} else {
		pi.CheckoutLink = "https://btcpay.example/i/" + orderNo
	}
	return usecase.IntentResult{IntentID: "11111111-2222-3333-4444-555555555555", PayInfo: pi}, nil
}

func testMux(t *testing.T) http.Handler {
	t.Helper()
	repo := repository.NewMemory()
	if err := repo.SeedProducts(context.Background(), usecase.SeedCatalogue()); err != nil {
		t.Fatalf("SeedProducts: %v", err)
	}
	now := time.Date(2026, 6, 11, 8, 0, 0, 0, time.UTC)
	svc := usecase.New(repo, fakePayments{}, nil, 35*time.Minute).WithClock(func() time.Time { return now })
	handler := New(svc, repository.NewMemoryIdem(), nil, nil)
	return service.NewMux(config.Config{Service: config.ServiceCommerce, InternalToken: "secret"}, func(mux *http.ServeMux, cfg config.Config) {
		handler.Register(mux)
	})
}

func postOrder(t *testing.T, mux http.Handler, body, idemKey string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/v1/orders", bytes.NewBufferString(body))
	req.Header.Set("X-Account-Id", "acct-1")
	if idemKey != "" {
		req.Header.Set("Idempotency-Key", idemKey)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func TestCreateOrderInvalidProviderReturnsValidationError(t *testing.T) {
	mux := testMux(t)
	rec := postOrder(t, mux, `{"product_id":"`+usecase.SeedCreditsPackID+`","provider":"bad"}`, "idem-x")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
	var body map[string]map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if body["error"]["code"] != "ValidationError" {
		t.Fatalf("error = %#v", body["error"])
	}
}

func TestRechargePreviewReturnsAuthoritativeQuote(t *testing.T) {
	mux := testMux(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/recharge/preview?amount=1000", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var q struct {
		AmountRMB     string `json:"amount_rmb"`
		Credits       int64  `json:"credits"`
		DiscountLabel string `json:"discount_label"`
		ForgeTimes    int64  `json:"forge_times"`
		USDTAmount    int64  `json:"usdt_amount"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &q); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if q.Credits != 153_846 || q.DiscountLabel != "6.5折" || q.ForgeTimes != 307 || q.USDTAmount != 166 {
		t.Fatalf("quote = %#v", q)
	}
}

func TestRechargePreviewRejectsTooSmall(t *testing.T) {
	mux := testMux(t)
	req := httptest.NewRequest(http.MethodGet, "/v1/recharge/preview?amount=4", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestCreateOrderCustomAmountAccepted(t *testing.T) {
	mux := testMux(t)
	rec := postOrder(t, mux, `{"product_id":"`+usecase.SeedCreditsPack100ID+`","provider":"wechat_vmq","amount":"888"}`, "idem-custom")
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d body=%s", rec.Code, rec.Body.String())
	}
	var created struct {
		Amount  string `json:"amount"`
		PayInfo struct {
			PayAmount string `json:"pay_amount"`
		} `json:"pay_info"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if created.Amount != "888.00" || created.PayInfo.PayAmount != "888.00" {
		t.Fatalf("created = %#v", created)
	}
}

func TestCreateOrderCustomAmountTooSmallRejected(t *testing.T) {
	mux := testMux(t)
	rec := postOrder(t, mux, `{"product_id":"`+usecase.SeedCreditsPack100ID+`","provider":"wechat_vmq","amount":"4.99"}`, "idem-small")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", rec.Code)
	}
}

func TestCreateOrderRequiresIdempotencyKey(t *testing.T) {
	mux := testMux(t)
	rec := postOrder(t, mux, `{"product_id":"`+usecase.SeedCreditsPackID+`","provider":"wechat_vmq"}`, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 (missing Idempotency-Key)", rec.Code)
	}
}

func TestOrderLifecycleHandlers(t *testing.T) {
	mux := testMux(t)
	createRec := postOrder(t, mux, `{"product_id":"`+usecase.SeedNailPackID+`","provider":"usdt_btcpay"}`, "idem-life")
	if createRec.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", createRec.Code, createRec.Body.String())
	}
	var created struct {
		OrderNo string `json:"order_no"`
		Status  string `json:"status"`
		PayInfo struct {
			CheckoutLink string `json:"checkout_link"`
		} `json:"pay_info"`
	}
	if err := json.Unmarshal(createRec.Body.Bytes(), &created); err != nil {
		t.Fatalf("Unmarshal create: %v", err)
	}
	if created.OrderNo == "" || created.Status != "placed" || created.PayInfo.CheckoutLink == "" {
		t.Fatalf("created = %#v", created)
	}

	markReq := httptest.NewRequest(http.MethodPost, "/internal/orders/"+created.OrderNo+"/mark-paid", bytes.NewBufferString(`{"paid_amount":"5000.00"}`))
	markReq.Header.Set("X-Internal-Token", "secret")
	markRec := httptest.NewRecorder()
	mux.ServeHTTP(markRec, markReq)
	if markRec.Code != http.StatusOK {
		t.Fatalf("mark status = %d body=%s", markRec.Code, markRec.Body.String())
	}

	assetReq := httptest.NewRequest(http.MethodGet, "/internal/orders/by-asset?account_id=acct-1&asset_ref=nail_packs/workshop-theory-pack-v1.tar.gz", nil)
	assetReq.Header.Set("X-Internal-Token", "secret")
	assetRec := httptest.NewRecorder()
	mux.ServeHTTP(assetRec, assetReq)
	if assetRec.Code != http.StatusOK {
		t.Fatalf("asset status = %d body=%s", assetRec.Code, assetRec.Body.String())
	}
	var asset struct {
		OrderNo string `json:"order_no"`
		Status  string `json:"status"`
	}
	if err := json.Unmarshal(assetRec.Body.Bytes(), &asset); err != nil {
		t.Fatalf("Unmarshal asset: %v", err)
	}
	if asset.OrderNo != created.OrderNo || asset.Status != domain.OrderStatusFulfilled {
		t.Fatalf("asset = %#v", asset)
	}

	// Owner mismatch is indistinguishable from missing.
	otherReq := httptest.NewRequest(http.MethodGet, "/v1/orders/"+created.OrderNo, nil)
	otherReq.Header.Set("X-Account-Id", "acct-2")
	otherRec := httptest.NewRecorder()
	mux.ServeHTTP(otherRec, otherReq)
	if otherRec.Code != http.StatusNotFound {
		t.Fatalf("foreign order status = %d, want 404", otherRec.Code)
	}
}

func TestCreateOrderIsIdempotentByHeader(t *testing.T) {
	mux := testMux(t)
	body := `{"product_id":"` + usecase.SeedCreditsPackID + `","provider":"wechat_vmq"}`
	firstRec := postOrder(t, mux, body, "idem-1")
	secondRec := postOrder(t, mux, body, "idem-1")
	if firstRec.Code != http.StatusCreated || secondRec.Code != http.StatusCreated {
		t.Fatalf("codes = %d/%d", firstRec.Code, secondRec.Code)
	}
	var first, second struct {
		OrderNo string `json:"order_no"`
	}
	if err := json.Unmarshal(firstRec.Body.Bytes(), &first); err != nil {
		t.Fatalf("Unmarshal first: %v", err)
	}
	if err := json.Unmarshal(secondRec.Body.Bytes(), &second); err != nil {
		t.Fatalf("Unmarshal second: %v", err)
	}
	if second.OrderNo != first.OrderNo {
		t.Fatalf("second order_no = %q, want %q", second.OrderNo, first.OrderNo)
	}

	// Same key with a different body is a client bug.
	conflictRec := postOrder(t, mux, `{"product_id":"`+usecase.SeedNailPackID+`","provider":"wechat_vmq"}`, "idem-1")
	if conflictRec.Code != http.StatusBadRequest {
		t.Fatalf("conflict status = %d, want 400", conflictRec.Code)
	}
}

func TestInternalOrdersReturnsItemsWithoutCursor(t *testing.T) {
	mux := testMux(t)
	rec := postOrder(t, mux, `{"product_id":"`+usecase.SeedCreditsPackID+`","provider":"wechat_vmq"}`, "idem-list")
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d body=%s", rec.Code, rec.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/internal/orders?account_id=acct-1&limit=10", nil)
	listReq.Header.Set("X-Internal-Token", "secret")
	listRec := httptest.NewRecorder()
	mux.ServeHTTP(listRec, listReq)
	if listRec.Code != http.StatusOK {
		t.Fatalf("list status = %d body=%s", listRec.Code, listRec.Body.String())
	}
	var body struct {
		Items  []map[string]any `json:"items"`
		Cursor string           `json:"cursor,omitempty"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &body); err != nil {
		t.Fatalf("Unmarshal list: %v", err)
	}
	if len(body.Items) != 1 {
		t.Fatalf("items len = %d", len(body.Items))
	}
	if body.Cursor != "" {
		t.Fatalf("cursor = %q, want empty", body.Cursor)
	}
}
