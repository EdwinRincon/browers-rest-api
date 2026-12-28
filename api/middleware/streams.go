package middleware

import (
	"sync"

	"github.com/gin-gonic/gin"

	"github.com/EdwinRincon/browersfc-api/helper"
)

const (
	// maxStreams is far above the audience of the club, and little work for a small server.
	maxStreams = 500
	// maxClientStreams leaves room for the public of a match behind the same mobile network.
	maxClientStreams = 100
)

// StreamLimitMiddleware limits the connections that stay open, in total and for each client.
func StreamLimitMiddleware() gin.HandlerFunc {
	streams := newStreamLimiter(maxStreams, maxClientStreams)
	return func(c *gin.Context) {
		client := ClientNetwork(c.ClientIP())
		if !streams.open(client) {
			helper.WriteErrorResponse(c, helper.NewTooManyRequestsError())
			c.Abort()
			return
		}
		defer streams.close(client)
		c.Next()
	}
}

type streamLimiter struct {
	max, maxPerClient int

	mu        sync.Mutex
	total     int
	perClient map[string]int
}

func newStreamLimiter(maxTotal, maxPerClient int) *streamLimiter {
	return &streamLimiter{max: maxTotal, maxPerClient: maxPerClient, perClient: make(map[string]int)}
}

func (l *streamLimiter) open(client string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.total >= l.max || l.perClient[client] >= l.maxPerClient {
		return false
	}
	l.total++
	l.perClient[client]++
	return true
}

func (l *streamLimiter) close(client string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.total--
	l.perClient[client]--
	if l.perClient[client] == 0 {
		delete(l.perClient, client)
	}
}
