// Package validation turns the errors of the request binding into messages for the clients.
package validation

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

// UseJSONNames makes the binding errors name each field as in the request, so that clients
// can match them. Call it once, before serving requests.
func UseJSONNames() {
	if engine, ok := binding.Validator.Engine().(*validator.Validate); ok {
		engine.RegisterTagNameFunc(jsonName)
	}
}

func jsonName(field reflect.StructField) string {
	name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
	if name == "-" {
		return ""
	}
	return name
}

// ExtractValidationErrors returns a message for each invalid field, or nil for other errors.
func ExtractValidationErrors(err error) map[string]string {
	var fieldErrors validator.ValidationErrors
	if !errors.As(err, &fieldErrors) {
		return nil
	}
	messages := make(map[string]string, len(fieldErrors))
	for _, fieldErr := range fieldErrors {
		messages[fieldErr.Field()] = getErrorMessage(fieldErr)
	}
	return messages
}

// messageFunc defines a function type for generating error messages
type messageFunc func(fieldErr validator.FieldError) string

// registry of validation tag -> message generator
var messageRegistry = map[string]messageFunc{
	"required": func(_ validator.FieldError) string {
		return "This field is required"
	},
	"min": func(fe validator.FieldError) string {
		return fmt.Sprintf("Should be at least %s characters long", fe.Param())
	},
	"max": func(fe validator.FieldError) string {
		return fmt.Sprintf("Should not exceed %s characters", fe.Param())
	},
	"email": func(_ validator.FieldError) string {
		return "Invalid email format"
	},
	"http_url": func(_ validator.FieldError) string {
		return "Must be an http or https URL"
	},
	"len=0|http_url": func(_ validator.FieldError) string {
		return "Must be empty or an http or https URL"
	},
	"len=0|len=2": func(_ validator.FieldError) string {
		return "Must be empty or exactly 2 characters long"
	},
	"gte": func(fe validator.FieldError) string {
		return fmt.Sprintf("Should be greater than or equal to %s", fe.Param())
	},
	"lte": func(fe validator.FieldError) string {
		return fmt.Sprintf("Should be less than or equal to %s", fe.Param())
	},
	"len": func(fe validator.FieldError) string {
		return fmt.Sprintf("Should be exactly %s characters long", fe.Param())
	},
	"oneof": func(fe validator.FieldError) string {
		return fmt.Sprintf("Should be one of: %s", fe.Param())
	},
}

func getErrorMessage(fieldErr validator.FieldError) string {
	if msgFunc, exists := messageRegistry[fieldErr.Tag()]; exists {
		return msgFunc(fieldErr)
	}
	// fallback if tag is not in registry
	return fmt.Sprintf("Failed validation on '%s'", fieldErr.Tag())
}
