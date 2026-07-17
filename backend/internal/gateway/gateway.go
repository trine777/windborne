package gateway

import (
	"net/http"
	"net/http/httputil"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/windborne/backend/internal/shared/auth"
	"github.com/windborne/backend/internal/shared/config"
	"github.com/windborne/backend/internal/shared/httpapi"
)

const accountIDHeader = "X-Account-Id"

type route struct {
	target *url.URL
	public bool
}

type Handler struct {
	cfg       config.Config
	now       func() time.Time
	transport http.RoundTripper
	limiter   *rateLimiter
	metrics   *Metrics
	releases  blobStore
}

func Install(mux *http.ServeMux, cfg config.Config) {
	New(cfg).Register(mux)
}

func New(cfg config.Config) *Handler {
	return NewWithClock(cfg, time.Now)
}

func NewWithClock(cfg config.Config, now func() time.Time) *Handler {
	if now == nil {
		now = time.Now
	}
	return &Handler{
		cfg:     cfg,
		now:     now,
		limiter: newRateLimiter(cfg.RateLimitGlobal, cfg.RateLimitLogin, now),
	}
}

// SetMetrics wires the gateway domain metrics (observability_spec §1.1).
func (h *Handler) SetMetrics(m *Metrics) {
	h.metrics = m
}

func (h *Handler) Register(mux *http.ServeMux) {
	mux.Handle("/", h)
}

func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// S6 rate limit: global 100 req/min/IP, login family 5 req/min/IP.
	if ok, retryAfter := h.limiter.Allow(clientIP(r), isLoginFamily(r.URL.Path)); !ok {
		w.Header().Set("Retry-After", strconv.Itoa(retryAfter))
		httpapi.Error(w, http.StatusTooManyRequests, "RateLimited", "too many requests")
		return
	}
	// /internal/** (incl. /internal/ops/*) is never proxied (S4).
	if strings.HasPrefix(r.URL.Path, "/internal/") || r.URL.Path == "/internal" {
		http.NotFound(w, r)
		return
	}
	// Public self-hosted MCP binary distribution (mcp_access_spec §9):
	// served before routeFor so it never hits a downstream proxy and is
	// reachable without a JWT.
	if r.URL.Path == "/v1/mcp/releases" || strings.HasPrefix(r.URL.Path, "/v1/mcp/releases/") {
		h.serveMCPReleases(w, r)
		return
	}
	if r.URL.Path == "/me" || strings.HasPrefix(r.URL.Path, "/me/") {
		h.serveMe(w, r)
		return
	}
	rt, ok := h.routeFor(r.URL.Path)
	if !ok {
		http.NotFound(w, r)
		return
	}
	if !rt.public {
		claims, ok := h.verify(w, r)
		if !ok {
			return
		}
		h.proxyTo(rt.target, claims.Subject, "").ServeHTTP(w, r)
		return
	}
	h.proxyTo(rt.target, "", "").ServeHTTP(w, r)
}

func (h *Handler) verify(w http.ResponseWriter, r *http.Request) (auth.Claims, bool) {
	token, ok := bearerToken(r.Header.Get("Authorization"))
	if !ok {
		httpapi.Error(w, http.StatusUnauthorized, "AuthFailed", "authentication required")
		return auth.Claims{}, false
	}
	claims, err := auth.VerifyAccessToken(token, h.cfg.GatewayJWTPublicKeys, h.now())
	if err != nil {
		httpapi.Error(w, http.StatusUnauthorized, "AuthFailed", "authentication required")
		return auth.Claims{}, false
	}
	return claims, true
}

