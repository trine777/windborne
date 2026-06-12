package objectstore

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

// Presigning is pure local computation (SigV4 over host+path+query), so these
// tests run without a live MinIO: they pin the §7.5 contract that the signed
// URL carries the public endpoint while data operations keep the internal one.

func TestSignGetURLUsesPublicEndpoint(t *testing.T) {
	m, err := NewMinIO("http://minio:9000", "https://storage.example.com", "ak", "sk", "windborne-artifacts")
	if err != nil {
		t.Fatalf("NewMinIO: %v", err)
	}

	signed, err := m.SignGetURL(context.Background(), "assets/sample-nail-pack", 10*time.Minute)
	if err != nil {
		t.Fatalf("SignGetURL: %v", err)
	}
	u, err := url.Parse(signed)
	if err != nil {
		t.Fatalf("parse signed url: %v", err)
	}
	if u.Scheme != "https" || u.Host != "storage.example.com" {
		t.Fatalf("signed url host = %s://%s, want https://storage.example.com", u.Scheme, u.Host)
	}
	if u.Path != "/windborne-artifacts/assets/sample-nail-pack" {
		t.Fatalf("signed url path = %q, want /<bucket>/<key>", u.Path)
	}
	q := u.Query()
	for _, param := range []string{"X-Amz-Signature", "X-Amz-Credential", "X-Amz-Expires"} {
		if q.Get(param) == "" {
			t.Fatalf("signed url missing %s: %s", param, signed)
		}
	}

	// Internal data-operation client must keep targeting the internal endpoint.
	if got := m.client.EndpointURL().Host; got != "minio:9000" {
		t.Fatalf("internal client host = %q, want minio:9000", got)
	}
	if m.signer == m.client {
		t.Fatal("signer must be a distinct client when a public endpoint is configured")
	}
}

func TestSignGetURLDefaultsToInternalEndpoint(t *testing.T) {
	// Fake MinIO answering the SDK's GetBucketLocation probe (the
	// single-endpoint signer resolves the region over the network,
	// exactly as the pre-§7.5 client did).
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><LocationConstraint xmlns="http://s3.amazonaws.com/doc/2006-03-01/"></LocationConstraint>`))
	}))
	defer ts.Close()

	for _, public := range []string{"", ts.URL} {
		m, err := NewMinIO(ts.URL, public, "ak", "sk", "bkt")
		if err != nil {
			t.Fatalf("NewMinIO(public=%q): %v", public, err)
		}
		if m.signer != m.client {
			t.Fatalf("public=%q: signer must reuse the internal client", public)
		}
		signed, err := m.SignGetURL(context.Background(), "k", time.Minute)
		if err != nil {
			t.Fatalf("SignGetURL: %v", err)
		}
		if !strings.HasPrefix(signed, ts.URL+"/") {
			t.Fatalf("public=%q: signed url %q not on internal endpoint %s", public, signed, ts.URL)
		}
	}
}

func TestNewMinIORejectsEndpointWithPath(t *testing.T) {
	cases := []struct{ endpoint, public string }{
		{"http://minio:9000/base", ""},
		{"http://minio:9000", "https://example.com/storage"},
		{"minio:9000", ""}, // no scheme: url.Parse leaves Host empty
	}
	for _, c := range cases {
		if _, err := NewMinIO(c.endpoint, c.public, "ak", "sk", "bkt"); err == nil {
			t.Fatalf("NewMinIO(%q, %q): want error, got nil", c.endpoint, c.public)
		}
	}
}

func TestMemoryFakeBehavior(t *testing.T) {
	ctx := context.Background()
	m := NewMemory()

	if _, err := m.SignGetURL(ctx, "missing", time.Minute); err == nil {
		t.Fatal("SignGetURL on missing key: want error")
	}
	if ok, err := m.Head(ctx, "k"); err != nil || ok {
		t.Fatalf("Head(missing) = %v, %v; want false, nil", ok, err)
	}

	if err := m.Put(ctx, "k", []byte("blob"), "application/json"); err != nil {
		t.Fatalf("Put: %v", err)
	}
	if ok, err := m.Head(ctx, "k"); err != nil || !ok {
		t.Fatalf("Head(present) = %v, %v; want true, nil", ok, err)
	}
	signed, err := m.SignGetURL(ctx, "k", time.Minute)
	if err != nil {
		t.Fatalf("SignGetURL: %v", err)
	}
	if !strings.HasPrefix(signed, "https://objectstore.local/k?") || !strings.Contains(signed, "sig=fake") {
		t.Fatalf("fake signed url shape changed: %s", signed)
	}
	if b, ok := m.Get("k"); !ok || string(b) != "blob" {
		t.Fatalf("Get = %q, %v", b, ok)
	}
}
