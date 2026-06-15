package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func toolByName(t *testing.T, tools []Tool, name string) Tool {
	t.Helper()
	for _, tool := range tools {
		if tool.Name == name {
			return tool
		}
	}
	t.Fatalf("tool %q not registered", name)
	return Tool{}
}

func callTool(t *testing.T, tool Tool, args string) (string, error) {
	t.Helper()
	return tool.Handler(context.Background(), json.RawMessage(args))
}

func TestToolSetRegistersExpectedNames(t *testing.T) {
	tools := NewTools(&Client{})
	want := []string{"forge_submit", "forge_status", "forge_result", "nail_upgrade", "wallet_balance", "account_audit"}
	if len(tools) != len(want) {
		t.Fatalf("want %d tools, got %d", len(want), len(tools))
	}
	for _, name := range want {
		tool := toolByName(t, tools, name)
		var s map[string]any
		if err := json.Unmarshal(tool.InputSchema, &s); err != nil {
			t.Fatalf("tool %s schema is not valid JSON: %v", name, err)
		}
		if s["type"] != "object" {
			t.Fatalf("tool %s schema must be an object schema", name)
		}
		if tool.Description == "" {
			t.Fatalf("tool %s missing description", name)
		}
	}
}

func TestForgeSubmitValidation(t *testing.T) {
	tools := NewTools(&Client{})
	submit := toolByName(t, tools, "forge_submit")
	if _, err := callTool(t, submit, `{}`); err == nil || !strings.Contains(err.Error(), "intent_brief") {
		t.Fatalf("empty intent must fail: %v", err)
	}
	long := strings.Repeat("x", intentMaxChars+1)
	if _, err := callTool(t, submit, `{"intent_brief":"`+long+`"}`); err == nil || !strings.Contains(err.Error(), "INTENT_TOO_LONG") {
		t.Fatalf("oversize intent must fail client-side: %v", err)
	}
}

func TestForgeStatusValidationAndProjection(t *testing.T) {
	g, server := newFakeGateway(t)
	g.mux.HandleFunc("GET /v1/forge/f-9", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"id": "f-9", "status": "forging", "phase": "forging",
			"acceptance_state": "pending",
			"flags":            map[string]bool{"materials_retrieved": true},
			"progress": map[string]any{
				"current_node": "fire",
				"nodes_done":   []map[string]any{{"node": "wind"}, {"node": "materials"}},
				"reforge_round": map[string]int{"round": 1, "max": 3},
				"tokens_spent": 1234,
			},
		})
	}))
	tools := NewTools(newTestClient(server))
	status := toolByName(t, tools, "forge_status")

	if _, err := callTool(t, status, `{}`); err == nil {
		t.Fatal("missing forge_id must fail")
	}
	out, err := callTool(t, status, `{"forge_id":"f-9"}`)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	var view map[string]any
	if err := json.Unmarshal([]byte(out), &view); err != nil {
		t.Fatalf("tool output must be JSON: %v\n%s", err, out)
	}
	if view["status"] != "forging" || view["current_node"] != "fire" {
		t.Fatalf("projection: %v", view)
	}
	nodes := view["nodes_done"].([]any)
	if len(nodes) != 2 || nodes[0] != "wind" {
		t.Fatalf("nodes_done projection: %v", nodes)
	}
	if view["tokens_spent"].(float64) != 1234 {
		t.Fatalf("tokens_spent: %v", view)
	}
	if !strings.Contains(view["next"].(string), "poll") {
		t.Fatalf("non-terminal hint missing: %v", view)
	}
}

func TestForgeResultRefusesNonTerminal(t *testing.T) {
	g, server := newFakeGateway(t)
	g.mux.HandleFunc("GET /v1/forge/f-run", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "f-run", "status": "forging"})
	}))
	g.mux.HandleFunc("GET /v1/forge/f-bad", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "f-bad", "status": "failed", "fail_reason": "insufficient_materials"})
	}))
	tools := NewTools(newTestClient(server))
	result := toolByName(t, tools, "forge_result")

	_, err := callTool(t, result, `{"forge_id":"f-run"}`)
	if err == nil || !strings.Contains(err.Error(), "keep polling") {
		t.Fatalf("running job must advise polling: %v", err)
	}
	_, err = callTool(t, result, `{"forge_id":"f-bad"}`)
	if err == nil || !strings.Contains(err.Error(), "insufficient_materials") {
		t.Fatalf("failed job must surface fail_reason: %v", err)
	}
}

