package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

const websiteSecret = "0123456789abcdef0123456789abcdef"

func newLimitedRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(WebsiteVisitorMiddleware([]byte(websiteSecret)), RateLimitMiddleware())
	answer := func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) }
	r.POST("/api/auth/login/begin", answer)
	r.GET("/api/club", answer)
	return r
}

func send(r *gin.Engine, method, path, remoteIP, secret, visitorIP string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, nil)
	req.RemoteAddr = remoteIP + ":1234"
	if secret != "" {
		req.Header.Set(websiteSecretHeader, secret)
	}
	if visitorIP != "" {
		req.Header.Set(visitorIPHeader, visitorIP)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func TestOneVisitorCannotLockOutTheOthers(t *testing.T) {
	const website = "203.0.113.1"
	r := newLimitedRouter()
	begin := func(secret, visitor string) int {
		return send(r, http.MethodPost, "/api/auth/login/begin", website, secret, visitor).Code
	}
	for i := range maxAuthRequests {
		if code := begin(websiteSecret, "198.51.100.1"); code != http.StatusOK {
			t.Fatalf("request %d = %d, want 200", i+1, code)
		}
	}
	if code := begin(websiteSecret, "198.51.100.1"); code != http.StatusTooManyRequests {
		t.Errorf("request over the limit = %d, want 429", code)
	}
	if code := begin(websiteSecret, "198.51.100.2"); code != http.StatusOK {
		t.Errorf("another visitor = %d, want 200", code)
	}
	if w := send(r, http.MethodGet, "/api/club", "198.51.100.1", "", ""); w.Code != http.StatusOK {
		t.Errorf("public data after too many logins = %d, want 200", w.Code)
	}
}

func TestWebsiteHasItsOwnLimitForSharedPages(t *testing.T) {
	r := newLimitedRouter()
	for i := range maxRequests + 1 {
		if w := send(r, http.MethodGet, "/api/club", "203.0.113.1", websiteSecret, ""); w.Code != http.StatusOK {
			t.Fatalf("website request %d = %d, want 200", i+1, w.Code)
		}
	}
	for range maxRequests {
		send(r, http.MethodGet, "/api/club", "198.51.100.1", "guess", "")
	}
	if w := send(r, http.MethodGet, "/api/club", "198.51.100.1", "guess", ""); w.Code != http.StatusTooManyRequests {
		t.Errorf("client over the limit = %d, want 429", w.Code)
	}
}

func TestVisitorAddressNeedsTheSecret(t *testing.T) {
	r := newLimitedRouter()
	for name, tt := range map[string]struct{ secret, visitor, want string }{
		"website":        {websiteSecret, "198.51.100.1", "198.51.100.1"},
		"no secret":      {"", "198.51.100.1", "203.0.113.1"},
		"wrong secret":   {"guess", "198.51.100.1", "203.0.113.1"},
		"not an address": {websiteSecret, "x", "203.0.113.1"},
	} {
		if got := send(r, http.MethodGet, "/api/club", "203.0.113.1", tt.secret, tt.visitor).Body.String(); got != tt.want {
			t.Errorf("%s: client = %s, want %s", name, got, tt.want)
		}
	}

	unconfigured := gin.New()
	unconfigured.Use(WebsiteVisitorMiddleware(nil))
	unconfigured.GET("/", func(c *gin.Context) { c.String(http.StatusOK, c.ClientIP()) })
	if got := send(unconfigured, http.MethodGet, "/", "203.0.113.1", "", "198.51.100.1").Body.String(); got != "203.0.113.1" {
		t.Errorf("without a configured secret: client = %s, want the sender", got)
	}
}

func TestRateLimiterStartsAgainInEachWindow(t *testing.T) {
	limiter := newRateLimiter(1)
	now := time.Now()
	for _, step := range []struct {
		after time.Duration
		want  bool
	}{{0, true}, {rateWindow - 1, false}, {rateWindow, true}} {
		if got := limiter.allow("a", now.Add(step.after)); got != step.want {
			t.Errorf("allowed after %v = %v, want %v", step.after, got, step.want)
		}
	}
}

func TestClientNetworkGroupsIPv6(t *testing.T) {
	for ip, want := range map[string]string{
		"198.51.100.1": "198.51.100.1", "2001:db8::1": "2001:db8::/64", "2001:db8::ffff:2": "2001:db8::/64", "": "",
	} {
		if got := clientNetwork(ip); got != want {
			t.Errorf("clientNetwork(%q) = %q, want %q", ip, got, want)
		}
	}
}
