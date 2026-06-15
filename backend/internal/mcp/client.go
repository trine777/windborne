// Package mcp implements the Windborne MCP server: a stdio
// Model Context Protocol server that exposes the public forge surface
// (gateway /v1/** + /me/**, docs/eng_spec/mcp_access_spec.md) as agent
// tools. The package is dependency-free by design: the MCP tools-only
// profile needs exactly three JSON-RPC methods (initialize, tools/list,
// tools/call), which is cheaper to own than an SDK dependency.
package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// APIError is the wire error shape shared by every gateway endpoint
// (api_spec §0: {"error":{"code","message"}}); HTTPStatus carries the
// transport status for the §0.1 mapping.
type APIError struct {
	HTTPStatus int
	Code       string
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("%s (http %d): %s", e.Code, e.HTTPStatus, e.Message)
}

// Client is the authenticated HTTP client for the Windborne gateway.
// It owns the login + token lifecycle: password login on first use,
// refresh rotation on expiry, full re-login when the refresh family is
// rejected (S2 reuse revocation). A static JWT can be supplied instead
// of credentials; it is used as-is (no refresh possible).
type Client struct {
	BaseURL     string
	ProviderUID string
	Password    string
	StaticJWT   string

	HTTPClient *http.Client

	mu      sync.Mutex
	jwt     string
	refresh string
}

func (c *Client) httpc() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 30 * time.Second}
}

// token returns a usable access token, performing password login when
// no session exists yet.
func (c *Client) token(ctx context.Context) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.jwt != "" {
		return c.jwt, nil
	}
	if c.StaticJWT != "" {
		c.jwt = c.StaticJWT
		return c.jwt, nil
	}
	return c.loginLocked(ctx)
}

// reauth refreshes or re-logins after a 401. stale is the token that
// just failed, so concurrent callers don't all re-login.
func (c *Client) reauth(ctx context.Context, stale string) (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.jwt != "" && c.jwt != stale {
		return c.jwt, nil // someone else already re-authenticated
	}
	if c.StaticJWT != "" && c.Password == "" {
		return "", &APIError{HTTPStatus: 401, Code: "AuthFailed",
			Message: "static WINDBORNE_JWT expired (access TTL is 15min); supply WINDBORNE_PROVIDER_UID/WINDBORNE_PASSWORD for automatic renewal"}
	}
	if c.refresh != "" {
		var out struct {
			JWT     string `json:"jwt"`
			Refresh string `json:"refresh"`
		}
		err := c.postJSONLocked(ctx, "/v1/auth/refresh", map[string]string{"refresh": c.refresh}, &out)
		if err == nil && out.JWT != "" {
			c.jwt, c.refresh = out.JWT, out.Refresh
			return c.jwt, nil
		}
		// fall through to a fresh login (refresh family revoked/expired)
	}
	return c.loginLocked(ctx)
}

func (c *Client) loginLocked(ctx context.Context) (string, error) {
	if c.ProviderUID == "" || c.Password == "" {
		return "", &APIError{HTTPStatus: 401, Code: "AuthFailed",
			Message: "no credentials configured: set WINDBORNE_PROVIDER_UID + WINDBORNE_PASSWORD (or WINDBORNE_JWT)"}
	}
	var out struct {
		JWT     string `json:"jwt"`
		Refresh string `json:"refresh"`
	}
	err := c.postJSONLocked(ctx, "/v1/auth/login/password",
		map[string]string{"provider_uid": c.ProviderUID, "password": c.Password}, &out)
	if err != nil {
		return "", err
	}
	c.jwt, c.refresh = out.JWT, out.Refresh
	return c.jwt, nil
}

// postJSONLocked is the unauthenticated POST used by the auth family.
func (c *Client) postJSONLocked(ctx context.Context, path string, body any, out any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(c.BaseURL, "/")+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.httpc().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return decodeAPIError(resp.StatusCode, data)
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// Do performs an authenticated request and decodes the JSON response
// into out. A 401 triggers exactly one refresh/re-login + retry.
func (c *Client) Do(ctx context.Context, method, path string, headers map[string]string, body any, out any) error {
	tok, err := c.token(ctx)
	if err != nil {
		return err
	}
	status, data, err := c.doOnce(ctx, method, path, headers, body, tok)
	if err != nil {
		return err
	}
	if status == http.StatusUnauthorized {
		if tok, err = c.reauth(ctx, tok); err != nil {
			return err
		}
		if status, data, err = c.doOnce(ctx, method, path, headers, body, tok); err != nil {
			return err
		}
	}
	if status >= 400 {
		return decodeAPIError(status, data)
	}
	// 202 is ambiguous: forge_submit returns 202 with a real body, but the
	// asset download endpoint returns 202 + an error-shaped body
	// {"error":{"code":"DownloadPending"}}. Surface the latter as an APIError
	// so callers can map the code and retry, instead of mis-decoding the error
	// body into an empty result (e.g. SignedURL.SignedURL="").
	if status == http.StatusAccepted {
		if e, ok := decodeAPIError(status, data).(*APIError); ok && e.Code != "HTTPError" {
			return e
		}
	}
	if out != nil {
		if err := json.Unmarshal(data, out); err != nil {
			return fmt.Errorf("decode %s %s response: %w", method, path, err)
		}
	}
	return nil
}

func (c *Client) doOnce(ctx context.Context, method, path string, headers map[string]string, body any, tok string) (int, []byte, error) {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return 0, nil, err
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(c.BaseURL, "/")+path, reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+tok)
	// /me/* routes are edge-gated: without Accept: application/json the edge
	// serves the Next SPA HTML (not the BFF JSON), breaking wallet_balance /
	// forge_result (§7.27). Set it for every call; callers can override.
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := c.httpc().Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return 0, nil, err
	}
	return resp.StatusCode, data, nil
}

