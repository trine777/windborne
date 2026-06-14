package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httputil"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/windborne/backend/internal/shared/httpapi"
)

// dashboardTimeout bounds every downstream read of the /me/dashboard
// fan-out; a slow piece degrades (key omitted) instead of blocking.
const dashboardTimeout = 3 * time.Second

// serveMe implements api_spec §7.1/§7.2: every subject comes from the
// JWT sub (no path-level account id, jwt+owner implicit).
func (h *Handler) serveMe(w http.ResponseWriter, r *http.Request) {
	claims, ok := h.verify(w, r)
	if !ok {
		return
	}
	sub := claims.Subject

	switch r.URL.Path {
	case "/me/dashboard":
		h.meDashboard(w, r, sub)
		return
	case "/me/recommendations":
		// Discovery is P2: literal §7.1 placeholder.
		httpapi.JSON(w, http.StatusOK, map[string]bool{"unavailable": true})
		return
	case "/me/wallet":
		h.proxyMe(w, r, h.cfg.AccountURL, "/v1/wallet/balance", sub)
		return
	case "/me/wallet/ledger":
		h.proxyMe(w, r, h.cfg.AccountURL, "/internal/ledger", sub)
		return
	case "/me/orders":
		h.proxyMe(w, r, h.cfg.CommerceURL, "/internal/orders", sub)
		return
	case "/me/forge-jobs":
		h.proxyMe(w, r, h.cfg.NailforgeURL, "/internal/forge-jobs", sub)
		return
	case "/me/skills":
		h.proxyMe(w, r, h.cfg.NailforgeURL, "/internal/skills", sub)
		return
	case "/me/library":
		h.proxyMe(w, r, h.cfg.EntitlementURL, "/internal/entitlements", sub)
		return
	case "/me/library/detail":
		// asset_ref 走 query 参数，避开对象 key 内 '/' 的路径切分。
		// DELETE = 软移除资产库条目 (entitlement-0003 §决策2): 代理到 entitlement
		// DELETE /internal/assets, account_id 强制 JWT sub, 权益行保留。
		if r.Method == http.MethodDelete {
			h.proxyMe(w, r, h.cfg.EntitlementURL, "/internal/assets", sub)
			return
		}
		// GET = 资产详情读。
		h.meLibraryDetail(w, r, sub)
		return
	case "/me/downloads":
		h.proxyMe(w, r, h.cfg.EntitlementURL, "/internal/access-log", sub)
		return
	case "/me/profile":
		h.proxyMe(w, r, h.cfg.AccountURL, "/internal/profile", sub)
		return
	case "/me/profile/identities":
		if r.Method == http.MethodPost {
			// api_spec §7.2 account linkIdentity: wallet-address bind
			// (challenge -> personal_sign -> verify) downstream.
			h.proxyMe(w, r, h.cfg.AccountURL, "/v1/profile/identities", sub)
			return
		}
	}

	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/me/"), "/")
	switch {
	case len(parts) == 2 && parts[0] == "orders" && parts[1] != "":
		h.proxyMe(w, r, h.cfg.CommerceURL, "/v1/orders/"+parts[1], sub)
	case len(parts) == 2 && parts[0] == "forge-jobs" && parts[1] != "":
		h.proxyMe(w, r, h.cfg.NailforgeURL, "/v1/forge/"+parts[1], sub)
	case len(parts) == 2 && parts[0] == "skills" && parts[1] != "" && r.Method == http.MethodDelete:
		// 软删技能 (forge-0010 §决策1): 代理到 nailforge DELETE /v1/skills/{id},
		// account_id 强制 JWT sub (镜像 rename 的 proxyMe 信任边界)。
		h.proxyMe(w, r, h.cfg.NailforgeURL, "/v1/skills/"+parts[1], sub)
	case len(parts) == 2 && parts[0] == "skills" && parts[1] != "":
		h.meSkillDetail(w, r, sub, parts[1])
	case len(parts) == 3 && parts[0] == "skills" && parts[2] == "download":
		h.meSkillDownload(w, r, sub, parts[1])
	case len(parts) == 3 && parts[0] == "skills" && (parts[2] == "publish" || parts[2] == "unpublish") && r.Method == http.MethodPost:
		h.proxyMe(w, r, h.cfg.NailforgeURL, "/v1/skills/"+parts[1]+"/"+parts[2], sub)
	case len(parts) == 3 && parts[0] == "skills" && parts[2] == "rename" && r.Method == http.MethodPost:
		h.proxyMe(w, r, h.cfg.NailforgeURL, "/v1/skills/"+parts[1]+"/rename", sub)
	case len(parts) == 3 && parts[0] == "skills" && parts[2] == "assetize" && r.Method == http.MethodPost:
		h.meSkillAssetize(w, r, sub, parts[1])
	default:
		http.NotFound(w, r)
	}
}

