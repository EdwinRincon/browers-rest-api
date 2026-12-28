package middleware

import (
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/EdwinRincon/browersfc-api/helper"
	"github.com/gin-gonic/gin"
)

const (
	rateWindow = time.Minute
	// maxRequests is how many requests a client can make in each window.
	maxRequests = 600
	// maxAuthRequests is lower because these requests write to the database. It leaves room for
	// a whole team that logs in from the same Wi-Fi network, with two requests per login.
	maxAuthRequests = 60
	// maxWebsiteRequests is for the pages that the website prepares for all its visitors.
	maxWebsiteRequests = 6000

	authPathPrefix          = "/api/auth/"
	notificationsPathPrefix = "/api/notifications/subscriptions"
)

// RateLimitMiddleware limits the requests of each client. The counters are in memory, so every
// instance of the API has its own.
func RateLimitMiddleware() gin.HandlerFunc {
	all := newRateLimiter(maxRequests)
	auth := newRateLimiter(maxAuthRequests)
	website := newRateLimiter(maxWebsiteRequests)

	return func(c *gin.Context) {
		client := clientNetwork(c.ClientIP())
		now := time.Now()
		var allowed bool
		switch {
		case writesWithoutAccount(c.Request.URL.Path):
			allowed = auth.allow(client, now)
		case c.GetBool(fromWebsiteKey):
			allowed = website.allow(client, now)
		default:
			allowed = all.allow(client, now)
		}
		if !allowed {
			c.Header("Retry-After", strconv.Itoa(int(rateWindow/time.Second)))
			helper.WriteErrorResponse(c, helper.NewTooManyRequestsError())
			c.Abort()
			return
		}
		c.Next()
	}
}

func writesWithoutAccount(path string) bool {
	return strings.HasPrefix(path, authPathPrefix) || strings.HasPrefix(path, notificationsPathPrefix)
}

// rateLimiter counts the requests of each client in fixed windows. Every window starts with
// an empty map, so old clients take no memory.
type rateLimiter struct {
	limit int

	mu      sync.Mutex
	counts  map[string]int
	resetAt time.Time
}

func newRateLimiter(limit int) *rateLimiter {
	return &rateLimiter{limit: limit}
}

func (l *rateLimiter) allow(client string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	if !now.Before(l.resetAt) {
		l.counts = make(map[string]int)
		l.resetAt = now.Add(rateWindow)
	}
	if l.counts[client] >= l.limit {
		return false
	}
	l.counts[client]++
	return true
}

// clientNetwork groups the IPv6 addresses by /64, because one client usually has a whole one.
func clientNetwork(ip string) string {
	addr, err := netip.ParseAddr(ip)
	if err != nil || addr.Unmap().Is4() {
		return ip
	}
	prefix, err := addr.WithZone("").Prefix(64)
	if err != nil {
		return ip
	}
	return prefix.String()
}
