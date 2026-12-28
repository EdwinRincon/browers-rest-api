package validation

import (
	"errors"
	"testing"

	"github.com/gin-gonic/gin/binding"
)

func TestErrorsNameTheFieldsOfTheRequest(t *testing.T) {
	UseJSONNames()
	var request struct {
		FullName string `json:"full_name" binding:"required"`
		Shield   string `json:"shield,omitempty" binding:"omitempty,http_url"`
	}
	got := ExtractValidationErrors(binding.JSON.BindBody([]byte(`{"shield":"ftp://example.com"}`), &request))
	want := map[string]string{"full_name": "This field is required", "shield": "Must be an http or https URL"}
	if len(got) != len(want) || got["full_name"] != want["full_name"] || got["shield"] != want["shield"] {
		t.Errorf("errors = %v, want %v", got, want)
	}
	if got := ExtractValidationErrors(errors.New("other")); got != nil {
		t.Errorf("errors of another kind = %v, want none", got)
	}
}