func (h *Handler) routeFor(path string) (route, bool) {
	switch {
	case path == "/v1/auth/password/change":
		// O10: change-password is the one jwt-gated /v1/auth endpoint.
		return h.mustRoute(h.cfg.AccountURL, false)
	case path == "/v1/auth" || strings.HasPrefix(path, "/v1/auth/"):
		return h.mustRoute(h.cfg.AccountURL, true)
	case path == "/webhooks/wechat" || path == "/webhooks/wechatpay" || path == "/webhooks/usdt":
		// Streaming raw reverse proxy, no JWT (S4): raw body/query are
		// the signature payloads, never rewritten.
		return h.mustRoute(h.cfg.PaymentURL, true)
	case path == "/v1/wallet/balance":
		// The only public wallet face is the subject-bound balance read.
		// Reserve/commit/release/credit are internal settlement primitives
		// and deliberately have no gateway route.
		return h.mustRoute(h.cfg.AccountURL, false)
	case path == "/v1/products" || strings.HasPrefix(path, "/v1/products/"):
		// Product reads are public (api_spec §6: anonymous direct-link
		// purchase page / SSG fetch). Commerce only exposes GET here;
		// order creation below stays jwt-gated.
		return h.mustRoute(h.cfg.CommerceURL, true)
	case path == "/v1/recharge/preview" || strings.HasPrefix(path, "/v1/recharge/"):
		// Recharge quote is pure pricing math (no PII); public like
		// product reads so the wallet UI previews credits/discount from
		// the one authoritative ladder.
		return h.mustRoute(h.cfg.CommerceURL, true)
	case path == "/v1/orders" || strings.HasPrefix(path, "/v1/orders/"):
		return h.mustRoute(h.cfg.CommerceURL, false)
	case path == "/v1/payout" || strings.HasPrefix(path, "/v1/payout/"):
		return h.mustRoute(h.cfg.PaymentURL, false)
	case path == "/v1/assets" || strings.HasPrefix(path, "/v1/assets/"),
		path == "/v1/entitlements" || strings.HasPrefix(path, "/v1/entitlements/"):
		return h.mustRoute(h.cfg.EntitlementURL, false)
	case path == "/v1/forge" || strings.HasPrefix(path, "/v1/forge/"),
		path == "/v1/skills" || strings.HasPrefix(path, "/v1/skills/"):
		return h.mustRoute(h.cfg.NailforgeURL, false)
	case path == "/v1/feedback" || strings.HasPrefix(path, "/v1/feedback/"):
		// Feedback intake + submitter read-back land in the admin service
		// (admin_console_spec §3 A1/U1/U2); /admin/** itself is never
		// routed here.
		return h.mustRoute(h.cfg.AdminURL, false)
	default:
		return route{}, false
	}
}

func (h *Handler) mustRoute(rawURL string, public bool) (route, bool) {
	target, err := parseTarget(rawURL)
	if err != nil {
		return route{}, false
	}
	return route{target: target, public: public}, true
}

func proxyTo(target *url.URL, accountID string, internalToken string) http.Handler {
	return reverseProxy(target, func(out *http.Request) {
		stripSpoofableHeaders(out.Header)
		if accountID != "" {
			out.Header.Set(accountIDHeader, accountID)
		}
		if internalToken != "" {
			out.Header.Set("X-Internal-Token", internalToken)
		}
	})
}

func reverseProxy(target *url.URL, mutate func(*http.Request)) http.Handler {
	proxy := httputil.NewSingleHostReverseProxy(target)
	originalDirector := proxy.Director
	proxy.Director = func(out *http.Request) {
		originalDirector(out)
		if mutate != nil {
			mutate(out)
		}
	}
	return proxy
}

func (h *Handler) proxyTo(target *url.URL, accountID string, internalToken string) http.Handler {
	proxy := proxyTo(target, accountID, internalToken)
	if h.transport != nil {
		if rp, ok := proxy.(*httputil.ReverseProxy); ok {
			rp.Transport = h.transport
		}
	}
	return proxy
}

func bearerToken(header string) (string, bool) {
	scheme, token, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(token) == "" {
		return "", false
	}
	return strings.TrimSpace(token), true
}

func stripSpoofableHeaders(header http.Header) {
	for _, key := range []string{
		"X-Account-Id",
		"X-User-Id",
		"X-Account-ID",
		"X-User-ID",
		"X-Authenticated-User",
		"X-Authenticated-User-Id",
		"X-Forwarded-User",
		"X-Internal-Token",
	} {
		header.Del(key)
	}
}

func parseTarget(rawURL string) (*url.URL, error) {
	return url.Parse(rawURL)
}
