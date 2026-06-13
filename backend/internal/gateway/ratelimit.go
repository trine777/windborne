package gateway

import (
	"math"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// rateLimiter implements the S6 per-IP token buckets: a global bucket
// (RATE_LIMIT_GLOBAL req/min/IP) plus a stricter login-family bucket
// (RATE_LIMIT_LOGIN req/min/IP). A non-positive limit disables that
// bucket. In-process state only (single-station deployment; replica
// consistency via Redis is a deferred P2 item, gateway L3 §3.3).
type rateLimiter struct {
	mu           sync.Mutex
	now          func() time.Time
	globalPerMin int
	loginPerMin  int
	global       map[string]*bucket
	login        map[string]*bucket
}

type bucket struct {
	tokens float64
	last   time.Time
}

func newRateLimiter(globalPerMin, loginPerMin int, now func() time.Time) *rateLimiter {
	return &rateLimiter{
		now:          now,
		globalPerMin: globalPerMin,
		loginPerMin:  loginPerMin,
		global:       make(map[string]*bucket),
		login:        make(map[string]*bucket),
	}
}

// Allow consumes one token; for login-family requests the stricter
// login bucket gates first. Returns (false, retryAfterSeconds) when
// exhausted (-> 429 + Retry-After).
func (l *rateLimiter) Allow(ip string, loginFamily bool) (bool, int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	now := l.now()
	if loginFamily {
		if ok, retry := take(l.login, ip, l.loginPerMin, now); !ok {
			return false, retry
		}
	}
	return take(l.global, ip, l.globalPerMin, now)
}

func take(buckets map[string]*bucket, ip string, perMin int, now time.Time) (bool, int) {
	if perMin <= 0 {
		return true, 0
	}
	b, ok := buckets[ip]
	if !ok {
		b = &bucket{tokens: float64(perMin), last: now}
		buckets[ip] = b
	}
	ratePerSec := float64(perMin) / 60.0
	b.tokens = math.Min(float64(perMin), b.tokens+now.Sub(b.last).Seconds()*ratePerSec)
	b.last = now
	if b.tokens >= 1 {
		b.tokens--
		return true, 0
	}
	retry := int(math.Ceil((1 - b.tokens) / ratePerSec))
	if retry < 1 {
		retry = 1
	}
	return false, retry
}

// isLoginFamily covers the S6 login-family endpoints: login*, register,
// email verification start, password/reset and password/forgot (all
// public credential-guessing / enumeration surfaces; forgot per S11.2).
func isLoginFamily(path string) bool {
	return path == "/v1/auth/register" ||
		path == "/v1/auth/email/verification/start" ||
		path == "/v1/auth/password/reset" ||
		path == "/v1/auth/password/forgot" ||
		path == "/v1/auth/login" ||
		strings.HasPrefix(path, "/v1/auth/login/")
}

// clientIP trusts the first hop of X-Forwarded-For. Trust assumption:
// the only public entry is the front-proxy (compose edge network),
// which sets/appends XFF; gateway is not directly reachable, so the
// first hop is proxy-controlled, not client-forgeable.
func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		first := strings.TrimSpace(strings.SplitN(xff, ",", 2)[0])
		if first != "" {
			return first
		}
	}
	if host, _, err := net.SplitHostPort(r.RemoteAddr); err == nil {
		return host
	}
	return r.RemoteAddr
}
