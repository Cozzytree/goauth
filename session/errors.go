package session

import "errors"

var (
	ErrNoCookie      = errors.New("session cookie not present")
	ErrSessionExpired = errors.New("session expired")
)
