package goauth

import (
	"errors"
	"net/http"
)

// Sentinel errors
var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidToken       = errors.New("invalid token")
	ErrSessionExpired     = errors.New("session expired")
	ErrSessionNotFound    = errors.New("session not found")
	ErrUnauthorized       = errors.New("unauthorized")
	ErrBadRequest         = errors.New("bad request")
)

// AuthError is a structured error that carries an HTTP status code and a
// client-safe message alongside the internal error.
type AuthError struct {
	Code    int
	Message string
	Err     error
}

func (e *AuthError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return e.Message
}

func (e *AuthError) Unwrap() error { return e.Err }

func newAuthError(code int, message string, err error) *AuthError {
	return &AuthError{Code: code, Message: message, Err: err}
}

var (
	ErrHTTPUnauthorized       = newAuthError(http.StatusUnauthorized, "unauthorized", ErrUnauthorized)
	ErrHTTPInvalidCredentials = newAuthError(http.StatusUnauthorized, "invalid email or password", ErrInvalidCredentials)
	ErrHTTPUserAlreadyExists  = newAuthError(http.StatusConflict, "a user with this email already exists", ErrUserAlreadyExists)
	ErrHTTPBadRequest         = newAuthError(http.StatusBadRequest, "bad request", ErrBadRequest)
	ErrHTTPSessionExpired     = newAuthError(http.StatusUnauthorized, "session expired", ErrSessionExpired)
)
