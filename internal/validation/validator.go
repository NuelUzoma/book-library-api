// internal/validation/validator.go
package validation

import (
	"regexp"
	"strings"

	serviceerrors "github.com/nueluzoma/book-library-api/internal/errors"
)

// EmailRegex is a more comprehensive email validation pattern
var EmailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

// ValidateRegisterRequest validates user registration input
func ValidateRegisterRequest(name, email, password string) error {
	// Validate name
	if err := ValidateName(name); err != nil {
		return err
	}

	// Validate email
	if err := ValidateEmail(email); err != nil {
		return err
	}

	// Validate password
	if err := ValidatePassword(password); err != nil {
		return err
	}

	return nil
}

// ValidateLoginRequest validates user login input
func ValidateLoginRequest(email, password string) error {
	// Validate email
	if err := ValidateEmail(email); err != nil {
		return err
	}

	// Validate password is not empty
	if strings.TrimSpace(password) == "" {
		return serviceerrors.ErrInvalidPassword
	}

	return nil
}

// ValidateName validates user name
func ValidateName(name string) error {
	name = strings.TrimSpace(name)
	
	if name == "" {
		return serviceerrors.ErrInvalidInput
	}
	
	if len(name) < 2 {
		return serviceerrors.ErrInvalidInput
	}
	
	if len(name) > 100 {
		return serviceerrors.ErrInvalidInput
	}
	
	return nil
}

// ValidateEmail validates email format and domain
func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)
	
	if email == "" {
		return serviceerrors.ErrInvalidEmail
	}
	
	if len(email) > 254 { // RFC 5321 limit
		return serviceerrors.ErrInvalidEmail
	}
	
	if !EmailRegex.MatchString(email) {
		return serviceerrors.ErrInvalidEmail
	}
	
	// Additional checks for common invalid patterns
	if strings.Contains(email, "..") || // consecutive dots
		strings.HasPrefix(email, ".") || // starts with dot
		strings.HasSuffix(email, ".") || // ends with dot
		strings.Count(email, "@") != 1 { // must have exactly one @
		return serviceerrors.ErrInvalidEmail
	}
	
	// Check domain part has at least one dot and valid TLD
	parts := strings.Split(email, "@")
	if len(parts) != 2 {
		return serviceerrors.ErrInvalidEmail
	}
	
	domain := parts[1]
	if !strings.Contains(domain, ".") {
		return serviceerrors.ErrInvalidEmail
	}
	
	// Check TLD is at least 2 characters
	domainParts := strings.Split(domain, ".")
	if len(domainParts) < 2 {
		return serviceerrors.ErrInvalidEmail
	}
	
	tld := domainParts[len(domainParts)-1]
	if len(tld) < 2 {
		return serviceerrors.ErrInvalidEmail
	}
	
	return nil
}

// ValidatePassword validates password strength
func ValidatePassword(password string) error {
	if password == "" {
		return serviceerrors.ErrPasswordTooShort
	}
	
	if len(password) < 8 {
		return serviceerrors.ErrPasswordTooShort
	}
	
	if len(password) > 128 {
		return serviceerrors.ErrInvalidInput
	}
	
	// Check for at least one uppercase, lowercase, digit, and special character
	// var (
	// 	hasUpper   = false
	// 	hasLower   = false
	// 	hasDigit   = false
	// 	hasSpecial = false
	// )
	
	// for _, char := range password {
	// 	switch {
	// 	case unicode.IsUpper(char):
	// 		hasUpper = true
	// 	case unicode.IsLower(char):
	// 		hasLower = true
	// 	case unicode.IsDigit(char):
	// 		hasDigit = true
	// 	case unicode.IsPunct(char) || unicode.IsSymbol(char):
	// 		hasSpecial = true
	// 	}
	// }
	
	// if !hasUpper || !hasLower || !hasDigit || !hasSpecial {
	// 	return serviceerrors.ErrWeakPassword
	// }
	
	return nil
}

// ValidateRole validates user role
func ValidateRole(role string) error {
	role = strings.TrimSpace(strings.ToLower(role))
	
	validRoles := map[string]bool{
		"user":  true,
		"admin": true,
	}
	
	if !validRoles[role] {
		return serviceerrors.ErrInvalidInput
	}
	
	return nil
}

// ValidateUpdateUserRequest validates user update input
func ValidateUpdateUserRequest(name, email *string) error {
	if name != nil {
		if err := ValidateName(*name); err != nil {
			return err
		}
	}
	
	if email != nil {
		if err := ValidateEmail(*email); err != nil {
			return err
		}
	}
	
	return nil
}