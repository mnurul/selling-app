package utils

import (
	"errors"
	"fmt"
	"strings"

	"github.com/go-playground/validator/v10"
)

func ErrorMessage(err error) string {
	var ve validator.ValidationErrors

	if errors.As(err, &ve) {
		fieldErr := ve[0]
		field := strings.ToLower(fieldErr.Field())

		switch fieldErr.Tag() {
		case "required":
			return fmt.Sprintf("%s is required", field)
		case "email":
			return fmt.Sprintf("%s format is invalid", field)
		case "min":
			return fmt.Sprintf("%s must be at least %s characters", field, fieldErr.Param())
		default:
			return fmt.Sprintf("%s is invalid", field)
		}
	}
	return "invalid request body"
}
