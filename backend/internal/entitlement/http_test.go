package entitlement

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/windborne/backend/internal/shared/bus"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/internalclient"
	"github.com/windborne/backend/internal/shared/objectstore"
	"github.com/windborne/backend/internal/shared/service"
)

func TestGrantIsIdempotentByAccountKindRef(t *testing.T) {
	env := newTestEnv(t)
	body := []byte(`{"account_id":"acct_1","kind":"asset","ref":"asset_1"}`)

	first := doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant", body)
	if first.Code != http.StatusOK {
		t.Fatalf("first grant status = %d body = %s", first.Code, first.Body.String())
	}

	second := doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant", body)
	if second.Code != http.StatusOK {
		t.Fatalf("second grant status = %d body = %s", second.Code, second.Body.String())
	}

	var firstBody, secondBody entitlementResponse
	decode(t, first, &firstBody)
	decode(t, second, &secondBody)
	if firstBody.ID != secondBody.ID {
		t.Fatalf("grant replay ID = %q, want %q", secondBody.ID, firstBody.ID)
	}

	list := doInternal(t, env.mux, http.MethodGet, "/internal/entitlements?account_id=acct_1", nil)
	var listBody struct {
		Items []libraryEntitlement `json:"items"`
	}
	decode(t, list, &listBody)
	if len(listBody.Items) != 1 {
		t.Fatalf("entitlement list length = %d, want 1", len(listBody.Items))
	}

	// AssetGranted must be emitted exactly once (replay = no event).
	if got := countEvents(env.repo, "AssetGranted"); got != 1 {
		t.Fatalf("AssetGranted events = %d, want 1", got)
	}
}

func TestDownloadRequiresActiveEntitlement(t *testing.T) {
	env := newTestEnv(t)
	env.commerce.found = true
	env.commerce.status = "paid"

	doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant", []byte(`{"account_id":"acct_1","kind":"asset","ref":"asset_1"}`))

	allowed := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/assets/asset_1/download", nil)
	req.Header.Set("X-Account-Id", "acct_1")
	env.mux.ServeHTTP(allowed, req)
	if allowed.Code != http.StatusOK {
		t.Fatalf("download with entitlement status = %d body = %s", allowed.Code, allowed.Body.String())
	}
	var downloaded downloadResponse
	decode(t, allowed, &downloaded)
	if downloaded.SignedURL == "" || downloaded.ExpiresAt.IsZero() {
		t.Fatalf("download response missing signed URL or expiry: %#v", downloaded)
	}

	logResp := doInternal(t, env.mux, http.MethodGet, "/internal/access-log?account_id=acct_1", nil)
	var logBody struct {
		Items []accessLogItem `json:"items"`
	}
	decode(t, logResp, &logBody)
	if len(logBody.Items) != 1 || logBody.Items[0].AssetRef != "asset_1" {
		t.Fatalf("access log = %#v, want one asset_1 entry", logBody.Items)
	}
	if env.commerce.calls != 0 {
		t.Fatalf("commerce orders calls = %d, want 0 for active entitlement", env.commerce.calls)
	}
	if got := countEvents(env.repo, "AssetAccessIssued"); got != 1 {
		t.Fatalf("AssetAccessIssued events = %d, want 1", got)
	}
}

func TestDownloadPaidOrderInFlightReturnsAccepted(t *testing.T) {
	env := newTestEnv(t)
	env.commerce.found = true
	env.commerce.status = "paid"

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/assets/asset_1/download", nil)
	req.Header.Set("X-Account-Id", "acct_1")
	env.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusAccepted {
		t.Fatalf("download paid order in flight status = %d body = %s", rec.Code, rec.Body.String())
	}
	if rec.Header().Get("Retry-After") != "3" {
		t.Fatalf("Retry-After = %q, want 3", rec.Header().Get("Retry-After"))
	}
	var body map[string]map[string]any
	decode(t, rec, &body)
	if body["error"]["code"] != "DownloadPending" {
		t.Fatalf("error code = %#v, want DownloadPending", body["error"])
	}
}

func TestDownloadWithoutEntitlementOrPaidOrderReturnsForbidden(t *testing.T) {
	env := newTestEnv(t)

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/assets/asset_1/download", nil)
	req.Header.Set("X-Account-Id", "acct_1")
	env.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("download without entitlement/order status = %d body = %s", rec.Code, rec.Body.String())
	}
	var body map[string]map[string]any
	decode(t, rec, &body)
	if body["error"]["code"] != "AssetNotEntitled" {
		t.Fatalf("error code = %#v, want AssetNotEntitled", body["error"])
	}
}

