// Package validator provides a validator instance for validating structs.
package validator

import (
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

// Validator is a struct that holds the validator instance.
type Validator struct {
	validate *validator.Validate
}

// NewValidator returns a new Validator instance.
func NewValidator() *Validator {
	return &Validator{
		validate: validator.New(validator.WithRequiredStructEnabled()),
	}
}

// ValidationError holds the error details for a validation error.
type ValidationError struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// Validate validates the given struct and returns a slice of ValidationError if any validation errors occur.
func (v *Validator) Validate(s interface{}) []ValidationError {
	err := v.validate.Struct(s)
	if err == nil {
		return nil
	}
	var errors []ValidationError

	validationErrors, ok := err.(validator.ValidationErrors)
	if !ok {
		return errors
	}
	for _, e := range validationErrors {
		errors = append(errors, ValidationError{
			Field:   strings.ToLower(e.Field()),
			Message: translateTag(e),
		})
	}
	return errors
}

func translateTag(e validator.FieldError) string {
	switch e.Tag() {
	case "required":
		return "field is required"
	case "email":
		return "invalid email"
	case "min":
		return fmt.Sprintf("field must be at least %s characters", e.Param())
	case "max":
		return fmt.Sprintf("field must be at most %s characters", e.Param())
	case "uuid4":
		return "invalid UUID"
	default:
		return "invalid value"
	}
}
