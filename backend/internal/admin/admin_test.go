package admin

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/idem"
)

// --- fakes ---

type memStore struct {
	rows map[string]Feedback
}

func newMemStore() *memStore { return &memStore{rows: map[string]Feedback{}} }

func (m *memStore) Insert(_ context.Context, fb Feedback) error {
	m.rows[fb.ID] = fb
	return nil
}

func (m *memStore) Get(_ context.Context, id string) (Feedback, error) {
	fb, ok := m.rows[id]
	if !ok {
		return Feedback{}, ErrNotFound
	}
	return fb, nil
}

func (m *memStore) GetForAccount(_ context.Context, id, accountID string) (Feedback, error) {
	fb, ok := m.rows[id]
	if !ok || fb.AccountID != accountID {
		return Feedback{}, ErrNotFound
	}
	return fb, nil
}

func (m *memStore) ListByAccount(_ context.Context, accountID string, cursor *httpapi.Cursor, limit int) ([]Feedback, error) {
	var out []Feedback
	for _, fb := range m.rows {
		if fb.AccountID != accountID {
			continue
		}
		if cursor != nil && !lessThanCursor(fb, cursor) {
			continue
		}
		out = append(out, fb)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})
	if len(out) > limit+1 {
		out = out[:limit+1]
	}
	return out, nil
}

func (m *memStore) List(_ context.Context, status string, cursor *httpapi.Cursor, limit int) ([]Feedback, error) {
	var out []Feedback
	for _, fb := range m.rows {
		if status != "" && fb.Status != status {
			continue
		}
		if cursor != nil && !lessThanCursor(fb, cursor) {
			continue
		}
		out = append(out, fb)
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.After(out[j].CreatedAt)
		}
		return out[i].ID > out[j].ID
	})
	if len(out) > limit+1 {
		out = out[:limit+1]
	}
	return out, nil
}

func lessThanCursor(fb Feedback, c *httpapi.Cursor) bool {
	if fb.CreatedAt.Before(c.CreatedAt) {
		return true
	}
	return fb.CreatedAt.Equal(c.CreatedAt) && fb.ID < c.ID
}

func (m *memStore) UpdateStatus(_ context.Context, id, status, note string) (Feedback, error) {
	fb, ok := m.rows[id]
	if !ok {
		return Feedback{}, ErrNotFound
	}
	if !allowedTransitions[fb.Status][status] {
		return Feedback{}, fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, fb.Status, status)
	}
	fb.Status = status
	if note != "" {
		fb.AdminNote = note
	}
	fb.UpdatedAt = time.Now()
	m.rows[id] = fb
	return fb, nil
}

type memIdem struct {
	saved map[string][]byte
	hash  map[string]string
}

func newMemIdem() *memIdem {
	return &memIdem{saved: map[string][]byte{}, hash: map[string]string{}}
}

func (m *memIdem) Begin(_ context.Context, key, _, _, requestHash string) (bool, []byte, error) {
	if prior, ok := m.hash[key]; ok {
		if prior != requestHash {
			return false, nil, idem.ErrKeyConflict
		}
		return true, m.saved[key], nil
	}
	m.hash[key] = requestHash
	return false, nil, nil
}

func (m *memIdem) Complete(_ context.Context, key string, response any) error {
	raw, err := json.Marshal(response)
	if err != nil {
		return err
	}
	m.saved[key] = raw
	return nil
}

func (m *memIdem) Forget(_ context.Context, key string) error {
	if _, done := m.saved[key]; !done {
		delete(m.hash, key) // only release in-flight keys (no stored response)
	}
	return nil
}

type fakeProm struct {
	samples map[string][]PromSample
	err     error
}

func (f *fakeProm) Query(_ context.Context, query string) ([]PromSample, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.samples[query], nil
}

// --- helpers ---

const testAdminToken = "test-admin-token"

func newTestHandler(t *testing.T, prom PromQuerier) (*Handler, *memStore, http.Handler) {
	t.Helper()
	if prom == nil {
		prom = &fakeProm{err: fmt.Errorf("prometheus down")}
	}
	cfg := config.Config{
		Service:                config.ServiceAdmin,
		AdminToken:             testAdminToken,
		DeepSeekBaseURL:        "https://api.deepseek.com",
		DeepSeekModel:          "deepseek-v4-flash",
		DeepSeekKeys:           []string{"sk-test-aaaaaaaa1111", "sk-test-bbbbbbbb2222"},
		RelayMaxInflightPerKey: 4,
	}
	store := newMemStore()
	h := New(cfg, store, newMemIdem(), prom, nil)
	seq := 0
	h.newID = func() string {
		seq++
		return fmt.Sprintf("00000000-0000-0000-0000-%012d", seq)
	}
	mux := http.NewServeMux()
	h.Register(mux)
	return h, store, GuardAdmin(testAdminToken, mux)
}