func TestDownloadActiveEntitlementMissingBlobReturnsAssetGone(t *testing.T) {
	env := newTestEnv(t)
	doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant", []byte(`{"account_id":"acct_1","kind":"asset","ref":"asset_gone"}`))

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/assets/asset_gone/download", nil)
	req.Header.Set("X-Account-Id", "acct_1")
	env.mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusGone {
		t.Fatalf("status = %d, want 410; body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]map[string]any
	decode(t, rec, &body)
	if body["error"]["code"] != "AssetGone" {
		t.Fatalf("error code = %#v, want AssetGone", body["error"])
	}
	if got := countEvents(env.repo, "AssetAccessIssued"); got != 0 {
		t.Fatalf("AssetAccessIssued events = %d, want 0 on AssetGone", got)
	}
}

func TestDownloadObjectStoreFailureReturnsServiceUnavailable(t *testing.T) {
	repo := NewMemoryRepository()
	svc := NewService(repo, failingStore{}, nil, nil, time.Hour)
	mux := service.NewMux(config.Config{Service: config.ServiceEntitlement, InternalToken: "secret"},
		InstallRoutes(svc, fakeOutboxStats{}, nil))

	if _, err := svc.Grant(context.Background(), "acct_1", KindAsset, "asset_1"); err != nil {
		t.Fatalf("grant: %v", err)
	}

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/v1/assets/asset_1/download", nil)
	req.Header.Set("X-Account-Id", "acct_1")
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503; body=%s", rec.Code, rec.Body.String())
	}
	var body map[string]map[string]any
	decode(t, rec, &body)
	if body["error"]["code"] != "ObjectStoreUnavailable" {
		t.Fatalf("error code = %#v, want ObjectStoreUnavailable", body["error"])
	}
}

func TestCheckUsesXAccountID(t *testing.T) {
	env := newTestEnv(t)
	doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant", []byte(`{"account_id":"acct_1","kind":"asset","ref":"asset_1"}`))

	req := httptest.NewRequest(http.MethodGet, "/v1/entitlements/check?kind=asset&ref=asset_1", nil)
	req.Header.Set("X-Account-Id", "acct_2")
	rec := httptest.NewRecorder()
	env.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("check status = %d body = %s", rec.Code, rec.Body.String())
	}
	var body checkResponse
	decode(t, rec, &body)
	if body.Active {
		t.Fatal("check returned active for a different account")
	}

	req = httptest.NewRequest(http.MethodGet, "/v1/entitlements/check?kind=asset&ref=asset_1", nil)
	req.Header.Set("X-Account-Id", "acct_1")
	rec = httptest.NewRecorder()
	env.mux.ServeHTTP(rec, req)
	var owner struct {
		Active   bool `json:"active"`
		Validity any  `json:"validity"`
	}
	decode(t, rec, &owner)
	if !owner.Active {
		t.Fatal("check returned inactive for the owner")
	}
	if owner.Validity != nil {
		t.Fatalf("asset validity = %#v, want absent/null (perpetual)", owner.Validity)
	}
}

func TestListEntitlementsPagesWithCursor(t *testing.T) {
	env := newTestEnv(t)
	for _, ref := range []string{"asset_a", "asset_b", "asset_c"} {
		doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant",
			[]byte(`{"account_id":"acct_1","kind":"asset","ref":"`+ref+`"}`))
	}

	first := doInternal(t, env.mux, http.MethodGet, "/internal/entitlements?account_id=acct_1&limit=2", nil)
	var firstPage struct {
		Items  []libraryEntitlement `json:"items"`
		Cursor string               `json:"cursor"`
	}
	decode(t, first, &firstPage)
	if len(firstPage.Items) != 2 || firstPage.Cursor == "" {
		t.Fatalf("first page = %d items cursor=%q, want 2 items + cursor", len(firstPage.Items), firstPage.Cursor)
	}

	second := doInternal(t, env.mux, http.MethodGet, "/internal/entitlements?account_id=acct_1&limit=2&cursor="+firstPage.Cursor, nil)
	var secondPage struct {
		Items  []libraryEntitlement `json:"items"`
		Cursor string               `json:"cursor"`
	}
	decode(t, second, &secondPage)
	if len(secondPage.Items) != 1 || secondPage.Cursor != "" {
		t.Fatalf("second page = %d items cursor=%q, want 1 item + no cursor", len(secondPage.Items), secondPage.Cursor)
	}
	seen := map[string]bool{}
	for _, item := range append(firstPage.Items, secondPage.Items...) {
		seen[item.AssetRef] = true
	}
	if len(seen) != 3 {
		t.Fatalf("pages overlap or drop items: %#v", seen)
	}
}

