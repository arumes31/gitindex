package server

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"
	"time"

	"gitindex/internal/config"
	"gitindex/internal/imageproxy"
)

var testTrusted = []netip.Prefix{
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
}

func TestClientIPProxyHeaders(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.10:45678"
	r.Header.Set("CF-Connecting-IP", "203.0.113.10")
	r.Header.Set("X-Forwarded-For", "198.51.100.20, 10.0.0.20")
	r.Header.Set("X-Real-IP", "192.0.2.30")

	if got := clientIP(r, true, testTrusted); got != "203.0.113.10" {
		t.Fatalf("clientIP with CF header = %q, want 203.0.113.10", got)
	}

	r.Header.Del("CF-Connecting-IP")
	if got := clientIP(r, true, testTrusted); got != "198.51.100.20" {
		t.Fatalf("clientIP with X-Forwarded-For = %q, want 198.51.100.20", got)
	}

	r.Header.Del("X-Forwarded-For")
	if got := clientIP(r, true, testTrusted); got != "192.0.2.30" {
		t.Fatalf("clientIP with X-Real-IP = %q, want 192.0.2.30", got)
	}

	if got := clientIP(r, false, testTrusted); got != "10.0.0.10" {
		t.Fatalf("clientIP with trustProxy=false = %q, want 10.0.0.10", got)
	}
}

// Headers from an untrusted (directly connecting) peer must be ignored.
func TestClientIPIgnoresHeadersFromUntrustedPeer(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "198.51.100.99:1234"
	r.Header.Set("CF-Connecting-IP", "203.0.113.10")
	r.Header.Set("X-Forwarded-For", "203.0.113.11")
	r.Header.Set("X-Real-IP", "203.0.113.12")

	if got := clientIP(r, true, testTrusted); got != "198.51.100.99" {
		t.Fatalf("clientIP from untrusted peer = %q, want 198.51.100.99", got)
	}
}

// The right-most untrusted X-Forwarded-For hop wins; spoofed left entries don't.
func TestClientIPRightmostUntrustedXFF(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.10:45678"
	r.Header.Set("X-Forwarded-For", "1.2.3.4, 198.51.100.20, 10.0.0.20")

	if got := clientIP(r, true, testTrusted); got != "198.51.100.20" {
		t.Fatalf("clientIP = %q, want 198.51.100.20", got)
	}
}

// A proxy may add its own X-Forwarded-For line instead of extending the
// client's (HAProxy does); the client's line must not win.
func TestClientIPRepeatedXFFLines(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r.RemoteAddr = "10.0.0.10:45678"
	r.Header.Add("X-Forwarded-For", "1.2.3.4")
	r.Header.Add("X-Forwarded-For", "198.51.100.20")

	if got := clientIP(r, true, testTrusted); got != "198.51.100.20" {
		t.Fatalf("clientIP = %q, want 198.51.100.20", got)
	}
}

func TestRateLimiterSweepsIdleEntries(t *testing.T) {
	limiter := newRateLimiter(time.Second, 5)
	limiter.allow("203.0.113.1")
	limiter.visits["203.0.113.1"][0] = time.Now().Add(-time.Hour)
	limiter.lastSweep = time.Now().Add(-time.Hour)

	limiter.allow("203.0.113.2")

	if _, ok := limiter.visits["203.0.113.1"]; ok {
		t.Fatal("idle IP was not swept")
	}
}

func TestRateLimiterCapsTrackedIPs(t *testing.T) {
	limiter := newRateLimiter(time.Minute, 5)
	now := time.Now()
	limiter.lastSweep = now
	for i := range maxTrackedIPs {
		limiter.visits[fmt.Sprintf("ip-%d", i)] = []time.Time{now}
	}

	// A full limiter must not lock out every new visitor; it lets them
	// through without tracking them, so memory stays bounded.
	if ok, _ := limiter.allow("203.0.113.1"); !ok {
		t.Fatal("new IP denied because the limiter is full")
	}
	if _, tracked := limiter.visits["203.0.113.1"]; tracked {
		t.Fatal("new IP was tracked beyond maxTrackedIPs")
	}
	if ok, _ := limiter.allow("ip-1"); !ok {
		t.Fatal("already tracked IP was denied")
	}
}