// proxyMe is the single-downstream passthrough: strip spoofable
// headers, inject X-Account-Id + X-Internal-Token, rewrite the path,
// force account_id=sub, and pass cursor/limit through untouched (O3:
// the read-model page shape is the downstream shape).
func (h *Handler) proxyMe(w http.ResponseWriter, r *http.Request, baseURL, downstreamPath, sub string) {
	target, err := parseTarget(baseURL)
	if err != nil {
		httpapi.Error(w, http.StatusBadGateway, "BadGateway", "target is invalid")
		return
	}
	proxy := reverseProxy(target, func(out *http.Request) {
		stripSpoofableHeaders(out.Header)
		out.Header.Set(accountIDHeader, sub)
		out.Header.Set("X-Internal-Token", h.cfg.InternalToken)
		out.URL.Path = downstreamPath
		q := out.URL.Query()
		q.Set("account_id", sub)
		out.URL.RawQuery = q.Encode()
	})
	if h.transport != nil {
		if rp, ok := proxy.(*httputil.ReverseProxy); ok {
			rp.Transport = h.transport
		}
	}
	proxy.ServeHTTP(w, r)
}

// meDashboard fans out concurrently to the four downstream reads and
// composes {wallet, recent_jobs, recent_orders, library_count}. A
// failed piece is dropped from the response (missing key == degraded,
// OPEN_ISSUES §6.4) and counted in me_dashboard_degraded_total{svc};
// the page itself stays 200.
func (h *Handler) meDashboard(w http.ResponseWriter, r *http.Request, sub string) {
	ctx, cancel := context.WithTimeout(r.Context(), dashboardTimeout)
	defer cancel()

	var (
		mu  sync.Mutex
		out = map[string]any{}
		wg  sync.WaitGroup
	)
	set := func(key string, value any) {
		mu.Lock()
		defer mu.Unlock()
		out[key] = value
	}

	wg.Add(4)
	go func() {
		defer wg.Done()
		status, body, err := h.fetchDownstream(ctx, h.cfg.AccountURL, "/v1/wallet/balance", sub, nil)
		if err != nil || status != http.StatusOK || !json.Valid(body) {
			h.metrics.DashboardDegraded("account")
			return
		}
		set("wallet", json.RawMessage(body))
	}()
	go func() {
		defer wg.Done()
		if items, ok := h.fetchItems(ctx, h.cfg.NailforgeURL, "/internal/forge-jobs", sub, "5"); ok {
			set("recent_jobs", items)
		} else {
			h.metrics.DashboardDegraded("nailforge")
		}
	}()
	go func() {
		defer wg.Done()
		if items, ok := h.fetchItems(ctx, h.cfg.CommerceURL, "/internal/orders", sub, "5"); ok {
			set("recent_orders", items)
		} else {
			h.metrics.DashboardDegraded("commerce")
		}
	}()
	go func() {
		defer wg.Done()
		// library_count from the first page of /internal/entitlements
		// (saturates at 100; the count endpoint is not in the spec).
		status, body, err := h.fetchDownstream(ctx, h.cfg.EntitlementURL, "/internal/entitlements", sub,
			url.Values{"limit": {"100"}})
		if err != nil || status != http.StatusOK {
			h.metrics.DashboardDegraded("entitlement")
			return
		}
		var page struct {
			Items []json.RawMessage `json:"items"`
		}
		if err := json.Unmarshal(body, &page); err != nil {
			h.metrics.DashboardDegraded("entitlement")
			return
		}
		set("library_count", len(page.Items))
	}()
	wg.Wait()

	httpapi.JSON(w, http.StatusOK, out)
}

func (h *Handler) fetchItems(ctx context.Context, baseURL, path, sub, limit string) (json.RawMessage, bool) {
	status, body, err := h.fetchDownstream(ctx, baseURL, path, sub, url.Values{"limit": {limit}})
	if err != nil || status != http.StatusOK {
		return nil, false
	}
	var page struct {
		Items json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal(body, &page); err != nil || page.Items == nil {
		return nil, false
	}
	return page.Items, true
}

// meSkillDetail: owner check is gateway-side (G-01): compare the
// downstream skill's account_id against the JWT subject.
func (h *Handler) meSkillDetail(w http.ResponseWriter, r *http.Request, sub, skillID string) {
	body, ok := h.ownedSkill(w, r, sub, skillID)
	if !ok {
		return
	}
	writeJSONBody(w, http.StatusOK, body)
}

// meSkillDownload is the OWNER retrieval path (§5.1/§7.2): ownership of
// the skill row only — entitlements are never consulted here.
func (h *Handler) meSkillDownload(w http.ResponseWriter, r *http.Request, sub, skillID string) {
	if _, ok := h.ownedSkill(w, r, sub, skillID); !ok {
		return
	}
	status, body, err := h.fetchDownstream(r.Context(), h.cfg.NailforgeURL, "/internal/skills/"+skillID+"/artifact-url", sub, nil)
	if err != nil {
		httpapi.Error(w, http.StatusBadGateway, "BadGateway", "downstream unavailable")
		return
	}
	writeJSONBody(w, status, body)
}

// meLibraryDetail is the owner-scoped asset-detail read: entitlement
// re-runs the entitlement predicate downstream (account_id forced to the
// JWT subject), so a non-entitled asset_ref returns 403, never leaks.
func (h *Handler) meLibraryDetail(w http.ResponseWriter, r *http.Request, sub string) {
	assetRef := r.URL.Query().Get("asset_ref")
	if assetRef == "" {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "asset_ref is required")
		return
	}
	status, body, err := h.fetchDownstream(r.Context(), h.cfg.EntitlementURL, "/internal/assets", sub,
		url.Values{"asset_ref": {assetRef}})
	if err != nil {
		httpapi.Error(w, http.StatusBadGateway, "BadGateway", "downstream unavailable")
		return
	}
	writeJSONBody(w, status, body)
}

