package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestReadListParamsIgnoresPagesOutOfRange(t *testing.T) {
	for query, want := range map[string]int{"page=3": 3, "page=-1": 0, "page=9223372036854775807": 0, "page=x": 0} {
		c, _ := gin.CreateTestContext(httptest.NewRecorder())
		c.Request = httptest.NewRequest(http.MethodGet, "/?"+query, nil)
		if got := readListParams(c, "id", "asc", maxPageSize).page; got != want {
			t.Errorf("%s: page = %d, want %d", query, got, want)
		}
	}
}