func TestRateKeyGroupsIPv6By64(t *testing.T) {
	cases := map[string]string{
		"203.0.113.7":              "203.0.113.7",
		"::ffff:203.0.113.7":       "203.0.113.7",
		"2001:db8:1:2:aaaa::1":     "2001:db8:1:2::/64",
		"2001:db8:1:2:ffff:ffff::": "2001:db8:1:2::/64",
		"fe80::1%eth0":             "fe80::/64",
		"not-an-ip":                "not-an-ip",
	}
	for in, want := range cases {
		if got := rateKey(in); got != want {
			t.Errorf("rateKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestRateLimiterAllowsAndDenies(t *testing.T) {
	limiter := newRateLimiter(time.Minute, 2)

	if ok, _ := limiter.allow("203.0.113.1"); !ok {
		t.Fatal("first request was denied")
	}
	if ok, _ := limiter.allow("203.0.113.1"); !ok {
		t.Fatal("second request was denied")
	}
	if ok, retry := limiter.allow("203.0.113.1"); ok {
		t.Fatalf("third request was allowed, want denied, retry=%s", retry)
	}
	if ok, _ := limiter.allow("203.0.113.2"); !ok {
		t.Fatal("different IP should have its own limit")
	}
}

func TestRateLimitMiddlewareReturns429(t *testing.T) {
	s := &Server{
		cfg: config.Config{
			RateLimitEnabled:  true,
			RateLimitWindow:   time.Minute,
			RateLimitRequests: 1,
			TrustProxy:        true,
			TrustedProxies:    testTrusted,
		},
		limiter: newRateLimiter(time.Minute, 1),
	}
	handler := s.rateLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	first := httptest.NewRequest(http.MethodGet, "/", nil)
	first.RemoteAddr = "127.0.0.1:1234"
	first.Header.Set("CF-Connecting-IP", "203.0.113.50")
	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, first)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("first status = %d, want 204", rr.Code)
	}

	second := httptest.NewRequest(http.MethodGet, "/", nil)
	second.RemoteAddr = "127.0.0.1:1235"
	second.Header.Set("CF-Connecting-IP", "203.0.113.50")
	rr = httptest.NewRecorder()
	handler.ServeHTTP(rr, second)
	if rr.Code != http.StatusTooManyRequests {
		t.Fatalf("second status = %d, want 429", rr.Code)
	}
	if got := rr.Header().Get("Retry-After"); got == "" {
		t.Fatal("Retry-After header missing")
	}
}

func TestSecurityHeaders(t *testing.T) {
	s := &Server{}
	handler := s.securityHeaders(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	handler.ServeHTTP(rr, req)

	if got := rr.Header().Get("Content-Security-Policy"); got == "" {
		t.Fatal("Content-Security-Policy header missing")
	}
	if got := rr.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("X-Frame-Options = %q, want DENY", got)
	}
	if got := rr.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
}

func TestHSTSOnlyForHTTPSSite(t *testing.T) {
	for siteURL, want := range map[string]string{
		"https://example.com":   "max-age=31536000",
		"http://localhost:6541": "",
	} {
		s := &Server{cfg: config.Config{SiteURL: siteURL}}
		rr := httptest.NewRecorder()
		s.securityHeaders(http.NotFoundHandler()).ServeHTTP(rr, httptest.NewRequest(http.MethodGet, "/", nil))
		if got := rr.Header().Get("Strict-Transport-Security"); got != want {
			t.Errorf("SiteURL %s: Strict-Transport-Security = %q, want %q", siteURL, got, want)
		}
	}
}

// The header avatar goes through /img, which refuses unsigned URLs.
func TestBaseSignsAvatar(t *testing.T) {
	s := &Server{
		cfg:    config.Config{GitHubUser: "u", SiteURL: "https://example.com"},
		images: imageproxy.New(nil, 0, []byte("secret")),
	}
	d := s.base(httptest.NewRequest(http.MethodGet, "/", nil))
	rr := httptest.NewRecorder()
	s.images.ServeHTTP(rr, httptest.NewRequest(http.MethodGet, d.Avatar+"x", nil))
	if !strings.Contains(d.Avatar, "&s=") || rr.Code != http.StatusForbidden {
		t.Fatalf("Avatar = %q (tampered status %d), want a signed /img URL", d.Avatar, rr.Code)
	}
	if d.OGImage != "https://example.com"+d.Avatar {
		t.Fatalf("OGImage = %q, want site URL + avatar", d.OGImage)
	}
}

// sweep and Retry-After rely on visits being in time order, also when a
// request had to wait for the lock while another one was admitted.
func TestRateLimiterKeepsVisitsInOrder(t *testing.T) {
	limiter := newRateLimiter(time.Minute, 5)
	limiter.mu.Lock()
	done := make(chan struct{})
	go func() {
		defer close(done)
		limiter.allow("203.0.113.1")
	}()
	time.Sleep(50 * time.Millisecond) // let allow reach the lock
	limiter.visits["203.0.113.1"] = []time.Time{time.Now()}
	limiter.mu.Unlock()
	<-done

	visits := limiter.visits["203.0.113.1"]
	if len(visits) != 2 || visits[1].Before(visits[0]) {
		t.Fatalf("visits out of order: %v", visits)
	}
}