func TestOpsReSignURLRerunsEntitlementPredicate(t *testing.T) {
	env := newTestEnv(t)
	doInternal(t, env.mux, http.MethodPost, "/internal/entitlements/grant", []byte(`{"account_id":"acct_1","kind":"asset","ref":"asset_1"}`))

	// Missing note -> ValidationError.
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/internal/ops/assets/asset_1/re-sign-url",
		strings.NewReader(`{"account_id":"acct_1"}`))
	req.Header.Set("X-Internal-Token", "secret")
	env.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("missing note status = %d, want 400", rec.Code)
	}

	// No entitlement -> the predicate is re-run, not bypassed.
	rec = httptest.NewRecorder()
	req = httptest.NewRequest(http.MethodPost, "/internal/ops/assets/asset_1/re-sign-url",
		strings.NewReader(`{"account_id":"acct_other","note":"support ticket 42"}`))
	req.Header.Set("X-Internal-Token", "secret")
	env.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("non-entitled re-sign status = %d, want 403; body=%s", rec.Code, rec.Body.String())
	}

	// Active entitlement -> signed URL.
	resp := doInternal(t, env.mux, http.MethodPost, "/internal/ops/assets/asset_1/re-sign-url",
		[]byte(`{"account_id":"acct_1","note":"support ticket 42"}`))
	var signed downloadResponse
	decode(t, resp, &signed)
	if signed.SignedURL == "" {
		t.Fatalf("re-sign response missing signed_url: %s", resp.Body.String())
	}
}

func TestOpsOutboxReportsStats(t *testing.T) {
	env := newTestEnv(t)
	resp := doInternal(t, env.mux, http.MethodGet, "/internal/ops/outbox", nil)
	var body struct {
		Service     string `json:"service"`
		UnsentCount int64  `json:"unsent_count"`
		OldestAge   int64  `json:"oldest_unsent_age_seconds"`
	}
	decode(t, resp, &body)
	if body.Service != "entitlement" || body.UnsentCount != 2 || body.OldestAge != 90 {
		t.Fatalf("outbox stats = %#v, want service=entitlement unsent=2 oldest=90", body)
	}
}

func TestHandleOrderFulfilledGrantsOnlyFileKindIdempotently(t *testing.T) {
	env := newTestEnv(t)
	assetRef := "asset_1"

	fileEvent := orderFulfilledEnvelope(t, "evt-1", "acct_1", "file", &assetRef)
	if err := env.svc.HandleOrderFulfilled(context.Background(), fileEvent); err != nil {
		t.Fatalf("file event: %v", err)
	}
	// Replay: idempotent no-op, no second AssetGranted.
	if err := env.svc.HandleOrderFulfilled(context.Background(), fileEvent); err != nil {
		t.Fatalf("file event replay: %v", err)
	}
	if got := countEvents(env.repo, "AssetGranted"); got != 1 {
		t.Fatalf("AssetGranted events = %d, want 1", got)
	}

	// kind=credits is account's fulfilment exit: ignored, no grant.
	creditsEvent := orderFulfilledEnvelope(t, "evt-2", "acct_1", "credits", nil)
	if err := env.svc.HandleOrderFulfilled(context.Background(), creditsEvent); err != nil {
		t.Fatalf("credits event: %v", err)
	}
	ents, err := env.repo.ListEntitlements(context.Background(), "acct_1", nil, 10)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(ents) != 1 {
		t.Fatalf("entitlements = %d, want 1", len(ents))
	}

	// kind=file without asset_ref is malformed -> error (NAK/park path).
	bad := orderFulfilledEnvelope(t, "evt-3", "acct_1", "file", nil)
	if err := env.svc.HandleOrderFulfilled(context.Background(), bad); err == nil {
		t.Fatal("malformed file event did not error")
	}
}

