// Package obs implements the shared logging/trace rules from
// observability_spec §2/§3: slog JSON schema, the unique account-id hash,
// and forge_id -> trace_id derivation.
package obs

import (
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"
)

// NewLogger returns the service-wide structured JSON logger (stdout,
// docker json-file driver per ops_and_deploy §3.5).
func NewLogger(service string) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})
	return slog.New(handler).With(slog.String("service", service))
}

// HashAccountID is the unique site-wide account_id hash implementation
// (salt+sha256, truncated to 16 hex chars). Raw account ids never reach
// logs (observability_spec §2.1/§2.3 #10).
func HashAccountID(salt, accountID string) string {
	if accountID == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(salt + accountID))
	return hex.EncodeToString(sum[:])[:16]
}

// TraceIDFromForgeID derives the deterministic 128-bit trace id for a
// forge job (observability_spec §3): shared between control plane and
// worker ObsPort.
func TraceIDFromForgeID(forgeID string) string {
	sum := sha256.Sum256([]byte("windborne-forge:" + forgeID))
	return hex.EncodeToString(sum[:16])
}

// TraceIDFromRequest extracts the w3c traceparent trace-id, or generates
// a deterministic one from request attributes when absent.
func TraceIDFromRequest(r *http.Request) string {
	tp := r.Header.Get("traceparent")
	parts := strings.Split(tp, "-")
	if len(parts) >= 2 && len(parts[1]) == 32 {
		return parts[1]
	}
	sum := sha256.Sum256([]byte(r.Method + r.URL.Path + time.Now().Format(time.RFC3339Nano)))
	return hex.EncodeToString(sum[:16])
}

// RequestLogger emits the §2.1 nine-field request log line for each
// request (except /metrics and /healthz).
func RequestLogger(logger *slog.Logger, service, salt string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/metrics" || r.URL.Path == "/healthz" {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(rec, r)

		attrs := []any{
			slog.String("trace_id", TraceIDFromRequest(r)),
			slog.String("span_id", ""),
			slog.String("endpoint", endpointLabel(r)),
			slog.Int64("latency_ms", time.Since(start).Milliseconds()),
			slog.Int("status_code", rec.status),
		}
		if accountID := r.Header.Get("X-Account-Id"); accountID != "" {
			attrs = append(attrs, slog.String("account_id_hash", HashAccountID(salt, accountID)))
		}
		logger.Info("http_request", attrs...)
	})
}

func endpointLabel(r *http.Request) string {
	if p := r.Pattern; p != "" {
		return p
	}
	return r.URL.Path
}

type statusRecorder struct {
	http.ResponseWriter
	status int
}

func (s *statusRecorder) WriteHeader(code int) {
	s.status = code
	s.ResponseWriter.WriteHeader(code)
}
