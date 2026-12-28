package security

import (
	"github.com/EdwinRincon/browersfc-api/config"
	"github.com/gin-gonic/gin"
)

// SetSecureCookie sets a cookie with security configurations from the app config
func SetSecureCookie(c *gin.Context, name, value string, maxAge int) {
	cfg := config.Config.CookieConfig
	c.SetSameSite(cfg.SameSite)
	c.SetCookie(
		name,
		value,
		maxAge,
		cfg.Path,
		cfg.Domain,
		cfg.Secure,
		cfg.HTTPOnly,
	)
}
