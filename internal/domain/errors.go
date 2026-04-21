package domain

import "errors"

// Sentinel errors used by repository implementations and services.
// Handlers map these to HTTP status codes.
var (
	ErrNotFound      = errors.New("record not found")
	ErrEmailTaken    = errors.New("email already registered")
	ErrInvalidCreds  = errors.New("invalid credentials")
	ErrUnauthorized  = errors.New("unauthorized")
)
