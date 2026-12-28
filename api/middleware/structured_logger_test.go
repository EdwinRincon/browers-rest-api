package middleware

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/EdwinRincon/browersfc-api/pkg/logger"
	"github.com/gin-gonic/gin"
)

func TestStructuredLogger(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var logs bytes.Buffer
	logger.Setup(logger.LogConfig{Output: &logs, Format: logger.JSONFormat})

	var requestID string
	r := gin.New()
	r.Use(StructuredLogger())
	r.GET("/callback", func(c *gin.Context) {
		requestID, _ = logger.GetRequestID(c.Request.Context())
		c.Status(http.StatusOK)
	})
	req := httptest.NewRequest(http.MethodGet, "/callback?code=secret-code&state=secret-state&page=2", nil)
	req.Header.Set("X-Request-ID", "req-1")
	r.ServeHTTP(httptest.NewRecorder(), req)

	if requestID != "req-1" {
		t.Errorf("request ID in request context = %q, want req-1", requestID)
	}
	if strings.Contains(logs.String(), "secret-") {
		t.Errorf("OAuth credentials were logged: %s", logs.String())
	}
	if !strings.Contains(logs.String(), "page=2") {
		t.Errorf("ordinary query parameters are missing: %s", logs.String())
	}
}
