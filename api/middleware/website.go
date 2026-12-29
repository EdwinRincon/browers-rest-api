package middleware

import (
	"crypto/subtle"
	"net"
	"net/netip"

	"github.com/gin-gonic/gin"
)

const (
	websiteSecretHeader = "X-Website-Secret" // #nosec G101 -- name of a header, not a secret
	visitorIPHeader     = "X-Visitor-IP"

	// fromWebsiteKey marks the requests that the website makes for nobody in particular.
	fromWebsiteKey = "from_website"
)

// WebsiteVisitorMiddleware replaces the address of the website with the one of its visitor, so
// that the limits and the logs see the person behind each request. Only the website knows the
// secret. Without one, or with a wrong one, the headers have no effect.
//
// clientIPHeader is the one that holds the address of each client, if there is one. Register the
// middleware first: everything that uses the IP address must run after it.
func WebsiteVisitorMiddleware(secret []byte, clientIPHeader string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.Request.Header
		sent := header.Get(websiteSecretHeader)
		visitor, err := netip.ParseAddr(header.Get(visitorIPHeader))
		header.Del(websiteSecretHeader)
		header.Del(visitorIPHeader)

		fromWebsite := len(secret) > 0 && subtle.ConstantTimeCompare([]byte(sent), secret) == 1
		switch {
		case fromWebsite && err != nil:
			c.Set(fromWebsiteKey, true)
		case fromWebsite:
			c.Request.RemoteAddr = net.JoinHostPort(visitor.Unmap().String(), "0")
			// They describe the way to the website, not to its visitor
			header.Del("X-Forwarded-For")
			header.Del("X-Real-IP")
			header.Del(clientIPHeader)
		}
		c.Next()
	}
}