func do(t *testing.T, handler http.Handler, method, path, body string, headers map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body == "" {
		reader = strings.NewReader("")
	} else {
		reader = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, reader)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}

func adminHeaders() map[string]string {
	return map[string]string{"X-Admin-Token": testAdminToken}
}

func testKeyHash(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:4])
}

func submitFeedback(t *testing.T, handler http.Handler, content string) string {
	t.Helper()
	return submitFeedbackAs(t, handler, "acc-1", content)
}

func submitFeedbackAs(t *testing.T, handler http.Handler, accountID, content string) string {
	t.Helper()
	rec := do(t, handler, http.MethodPost, "/v1/feedback",
		`{"content":"`+content+`"}`, map[string]string{"X-Account-Id": accountID})
	if rec.Code != http.StatusCreated {
		t.Fatalf("submit feedback: status = %d body=%s", rec.Code, rec.Body.String())
	}
	var resp struct {
		FeedbackID string `json:"feedback_id"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return resp.FeedbackID
}

// --- auth ---

func TestAdminEndpointsRequireAdminToken(t *testing.T) {
	_, _, handler := newTestHandler(t, nil)
	for _, path := range []string{"/admin/feedback", "/admin/llm/keys", "/admin/overview"} {
		if rec := do(t, handler, http.MethodGet, path, "", nil); rec.Code != http.StatusForbidden {
			t.Fatalf("%s without token: status = %d, want 403", path, rec.Code)
		}
		if rec := do(t, handler, http.MethodGet, path, "", map[string]string{"X-Admin-Token": "wrong"}); rec.Code != http.StatusForbidden {
			t.Fatalf("%s with wrong token: status = %d, want 403", path, rec.Code)
		}
	}
}

func TestEmptyConfiguredAdminTokenDeniesAll(t *testing.T) {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /admin/x", func(w http.ResponseWriter, r *http.Request) {})
	handler := GuardAdmin("", mux)
	if rec := do(t, handler, http.MethodGet, "/admin/x", "", map[string]string{"X-Admin-Token": ""}); rec.Code != http.StatusForbidden {
		t.Fatalf("empty configured token: status = %d, want 403", rec.Code)
	}
}

func TestUserJWTHeaderDoesNotGrantAdmin(t *testing.T) {
	_, _, handler := newTestHandler(t, nil)
	rec := do(t, handler, http.MethodGet, "/admin/feedback", "", map[string]string{
		"Authorization": "Bearer user-jwt",
		"X-Account-Id":  "acc-1",
	})
	if rec.Code != http.StatusForbidden {
		t.Fatalf("user credentials on /admin: status = %d, want 403", rec.Code)
	}
}

// --- feedback intake ---

func TestCreateFeedbackValidation(t *testing.T) {
	_, _, handler := newTestHandler(t, nil)
	cases := []struct {
		name, body string
		headers    map[string]string
		want       int
	}{
		{"missing account", `{"content":"hi"}`, nil, http.StatusUnauthorized},
		{"empty content", `{"content":"  "}`, map[string]string{"X-Account-Id": "a"}, http.StatusBadRequest},
		{"too long", `{"content":"` + strings.Repeat("x", 4001) + `"}`, map[string]string{"X-Account-Id": "a"}, http.StatusBadRequest},
		{"bad category", `{"content":"hi","category":"nope"}`, map[string]string{"X-Account-Id": "a"}, http.StatusBadRequest},
		{"long contact", `{"content":"hi","contact":"` + strings.Repeat("c", 201) + `"}`, map[string]string{"X-Account-Id": "a"}, http.StatusBadRequest},
		{"ok", `{"content":"hi","category":"bug","contact":"me@x.io"}`, map[string]string{"X-Account-Id": "a"}, http.StatusCreated},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := do(t, handler, http.MethodPost, "/v1/feedback", tc.body, tc.headers)
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d (body=%s)", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}

func TestCreateFeedbackIdempotentReplay(t *testing.T) {
	_, store, handler := newTestHandler(t, nil)
	headers := map[string]string{"X-Account-Id": "acc-1", "Idempotency-Key": "fk-1"}
	first := do(t, handler, http.MethodPost, "/v1/feedback", `{"content":"same"}`, headers)
	second := do(t, handler, http.MethodPost, "/v1/feedback", `{"content":"same"}`, headers)
	if first.Code != http.StatusCreated || second.Code != http.StatusCreated {
		t.Fatalf("statuses = %d/%d, want 201/201", first.Code, second.Code)
	}
	// Encoder adds a trailing newline on first write; replay writes raw bytes.
	if strings.TrimSpace(first.Body.String()) != strings.TrimSpace(second.Body.String()) {
		t.Fatalf("replay body mismatch: %s vs %s", first.Body.String(), second.Body.String())
	}
	if len(store.rows) != 1 {
		t.Fatalf("rows = %d, want 1 (no double insert)", len(store.rows))
	}
	conflict := do(t, handler, http.MethodPost, "/v1/feedback", `{"content":"different"}`, headers)
	if conflict.Code != http.StatusBadRequest {
		t.Fatalf("key reuse with different body: status = %d, want 400", conflict.Code)
	}
}

// --- admin feedback management ---

func TestFeedbackStatusTransitions(t *testing.T) {
	_, _, handler := newTestHandler(t, nil)
	id := submitFeedback(t, handler, "transition me")

	move := func(status string) *httptest.ResponseRecorder {
		return do(t, handler, http.MethodPost, "/admin/feedback/"+id+"/status",
			`{"status":"`+status+`","note":"n"}`, adminHeaders())
	}
	if rec := move("resolved"); rec.Code != http.StatusOK {
		t.Fatalf("new->resolved: status = %d", rec.Code)
	}
	if rec := move("new"); rec.Code != http.StatusConflict {
		t.Fatalf("resolved->new: status = %d, want 409", rec.Code)
	}
	if rec := move("triaged"); rec.Code != http.StatusOK {
		t.Fatalf("resolved->triaged reopen: status = %d", rec.Code)
	}
	if rec := do(t, handler, http.MethodPost, "/admin/feedback/missing/status",
		`{"status":"triaged"}`, adminHeaders()); rec.Code != http.StatusNotFound {
		t.Fatalf("missing id: status = %d, want 404", rec.Code)
	}
}

func TestListFeedbackPaginationAndFilter(t *testing.T) {
	h, store, handler := newTestHandler(t, nil)
	base := time.Date(2026, 6, 11, 12, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		fb := Feedback{
			ID:        fmt.Sprintf("00000000-0000-0000-0000-%012d", i+100),
			AccountID: "acc-1", Category: "general",
			Content: fmt.Sprintf("item %d", i), Status: "new",
			CreatedAt: base.Add(time.Duration(i) * time.Minute),
		}
		fb.UpdatedAt = fb.CreatedAt
		if err := store.Insert(context.Background(), fb); err != nil {
			t.Fatal(err)
		}
	}
	_ = h

	rec := do(t, handler, http.MethodGet, "/admin/feedback?limit=2", "", adminHeaders())
	if rec.Code != http.StatusOK {
		t.Fatalf("list: status = %d", rec.Code)
	}
	var page struct {
		Items  []Feedback `json:"items"`
		Cursor *string    `json:"cursor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.Cursor == nil {
		t.Fatalf("page = %d items cursor=%v, want 2 + cursor", len(page.Items), page.Cursor)
	}
	if !page.Items[0].CreatedAt.After(page.Items[1].CreatedAt) {
		t.Fatal("expected descending created_at order")
	}

	rec2 := do(t, handler, http.MethodGet, "/admin/feedback?limit=2&cursor="+*page.Cursor, "", adminHeaders())
	var page2 struct {
		Items []Feedback `json:"items"`
	}
	if err := json.Unmarshal(rec2.Body.Bytes(), &page2); err != nil {
		t.Fatal(err)
	}
	if len(page2.Items) == 0 || page2.Items[0].ID == page.Items[1].ID {
		t.Fatalf("cursor page overlaps or empty: %+v", page2.Items)
	}

	if rec := do(t, handler, http.MethodGet, "/admin/feedback?status=bogus", "", adminHeaders()); rec.Code != http.StatusBadRequest {
		t.Fatalf("bogus status filter: status = %d, want 400", rec.Code)
	}
	if rec := do(t, handler, http.MethodGet, "/admin/feedback?status=resolved", "", adminHeaders()); rec.Code != http.StatusOK {
		t.Fatalf("status filter: status = %d", rec.Code)
	} else {
		var filtered struct {
			Items []Feedback `json:"items"`
		}
		_ = json.Unmarshal(rec.Body.Bytes(), &filtered)
		if len(filtered.Items) != 0 {
			t.Fatalf("resolved filter = %d items, want 0", len(filtered.Items))
		}
	}
}

