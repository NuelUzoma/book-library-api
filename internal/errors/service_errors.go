package errors

import "errors"

// Book service errors
var (
	ErrBookNotFound      = errors.New("book not found")
	ErrISBNAlreadyExists = errors.New("book with this ISBN already exists")
)

// Author service errors
var (
	ErrAuthorNotFound    = errors.New("author not found")
	ErrAuthorHasBooks = errors.New("cannot delete author with existing books")
)

// User service errors
var (
	ErrUserNotFound           = errors.New("user not found")
	ErrUserAlreadyExists      = errors.New("user already exists")
	ErrEmailAlreadyExists     = errors.New("user with this email already exists")
	ErrUsernameAlreadyExists  = errors.New("user with this username already exists")
	ErrInvalidCredentials     = errors.New("invalid credentials")
	ErrInvalidPassword        = errors.New("invalid password")
	ErrPasswordTooShort       = errors.New("password must be at least 8 characters")
	ErrWeakPassword          = errors.New("password is too weak")
)

// Authentication errors
var (
	ErrTokenExpired     = errors.New("token has expired")
	ErrTokenInvalid     = errors.New("token is invalid")
	ErrTokenBlacklisted = errors.New("token has been blacklisted")
	ErrUnauthorized     = errors.New("unauthorized access")
	ErrForbidden        = errors.New("access forbidden")
)

// Validation errors
var (
	ErrInvalidEmail      = errors.New("invalid email format")
	ErrInvalidISBN       = errors.New("invalid ISBN format")
	ErrInvalidYear       = errors.New("invalid year")
	ErrInvalidPageSize   = errors.New("invalid page size")
	ErrInvalidPageNumber = errors.New("invalid page number")
)

// General service errors
var (
	ErrInvalidInput     = errors.New("invalid input provided")
	ErrInternalError    = errors.New("internal server error")
	ErrServiceUnavailable = errors.New("service temporarily unavailable")
	ErrRateLimitExceeded  = errors.New("rate limit exceeded")
)