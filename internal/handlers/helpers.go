package handlers

import "github.com/go-playground/validator/v10"

// mapValidationErrors converts validator.ValidationErrors into a user-friendly map.
func mapValidationErrors(err error) map[string]string {
	errors := make(map[string]string)
	if validationErrors, ok := err.(validator.ValidationErrors); ok {
		for _, e := range validationErrors {
			errors[e.Field()] = getValidationErrorMessage(e)
		}
	}
	return errors
}

// getValidationErrorMessage returns a user-friendly error message for validation errors.
func getValidationErrorMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return "This field is required"
	case "min":
		return "Value is too short or too small"
	case "max":
		return "Value is too long or too large"
	case "isbn":
		return "Invalid ISBN format"
	default:
		return "Invalid value"
	}
}