// --- user-side feedback read-back ---

func TestUserFeedbackEndpointsRequireAccountIdentity(t *testing.T) {
	_, _, handler := newTestHandler(t, nil)
	for _, path := range []string{"/v1/feedback", "/v1/feedback/some-id"} {
		if rec := do(t, handler, http.MethodGet, path, "", nil); rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s without identity: status = %d, want 401", path, rec.Code)
		}
	}
}

func TestUserFeedbackListOwnershipIsolation(t *testing.T) {
	_, _, handler := newTestHandler(t, nil)
	idA := submitFeedbackAs(t, handler, "acc-a", "from A")
	idB := submitFeedbackAs(t, handler, "acc-b", "from B")

	rec := do(t, handler, http.MethodGet, "/v1/feedback", "", map[string]string{"X-Account-Id": "acc-a"})
	if rec.Code != http.StatusOK {
		t.Fatalf("list: status = %d body=%s", rec.Code, rec.Body.String())
	}
	var page struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0]["id"] != idA {
		t.Fatalf("A's list = %+v, want exactly A's own row %s", page.Items, idA)
	}
	body := rec.Body.String()
	if strings.Contains(body, idB) {
		t.Fatalf("A's list leaks B's feedback: %s", body)
	}
	for _, field := range []string{"account_id", "contact", "admin_note"} {
		if strings.Contains(body, `"`+field+`"`) {
			t.Fatalf("user view leaks %q: %s", field, body)
		}
	}
}

