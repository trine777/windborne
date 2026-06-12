package admin

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"

	"github.com/windborne/backend/internal/shared/httpapi"
	"github.com/windborne/backend/internal/shared/internalclient"
)

// Material-request observation surface (forge_order_loop_spec §10.3):
// admin proxies the nailforge read-only ticket list with INTERNAL_TOKEN
// instead of growing a second forge_db data plane (LLM-keys precedent:
// admin renders, it does not own).

// SetForgeClient wires the nailforge internal client; nil (unset) keeps
// the endpoint answering 503 so the admin console can probe availability.
func (h *Handler) SetForgeClient(client internalclient.Client) {
	h.forge = &client
}

func (h *Handler) materialRequests(w http.ResponseWriter, r *http.Request) {
	if h.forge == nil {
		httpapi.Error(w, http.StatusServiceUnavailable, "ProviderUnavailable", "nailforge client is not configured")
		return
	}
	q := url.Values{}
	if status := r.URL.Query().Get("status"); status != "" {
		q.Set("status", status)
	}
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if n, err := strconv.Atoi(raw); err != nil || n < 1 {
			httpapi.ErrorCode(w, httpapi.CodeValidationError, "limit must be a positive integer")
			return
		}
		q.Set("limit", raw)
	}
	path := "/internal/ops/material-requests"
	if encoded := q.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out json.RawMessage
	if err := h.forge.Get(r.Context(), path, &out); err != nil {
		var clientErr internalclient.Error
		if errors.As(err, &clientErr) {
			httpapi.Error(w, clientErr.StatusCode, clientErr.Code, clientErr.Message)
			return
		}
		httpapi.Error(w, http.StatusBadGateway, "ProviderUnavailable", "nailforge unreachable")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(out)
}