func TestForgeResultDownloadsArtifact(t *testing.T) {
	g, server := newFakeGateway(t)
	pack := buildPack(t, map[string]any{"name": "n1", "version": "1.0.0", "forge_id": "f-done", "spec": "s"},
		map[string]string{"SKILL.md": "x", "AGENTS.md": "y", "README.md": "z"})
	g.mux.HandleFunc("GET /v1/forge/f-done", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"id": "f-done", "status": "done", "skill_id": "s-1"})
	}))
	g.mux.HandleFunc("GET /me/skills/s-1/download", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(SignedURL{SignedURL: server.URL + "/blob", ExpiresAt: "2026-06-13T00:00:00Z"})
	}))
	g.mux.HandleFunc("GET /blob", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write(pack)
	})
	tools := NewTools(newTestClient(server))
	result := toolByName(t, tools, "forge_result")

	dir := t.TempDir()
	out, err := callTool(t, result, `{"forge_id":"f-done","output_dir":"`+dir+`"}`)
	if err != nil {
		t.Fatalf("result: %v", err)
	}
	var view struct {
		SkillID   string `json:"skill_id"`
		LocalPath string `json:"local_path"`
		Nail      struct{ Name, Version string }
	}
	if err := json.Unmarshal([]byte(out), &view); err != nil {
		t.Fatalf("decode: %v\n%s", err, out)
	}
	if view.SkillID != "s-1" || view.Nail.Name != "n1" {
		t.Fatalf("view: %s", out)
	}
	if view.LocalPath != filepath.Join(dir, "nail_pack_f-done.zip") {
		t.Fatalf("local path: %s", view.LocalPath)
	}
	if _, err := os.Stat(view.LocalPath); err != nil {
		t.Fatalf("artifact not written: %v", err)
	}
}

func TestNailUpgradeSourceValidation(t *testing.T) {
	tools := NewTools(&Client{})
	upgrade := toolByName(t, tools, "nail_upgrade")
	if _, err := callTool(t, upgrade, `{"upgrade_brief":"x","nail_path":"a.zip","skill_id":"s"}`); err == nil ||
		!strings.Contains(err.Error(), "exactly one") {
		t.Fatalf("two sources must fail: %v", err)
	}
	if _, err := callTool(t, upgrade, `{"upgrade_brief":"x"}`); err == nil ||
		!strings.Contains(err.Error(), "exactly one") {
		t.Fatalf("zero sources must fail: %v", err)
	}
	if _, err := callTool(t, upgrade, `{"nail_path":"a.zip"}`); err == nil ||
		!strings.Contains(err.Error(), "upgrade_brief") {
		t.Fatalf("missing upgrade_brief must fail: %v", err)
	}
}

func TestNailUpgradeFromLocalPack(t *testing.T) {
	g, server := newFakeGateway(t)
	var submitted string
	g.mux.HandleFunc("POST /v1/forge", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		submitted = body["intent_brief"]
		w.WriteHeader(http.StatusAccepted)
		_ = json.NewEncoder(w).Encode(map[string]string{"forge_id": "f-up", "status": "queued"})
	}))
	pack := buildPack(t, map[string]any{
		"name": "daily-digest", "version": "1.0.0", "forge_id": "f-old", "spec": "old forge spec essentials",
	}, map[string]string{"SKILL.md": "contract"})
	packPath := filepath.Join(t.TempDir(), "nail_pack.zip")
	if err := os.WriteFile(packPath, pack, 0o644); err != nil {
		t.Fatal(err)
	}

	tools := NewTools(newTestClient(server))
	upgrade := toolByName(t, tools, "nail_upgrade")
	out, err := callTool(t, upgrade, `{"nail_path":"`+packPath+`","upgrade_brief":"add Slack delivery"}`)
	if err != nil {
		t.Fatalf("upgrade: %v", err)
	}
	if !strings.Contains(submitted, "add Slack delivery") || !strings.Contains(submitted, "old forge spec essentials") {
		t.Fatalf("assembled brief wrong:\n%s", submitted)
	}
	var view map[string]any
	_ = json.Unmarshal([]byte(out), &view)
	if view["forge_id"] != "f-up" {
		t.Fatalf("result: %s", out)
	}
	from := view["upgraded_from"].(map[string]any)
	if from["name"] != "daily-digest" || from["forge_id"] != "f-old" {
		t.Fatalf("upgraded_from: %v", from)
	}
}

func TestToolErrorTextStructuredAdvice(t *testing.T) {
	text := toolErrorText(&APIError{HTTPStatus: 402, Code: "ErrInsufficient", Message: "insufficient credits"})
	var out map[string]any
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatalf("error text must be JSON: %v", err)
	}
	if out["error_code"] != "ErrInsufficient" || out["http_status"].(float64) != 402 {
		t.Fatalf("structured error: %v", out)
	}
	if advice, _ := out["advice"].(string); !strings.Contains(advice, "wallet_balance") {
		t.Fatalf("advice missing: %v", out)
	}
}

func TestWalletBalanceTool(t *testing.T) {
	g, server := newFakeGateway(t)
	g.mux.HandleFunc("GET /me/wallet", g.requireAuth(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"balance": 900, "reserved": 0, "available": 900, "free_forge_quota": 1})
	}))
	tools := NewTools(newTestClient(server))
	wallet := toolByName(t, tools, "wallet_balance")
	out, err := callTool(t, wallet, `{}`)
	if err != nil {
		t.Fatalf("wallet: %v", err)
	}
	var view map[string]any
	_ = json.Unmarshal([]byte(out), &view)
	if view["available"].(float64) != 900 || view["forge_cost_note"] == nil {
		t.Fatalf("wallet view: %s", out)
	}
}