func TestUserFeedbackDetailOwnershipAndReplyMapping(t *testing.T) {
	_, _, handler := newTestHandler(t, nil)
	id := submitFeedbackAs(t, handler, "acc-a", "where is my reply")

	// Cross-account access must be a plain 404 -- same shape as a
	// missing id, no existence leak.
	if rec := do(t, handler, http.MethodGet, "/v1/feedback/"+id, "", map[string]string{"X-Account-Id": "acc-b"}); rec.Code != http.StatusNotFound {
		t.Fatalf("foreign detail: status = %d, want 404", rec.Code)
	}
	if rec := do(t, handler, http.MethodGet, "/v1/feedback/missing", "", map[string]string{"X-Account-Id": "acc-b"}); rec.Code != http.StatusNotFound {
		t.Fatalf("missing detail: status = %d, want 404", rec.Code)
	}

	// Before any operator note, reply is omitted entirely.
	rec := do(t, handler, http.MethodGet, "/v1/feedback/"+id, "", map[string]string{"X-Account-Id": "acc-a"})
	if rec.Code != http.StatusOK {
		t.Fatalf("own detail: status = %d body=%s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), `"reply"`) {
		t.Fatalf("reply should be omitted while empty: %s", rec.Body.String())
	}

	if rec := do(t, handler, http.MethodPost, "/admin/feedback/"+id+"/status",
		`{"status":"resolved","note":"fixed in next release"}`, adminHeaders()); rec.Code != http.StatusOK {
		t.Fatalf("resolve: status = %d", rec.Code)
	}

	rec = do(t, handler, http.MethodGet, "/v1/feedback/"+id, "", map[string]string{"X-Account-Id": "acc-a"})
	var detail struct {
		Status string `json:"status"`
		Reply  string `json:"reply"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &detail); err != nil {
		t.Fatal(err)
	}
	if detail.Status != "resolved" || detail.Reply != "fixed in next release" {
		t.Fatalf("detail = %+v, want resolved + admin_note surfaced as reply", detail)
	}
	for _, field := range []string{"account_id", "contact", "admin_note"} {
		if strings.Contains(rec.Body.String(), `"`+field+`"`) {
			t.Fatalf("user view leaks %q: %s", field, rec.Body.String())
		}
	}
}

func TestUserFeedbackListPagination(t *testing.T) {
	_, store, handler := newTestHandler(t, nil)
	base := time.Date(2026, 6, 12, 9, 0, 0, 0, time.UTC)
	for i := 0; i < 5; i++ {
		fb := Feedback{
			ID:        fmt.Sprintf("00000000-0000-0000-0000-%012d", i+200),
			AccountID: "acc-a", Category: "general",
			Content: fmt.Sprintf("mine %d", i), Status: "new",
			CreatedAt: base.Add(time.Duration(i) * time.Minute),
		}
		fb.UpdatedAt = fb.CreatedAt
		if err := store.Insert(context.Background(), fb); err != nil {
			t.Fatal(err)
		}
	}
	// Another account's row must never appear on any page.
	other := Feedback{
		ID:        "00000000-0000-0000-0000-000000000299",
		AccountID: "acc-b", Category: "general",
		Content: "not yours", Status: "new",
		CreatedAt: base.Add(10 * time.Minute),
	}
	other.UpdatedAt = other.CreatedAt
	if err := store.Insert(context.Background(), other); err != nil {
		t.Fatal(err)
	}

	headers := map[string]string{"X-Account-Id": "acc-a"}
	rec := do(t, handler, http.MethodGet, "/v1/feedback?limit=2", "", headers)
	if rec.Code != http.StatusOK {
		t.Fatalf("page 1: status = %d", rec.Code)
	}
	var page struct {
		Items  []userFeedback `json:"items"`
		Cursor *string        `json:"cursor"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 2 || page.Cursor == nil {
		t.Fatalf("page 1 = %d items cursor=%v, want 2 + cursor", len(page.Items), page.Cursor)
	}
	if !page.Items[0].CreatedAt.After(page.Items[1].CreatedAt) {
		t.Fatal("expected descending created_at order")
	}

	seen := map[string]bool{page.Items[0].ID: true, page.Items[1].ID: true}
	cursor := page.Cursor
	for cursor != nil {
		rec = do(t, handler, http.MethodGet, "/v1/feedback?limit=2&cursor="+*cursor, "", headers)
		if rec.Code != http.StatusOK {
			t.Fatalf("next page: status = %d", rec.Code)
		}
		page.Items, page.Cursor = nil, nil // Unmarshal keeps absent fields
		if err := json.Unmarshal(rec.Body.Bytes(), &page); err != nil {
			t.Fatal(err)
		}
		for _, item := range page.Items {
			if seen[item.ID] {
				t.Fatalf("page overlap on %s", item.ID)
			}
			seen[item.ID] = true
		}
		cursor = page.Cursor
	}
	if len(seen) != 5 {
		t.Fatalf("walked %d rows, want 5", len(seen))
	}
	if seen[other.ID] {
		t.Fatal("pagination walk leaked another account's row")
	}

	if rec := do(t, handler, http.MethodGet, "/v1/feedback?cursor=!!!", "", headers); rec.Code != http.StatusBadRequest {
		t.Fatalf("invalid cursor: status = %d, want 400", rec.Code)
	}
}

// --- llm keys ---

func TestLLMKeysNeverLeakKeyMaterial(t *testing.T) {
	hash0 := testKeyHash("sk-test-aaaaaaaa1111")
	hash1 := testKeyHash("sk-test-bbbbbbbb2222")
	prom := &fakeProm{samples: map[string][]PromSample{
		`sum by (key_idx, key_hash) (relay_inflight)`: {
			{Labels: map[string]string{"key_idx": "0", "key_hash": hash0}, Value: 2},
			// Stale series for a previous key at idx=1 must not attach to
			// the current key when the hash differs.
			{Labels: map[string]string{"key_idx": "1", "key_hash": "deadbeef"}, Value: 99},
		},
		`sum by (key_idx, key_hash, code) (increase(relay_requests_total[1h]))`: {
			{Labels: map[string]string{"key_idx": "0", "key_hash": hash0, "code": "ok"}, Value: 41},
			{Labels: map[string]string{"key_idx": "1", "key_hash": hash1, "code": "429"}, Value: 3},
			{Labels: map[string]string{"key_idx": "1", "key_hash": hash1, "code": "401"}, Value: 1},
			{Labels: map[string]string{"key_idx": "1", "key_hash": "deadbeef", "code": "402"}, Value: 7},
		},
	}}
	_, _, handler := newTestHandler(t, prom)
	rec := do(t, handler, http.MethodGet, "/admin/llm/keys", "", adminHeaders())
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, secret := range []string{"sk-test-aaaaaaaa1111", "sk-test-bbbbbbbb2222", "sk-test"} {
		if strings.Contains(body, secret) {
			t.Fatalf("response leaks key material %q: %s", secret, body)
		}
	}
	var resp llmKeysResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if len(resp.Keys) != 2 {
		t.Fatalf("keys = %d, want 2", len(resp.Keys))
	}
	if resp.Keys[0].Tail4 != "1111" || resp.Keys[1].Tail4 != "2222" {
		t.Fatalf("tail4 = %q/%q", resp.Keys[0].Tail4, resp.Keys[1].Tail4)
	}
	if len(resp.Keys[0].Hash) != 8 {
		t.Fatalf("hash len = %d, want 8 hex chars", len(resp.Keys[0].Hash))
	}
	if resp.Keys[0].Inflight == nil || *resp.Keys[0].Inflight != 2 {
		t.Fatalf("inflight enrichment missing: %+v", resp.Keys[0])
	}
	if resp.Keys[1].Inflight != nil {
		t.Fatalf("stale hash-mismatched inflight sample attached to key 1: %+v", resp.Keys[1])
	}
	if resp.Keys[1].Requests1h["429"] != 3 {
		t.Fatalf("requests enrichment missing: %+v", resp.Keys[1])
	}
	if resp.Keys[1].Requests1h["402"] != 0 {
		t.Fatalf("hash-mismatched request sample attached to key 1: %+v", resp.Keys[1].Requests1h)
	}
	if resp.Keys[1].LastErrorCode != "401" {
		t.Fatalf("last_error_code = %q, want highest-severity recent code 401", resp.Keys[1].LastErrorCode)
	}
	if !resp.PrometheusOK {
		t.Fatal("prometheus_ok should be true")
	}
}

func TestLLMKeysDegradesWithoutPrometheus(t *testing.T) {
	_, _, handler := newTestHandler(t, nil) // fakeProm error
	rec := do(t, handler, http.MethodGet, "/admin/llm/keys", "", adminHeaders())
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (config view degrades, not fails)", rec.Code)
	}
	var resp llmKeysResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.PrometheusOK {
		t.Fatal("prometheus_ok should be false")
	}
	if len(resp.Keys) != 2 {
		t.Fatalf("keys = %d, want 2 (static view still served)", len(resp.Keys))
	}
}

// --- overview ---

func TestOverviewDegradesPerItem(t *testing.T) {
	_, _, handler := newTestHandler(t, nil) // all queries fail
	rec := do(t, handler, http.MethodGet, "/admin/overview", "", adminHeaders())
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 even with Prometheus down", rec.Code)
	}
	var resp overviewResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.PrometheusOK {
		t.Fatal("prometheus_ok should be false")
	}
	if len(resp.Groups) == 0 {
		t.Fatal("groups should still enumerate the catalogue")
	}
	for group, items := range resp.Groups {
		for _, item := range items {
			if item.Error == "" {
				t.Fatalf("%s/%s should carry an error", group, item.Name)
			}
		}
	}
}

func TestOverviewAgainstFakePrometheusHTTP(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/query" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"status":"success","data":{"resultType":"vector","result":[{"metric":{"service":"gateway"},"value":[1760000000,"1"]}]}}`))
	}))
	defer srv.Close()

	prom := NewPromClient(srv.URL)
	samples, err := prom.Query(context.Background(), "up")
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(samples) != 1 || samples[0].Value != 1 || samples[0].Labels["service"] != "gateway" {
		t.Fatalf("samples = %+v", samples)
	}

	cfg := config.Config{Service: config.ServiceAdmin, AdminToken: testAdminToken}
	h := New(cfg, newMemStore(), newMemIdem(), prom, nil)
	mux := http.NewServeMux()
	h.Register(mux)
	rec := do(t, GuardAdmin(testAdminToken, mux), http.MethodGet, "/admin/overview", "", adminHeaders())
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var resp overviewResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if !resp.PrometheusOK {
		t.Fatal("prometheus_ok should be true")
	}
	for _, item := range resp.Groups["services"] {
		if item.Name == "up" && (len(item.Samples) != 1 || item.Samples[0].Value != 1) {
			t.Fatalf("up samples = %+v", item.Samples)
		}
	}
}
