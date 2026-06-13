package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

// runServer feeds newline-delimited requests through the server and
// returns the decoded responses in order.
func runServer(t *testing.T, tools []Tool, lines ...string) []map[string]any {
	t.Helper()
	in := strings.NewReader(strings.Join(lines, "\n") + "\n")
	var out bytes.Buffer
	s := &Server{Tools: tools}
	if err := s.Run(context.Background(), in, &out); err != nil {
		t.Fatalf("server run: %v", err)
	}
	var responses []map[string]any
	dec := json.NewDecoder(&out)
	for dec.More() {
		var m map[string]any
		if err := dec.Decode(&m); err != nil {
			t.Fatalf("decode response: %v", err)
		}
		responses = append(responses, m)
	}
	return responses
}

func TestInitializeHandshake(t *testing.T) {
	resps := runServer(t, nil,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`,
		`{"jsonrpc":"2.0","id":2,"method":"ping"}`,
	)
	if len(resps) != 2 {
		t.Fatalf("want 2 responses (notification is silent), got %d: %v", len(resps), resps)
	}
	result := resps[0]["result"].(map[string]any)
	if result["protocolVersion"] != "2025-03-26" {
		t.Fatalf("protocol version not echoed: %v", result)
	}
	info := result["serverInfo"].(map[string]any)
	if info["name"] != "windborne-mcp" {
		t.Fatalf("server info: %v", info)
	}
}

func TestInitializeUnknownVersionFallsBack(t *testing.T) {
	resps := runServer(t, nil,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"1999-01-01"}}`)
	result := resps[0]["result"].(map[string]any)
	if result["protocolVersion"] != latestProtocolVersion {
		t.Fatalf("want fallback to latest, got %v", result["protocolVersion"])
	}
}

func TestToolsListAndCall(t *testing.T) {
	echo := Tool{
		Name:        "echo",
		Description: "echoes",
		InputSchema: schema(`{"type":"object","properties":{"msg":{"type":"string"}},"required":["msg"]}`),
		Handler: func(_ context.Context, args json.RawMessage) (string, error) {
			var in struct {
				Msg string `json:"msg"`
			}
			if err := json.Unmarshal(args, &in); err != nil {
				return "", err
			}
			if in.Msg == "" {
				return "", errors.New("msg is required")
			}
			return "echo: " + in.Msg, nil
		},
	}
	resps := runServer(t, []Tool{echo},
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"echo","arguments":{"msg":"hi"}}}`,
		`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"echo","arguments":{}}}`,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"nope","arguments":{}}}`,
	)
	if len(resps) != 4 {
		t.Fatalf("want 4 responses, got %d", len(resps))
	}

	tools := resps[0]["result"].(map[string]any)["tools"].([]any)
	if len(tools) != 1 || tools[0].(map[string]any)["name"] != "echo" {
		t.Fatalf("tools/list: %v", tools)
	}

	ok := resps[1]["result"].(map[string]any)
	if ok["isError"] != false {
		t.Fatalf("call should succeed: %v", ok)
	}
	text := ok["content"].([]any)[0].(map[string]any)["text"].(string)
	if text != "echo: hi" {
		t.Fatalf("call result: %q", text)
	}

	// tool-level failure -> isError result, not a JSON-RPC error
	failed := resps[2]["result"].(map[string]any)
	if failed["isError"] != true {
		t.Fatalf("validation failure must be isError=true: %v", failed)
	}
	if resps[2]["error"] != nil {
		t.Fatalf("tool failure must not be a protocol error")
	}

	// unknown tool -> JSON-RPC invalid params error
	if resps[3]["error"] == nil {
		t.Fatalf("unknown tool must be a protocol error: %v", resps[3])
	}
}

func TestUnknownMethodAndParseError(t *testing.T) {
	resps := runServer(t, nil,
		`{"jsonrpc":"2.0","id":7,"method":"resources/list"}`,
		`{not json`,
	)
	if len(resps) != 2 {
		t.Fatalf("want 2 responses, got %d", len(resps))
	}
	if code := resps[0]["error"].(map[string]any)["code"].(float64); code != -32601 {
		t.Fatalf("unknown method code: %v", code)
	}
	if code := resps[1]["error"].(map[string]any)["code"].(float64); code != -32700 {
		t.Fatalf("parse error code: %v", code)
	}
}