func decodeAPIError(status int, body []byte) error {
	var wire struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(body, &wire); err == nil && wire.Error.Code != "" {
		return &APIError{HTTPStatus: status, Code: wire.Error.Code, Message: wire.Error.Message}
	}
	return &APIError{HTTPStatus: status, Code: "HTTPError", Message: strings.TrimSpace(string(body))}
}

// ---- typed surface used by the tools ----

// ForgeAccepted is the 202 body of POST /v1/forge.
type ForgeAccepted struct {
	ForgeID string `json:"forge_id"`
	Status  string `json:"status"`
}

// SubmitForge submits a forge order (api_spec §5).
func (c *Client) SubmitForge(ctx context.Context, intentBrief, materialsRef, idemKey string) (ForgeAccepted, error) {
	body := map[string]string{"intent_brief": intentBrief}
	if materialsRef != "" {
		body["materials_ref"] = materialsRef
	}
	headers := map[string]string{}
	if idemKey != "" {
		headers["Idempotency-Key"] = idemKey
	}
	var out ForgeAccepted
	err := c.Do(ctx, http.MethodPost, "/v1/forge", headers, body, &out)
	return out, err
}

// ForgeJob reads GET /v1/forge/:id as a raw document (the JobView shape
// is owned by the nailforge service; the tool layer projects it).
func (c *Client) ForgeJob(ctx context.Context, id string) (map[string]any, error) {
	var out map[string]any
	err := c.Do(ctx, http.MethodGet, "/v1/forge/"+id, nil, nil, &out)
	return out, err
}

// Wallet reads the BFF wallet view (GET /me/wallet).
func (c *Client) Wallet(ctx context.Context) (map[string]any, error) {
	var out map[string]any
	err := c.Do(ctx, http.MethodGet, "/me/wallet", nil, nil, &out)
	return out, err
}

// ListItems pages a BFF list endpoint (cursor pagination) and returns every
// item. basePath may already carry query params. Capped at 500 pages.
func (c *Client) ListItems(ctx context.Context, basePath string) ([]map[string]any, error) {
	sep := "?"
	if strings.Contains(basePath, "?") {
		sep = "&"
	}
	var all []map[string]any
	cursor := ""
	for i := 0; i < 500; i++ {
		path := basePath + sep + "limit=100"
		if cursor != "" {
			path += "&cursor=" + url.QueryEscape(cursor)
		}
		var page struct {
			Items  []map[string]any `json:"items"`
			Cursor *string          `json:"cursor"`
		}
		if err := c.Do(ctx, http.MethodGet, path, nil, nil, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Items...)
		if page.Cursor == nil || *page.Cursor == "" {
			break
		}
		cursor = *page.Cursor
	}
	return all, nil
}

// SignedURL is the {signed_url, expires_at} body shared by the owner
// and buyer download paths.
type SignedURL struct {
	SignedURL string `json:"signed_url"`
	ExpiresAt string `json:"expires_at"`
}

// SkillArtifactURL resolves the OWNER retrieval path
// (GET /me/skills/:id/download, api_spec §5.1/§7.2).
func (c *Client) SkillArtifactURL(ctx context.Context, skillID string) (SignedURL, error) {
	var out SignedURL
	err := c.Do(ctx, http.MethodGet, "/me/skills/"+skillID+"/download", nil, nil, &out)
	return out, err
}

// AssetDownloadURL resolves the BUYER entitlement path
// (GET /v1/assets/:asset_ref/download).
func (c *Client) AssetDownloadURL(ctx context.Context, assetRef string) (SignedURL, error) {
	var out SignedURL
	err := c.Do(ctx, http.MethodGet, "/v1/assets/"+escapePathSegment(assetRef)+"/download", nil, nil, &out)
	return out, err
}

// FetchURL downloads a (signed, pre-authorized) URL body.
func (c *Client) FetchURL(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpc().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("download failed: http %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 64<<20))
}

func escapePathSegment(s string) string {
	// asset_ref carries slashes (e.g. nail_packs/foo.tar.gz) and must be
	// a single path segment on the wire (e2e_smoke.sh urlencodes too).
	replacer := strings.NewReplacer("%", "%25", "/", "%2F", "?", "%3F", "#", "%23", " ", "%20")
	return replacer.Replace(s)
}
