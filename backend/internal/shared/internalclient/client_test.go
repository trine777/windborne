package internalclient

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/windborne/backend/internal/shared/httpapi"
)

func TestPostSendsInternalTokenAndDecodesJSON(t *testing.T) {
	client := Client{BaseURL: "http://internal.local", InternalToken: "secret", HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.Header.Get("X-Internal-Token") != "secret" {
			t.Fatalf("X-Internal-Token = %q", r.Header.Get("X-Internal-Token"))
		}
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatalf("Decode request: %v", err)
		}
		payload, _ := json.Marshal(map[string]string{"echo": body["value"]})
		return jsonResponse(http.StatusOK, string(payload)), nil
	})}}

	var out map[string]string
	err := client.Post(context.Background(), "/test", map[string]string{"value": "ok"}, &out)
	if err != nil {
		t.Fatalf("Post: %v", err)
	}
	if out["echo"] != "ok" {
		t.Fatalf("out = %#v", out)
	}
}

func TestErrorDecodesSharedErrorBody(t *testing.T) {
	body, _ := json.Marshal(httpapi.ErrorBody{Error: httpapi.ErrorDetail{Code: "Forbidden", Message: "internal token required"}})
	client := Client{BaseURL: "http://internal.local", HTTPClient: &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		return jsonResponse(http.StatusForbidden, string(body)), nil
	})}}

	err := client.Get(context.Background(), "/test", nil)
	got, ok := err.(Error)
	if !ok {
		t.Fatalf("err = %T %[1]v, want Error", err)
	}
	if got.StatusCode != http.StatusForbidden || got.Code != "Forbidden" {
		t.Fatalf("decoded error = %#v", got)
	}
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
