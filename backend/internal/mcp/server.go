package mcp

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"time"
)

// The stdio transport is newline-delimited JSON-RPC 2.0 (MCP spec);
// this server implements the tools-only profile: initialize, ping,
// tools/list, tools/call.

const (
	latestProtocolVersion = "2025-06-18"
	serverName            = "windborne-mcp"
	serverVersion         = "0.1.0"
)

var supportedProtocolVersions = map[string]bool{
	"2024-11-05": true,
	"2025-03-26": true,
	latestProtocolVersion: true,
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

// Tool is one MCP tool: JSON Schema for the arguments plus a handler
// returning (structured) text for the calling agent.
type Tool struct {
	Name        string
	Description string
	InputSchema json.RawMessage
	Handler     func(ctx context.Context, args json.RawMessage) (string, error)
}

// Server speaks MCP over an io reader/writer pair (stdin/stdout in
// production, pipes in tests).
type Server struct {
	Tools       []Tool
	Log         *slog.Logger
	CallTimeout time.Duration // per tools/call budget (downloads included)
}

func (s *Server) callTimeout() time.Duration {
	if s.CallTimeout > 0 {
		return s.CallTimeout
	}
	return 5 * time.Minute
}

func (s *Server) logger() *slog.Logger {
	if s.Log != nil {
		return s.Log
	}
	return slog.Default()
}

// Run processes messages until EOF on in.
func (s *Server) Run(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 0, 1<<20), 16<<20)
	enc := json.NewEncoder(out)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal(line, &req); err != nil {
			_ = enc.Encode(rpcResponse{JSONRPC: "2.0", ID: nil,
				Error: &rpcError{Code: -32700, Message: "parse error"}})
			continue
		}
		resp, reply := s.dispatch(ctx, req)
		if reply {
			if err := enc.Encode(resp); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}

// dispatch handles one message; reply=false for notifications.
func (s *Server) dispatch(ctx context.Context, req rpcRequest) (rpcResponse, bool) {
	isNotification := len(req.ID) == 0 || string(req.ID) == "null"
	respond := func(result any, rpcErr *rpcError) (rpcResponse, bool) {
		if isNotification {
			return rpcResponse{}, false
		}
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: result, Error: rpcErr}, true
	}

	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &params)
		version := latestProtocolVersion
		if supportedProtocolVersions[params.ProtocolVersion] {
			version = params.ProtocolVersion
		}
		return respond(map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": serverName, "version": serverVersion},
		}, nil)
	case "notifications/initialized", "notifications/cancelled", "notifications/roots/list_changed":
		return rpcResponse{}, false
	case "ping":
		return respond(map[string]any{}, nil)
	case "tools/list":
		tools := make([]map[string]any, 0, len(s.Tools))
		for _, t := range s.Tools {
			tools = append(tools, map[string]any{
				"name":        t.Name,
				"description": t.Description,
				"inputSchema": t.InputSchema,
			})
		}
		return respond(map[string]any{"tools": tools}, nil)
	case "tools/call":
		var params struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil {
			return respond(nil, &rpcError{Code: -32602, Message: "invalid params"})
		}
		for _, t := range s.Tools {
			if t.Name != params.Name {
				continue
			}
			callCtx, cancel := context.WithTimeout(ctx, s.callTimeout())
			text, err := t.Handler(callCtx, params.Arguments)
			cancel()
			if err != nil {
				s.logger().Warn("tool call failed", "tool", t.Name, "err", err)
				return respond(callResult(toolErrorText(err), true), nil)
			}
			return respond(callResult(text, false), nil)
		}
		return respond(nil, &rpcError{Code: -32602, Message: fmt.Sprintf("unknown tool %q", params.Name)})
	default:
		if isNotification {
			return rpcResponse{}, false
		}
		return respond(nil, &rpcError{Code: -32601, Message: "method not found: " + req.Method})
	}
}

// callResult is the MCP CallToolResult: tool-level failures ride
// isError=true (the agent can read and react), not JSON-RPC errors.
func callResult(text string, isErr bool) map[string]any {
	return map[string]any{
		"content": []map[string]any{{"type": "text", "text": text}},
		"isError": isErr,
	}
}