func TestCommerceOrdersClientMapsNotFoundToNoPaidOrder(t *testing.T) {
	client := NewCommerceOrdersClient(internalclient.Client{
		BaseURL:       "http://commerce.local",
		InternalToken: "secret",
		HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.Header.Get("X-Internal-Token") != "secret" {
				t.Fatalf("internal token = %q", r.Header.Get("X-Internal-Token"))
			}
			if r.URL.Path != "/internal/orders/by-asset" || r.URL.Query().Get("account_id") != "acct_1" || r.URL.Query().Get("asset_ref") != "asset_1" {
				t.Fatalf("unexpected URL %s?%s", r.URL.Path, r.URL.RawQuery)
			}
			body, _ := json.Marshal(httpapi.ErrorBody{Error: httpapi.ErrorDetail{Code: "ErrNotFound", Message: "not found"}})
			return jsonResponse(http.StatusNotFound, string(body)), nil
		})},
	})
	found, status, paidAt, err := client.PaidOrderByAsset(context.Background(), "acct_1", "asset_1")
	if err != nil {
		t.Fatalf("PaidOrderByAsset: %v", err)
	}
	if found || status != "" || paidAt != nil {
		t.Fatalf("result = found:%v status:%q paidAt:%v, want empty", found, status, paidAt)
	}
}

// ---- test fixtures ----

type testEnv struct {
	mux      http.Handler
	svc      *Service
	repo     *MemoryRepository
	store    *objectstore.Memory
	commerce *fakeCommerceOrders
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	repo := NewMemoryRepository()
	store := objectstore.NewMemory()
	for _, key := range []string{"asset_1", "asset_a", "asset_b", "asset_c"} {
		if err := store.Put(context.Background(), key, []byte("blob"), "application/octet-stream"); err != nil {
			t.Fatalf("seed blob: %v", err)
		}
	}
	commerce := &fakeCommerceOrders{}
	svc := NewService(repo, store, commerce, nil, time.Hour)
	base := time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)
	tick := 0
	svc.SetClockForTest(func() time.Time {
		tick++
		return base.Add(time.Duration(tick) * time.Second)
	})
	mux := service.NewMux(config.Config{Service: config.ServiceEntitlement, InternalToken: "secret"},
		InstallRoutes(svc, fakeOutboxStats{unsent: 2, oldest: 90 * time.Second}, nil))
	return &testEnv{mux: mux, svc: svc, repo: repo, store: store, commerce: commerce}
}

func countEvents(repo *MemoryRepository, eventType string) int {
	count := 0
	for _, event := range repo.Events() {
		if event.Type == eventType {
			count++
		}
	}
	return count
}

func orderFulfilledEnvelope(t *testing.T, eventID, accountID, kind string, assetRef *string) bus.Envelope {
	t.Helper()
	payload := map[string]any{"account_id": accountID, "kind": kind, "ref": "WB123"}
	if assetRef != nil {
		payload["asset_ref"] = *assetRef
	}
	raw, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	return bus.Envelope{EventID: eventID, EventType: "OrderFulfilled", Payload: raw}
}

func doInternal(t *testing.T, handler http.Handler, method string, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, path, bytes.NewReader(body))
	req.Header.Set("X-Internal-Token", "secret")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	handler.ServeHTTP(rec, req)
	if rec.Code >= 400 {
		t.Fatalf("%s %s status = %d body = %s", method, path, rec.Code, rec.Body.String())
	}
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder, out any) {
	t.Helper()
	if err := json.NewDecoder(rec.Body).Decode(out); err != nil {
		t.Fatalf("decode response: %v body=%s", err, rec.Body.String())
	}
}

type fakeCommerceOrders struct {
	found  bool
	status string
	paidAt *time.Time
	err    error
	calls  int
}

func (f *fakeCommerceOrders) PaidOrderByAsset(ctx context.Context, accountID string, assetRef string) (bool, string, *time.Time, error) {
	f.calls++
	if f.err != nil {
		return false, "", nil, f.err
	}
	return f.found, f.status, f.paidAt, nil
}

type fakeOutboxStats struct {
	unsent int64
	oldest time.Duration
}

func (f fakeOutboxStats) Stats(context.Context) (int64, time.Duration, error) {
	return f.unsent, f.oldest, nil
}

type failingStore struct{}

func (failingStore) SignGetURL(context.Context, string, time.Duration) (string, error) {
	return "", errors.New("object store down")
}

func (failingStore) Put(context.Context, string, []byte, string) error {
	return errors.New("object store down")
}

func (failingStore) Head(context.Context, string) (bool, error) {
	return false, errors.New("object store down")
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