// meSkillAssetize converts an owned, forged skill into a library asset
// (skills_rename_assetize_spec §B): resolve artifact_ref from the owned
// skill (G-01 owner check), then POST the assetize form (account_id +
// asset_ref + source_skill_id injected) to entitlement, which grants the
// entitlement idempotently and upserts the asset_details form.
func (h *Handler) meSkillAssetize(w http.ResponseWriter, r *http.Request, sub, skillID string) {
	skillBody, ok := h.ownedSkill(w, r, sub, skillID)
	if !ok {
		return
	}
	var skill struct {
		ArtifactRef string `json:"artifact_ref"`
	}
	if err := json.Unmarshal(skillBody, &skill); err != nil {
		httpapi.Error(w, http.StatusBadGateway, "BadGateway", "downstream returned an invalid skill")
		return
	}
	if skill.ArtifactRef == "" {
		httpapi.ErrorCode(w, httpapi.CodeSkillNotForged, "skill artifact is not ready")
		return
	}

	form, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		httpapi.ErrorCode(w, httpapi.CodeValidationError, "invalid request body")
		return
	}
	fields := map[string]any{}
	if len(form) > 0 {
		if err := json.Unmarshal(form, &fields); err != nil {
			httpapi.ErrorCode(w, httpapi.CodeValidationError, "invalid request body")
			return
		}
	}
	// The gateway is the single source of identity/asset binding: never
	// trust client-supplied account_id/asset_ref/source_skill_id.
	fields["account_id"] = sub
	fields["asset_ref"] = skill.ArtifactRef
	fields["source_skill_id"] = skillID
	payload, err := json.Marshal(fields)
	if err != nil {
		httpapi.Error(w, http.StatusInternalServerError, "InternalError", "encode failed")
		return
	}
	status, body, err := h.postDownstream(r.Context(), h.cfg.EntitlementURL, "/internal/assets/assetize", sub, payload)
	if err != nil {
		httpapi.Error(w, http.StatusBadGateway, "BadGateway", "downstream unavailable")
		return
	}
	writeJSONBody(w, status, body)
}

func (h *Handler) ownedSkill(w http.ResponseWriter, r *http.Request, sub, skillID string) ([]byte, bool) {
	status, body, err := h.fetchDownstream(r.Context(), h.cfg.NailforgeURL, "/internal/skills/"+skillID, sub, nil)
	if err != nil {
		httpapi.Error(w, http.StatusBadGateway, "BadGateway", "downstream unavailable")
		return nil, false
	}
	if status != http.StatusOK {
		writeJSONBody(w, status, body)
		return nil, false
	}
	var skill struct {
		AccountID string `json:"account_id"`
	}
	if err := json.Unmarshal(body, &skill); err != nil {
		httpapi.Error(w, http.StatusBadGateway, "BadGateway", "downstream returned an invalid skill")
		return nil, false
	}
	if skill.AccountID == "" || skill.AccountID != sub {
		httpapi.ErrorCode(w, httpapi.CodeSkillNotOwned, "skill is not owned by the caller")
		return nil, false
	}
	return body, true
}

// fetchDownstream is the BFF client hop: internal-token + X-Account-Id,
// account_id forced to the JWT subject.
func (h *Handler) fetchDownstream(ctx context.Context, baseURL, path, sub string, query url.Values) (int, []byte, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return 0, nil, err
	}
	u.Path = path
	q := u.Query()
	for key, values := range query {
		for _, value := range values {
			q.Add(key, value)
		}
	}
	q.Set("account_id", sub)
	u.RawQuery = q.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set(accountIDHeader, sub)
	req.Header.Set("X-Internal-Token", h.cfg.InternalToken)
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Transport: h.transport, Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, body, nil
}

// postDownstream is the BFF write hop: internal-token + X-Account-Id,
// account_id forced to the JWT subject, JSON body forwarded.
func (h *Handler) postDownstream(ctx context.Context, baseURL, path, sub string, body []byte) (int, []byte, error) {
	u, err := url.Parse(baseURL)
	if err != nil {
		return 0, nil, err
	}
	u.Path = path

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(body))
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set(accountIDHeader, sub)
	req.Header.Set("X-Internal-Token", h.cfg.InternalToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	client := &http.Client{Transport: h.transport, Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, respBody, nil
}

func writeJSONBody(w http.ResponseWriter, status int, body []byte) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = w.Write(body)
}
