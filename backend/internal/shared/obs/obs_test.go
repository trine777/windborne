package obs

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHashAccountIDNeverEchoesRawID(t *testing.T) {
	raw := "11111111-2222-3333-4444-555555555555"
	hash := HashAccountID("salt", raw)
	if hash == "" || len(hash) != 16 {
		t.Fatalf("hash = %q", hash)
	}
	if strings.Contains(hash, raw) {
		t.Fatal("hash leaks raw account id")
	}
	if HashAccountID("salt", raw) != hash {
		t.Fatal("hash not deterministic")
	}
	if HashAccountID("other-salt", raw) == hash {
		t.Fatal("salt does not affect hash")
	}
	if HashAccountID("salt", "") != "" {
		t.Fatal("empty account id must produce empty hash")
	}
}

func TestTraceIDFromForgeIDDeterministic128Bit(t *testing.T) {
	a := TraceIDFromForgeID("forge-1")
	b := TraceIDFromForgeID("forge-1")
	if a != b {
		t.Fatal("trace id not deterministic")
	}
	if len(a) != 32 {
		t.Fatalf("trace id must be 32 hex chars (128 bit), got %d", len(a))
	}
	if TraceIDFromForgeID("forge-2") == a {
		t.Fatal("different forge ids must derive different trace ids")
	}
}

func TestTraceIDFromRequestUsesTraceparent(t *testing.T) {
	r := httptest.NewRequest("GET", "/v1/forge/x", nil)
	r.Header.Set("traceparent", "00-4bf92f3577b34da6a3ce929d0e0e4736-00f067aa0ba902b7-01")
	if got := TraceIDFromRequest(r); got != "4bf92f3577b34da6a3ce929d0e0e4736" {
		t.Fatalf("trace id = %s", got)
	}
}
