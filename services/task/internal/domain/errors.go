package domain

import "errors"

var (
	// ErrNotFound is returned when a resource is not found
	ErrNotFound = errors.New("not found")
	// ErrAlreadyExists is returned when a resource already exists
	ErrAlreadyExists = errors.New("already exists")
	// ErrUnauthorized is returned when the user is not authorized
	ErrUnauthorized = errors.New("unauthorized")
	// ErrForbidden is returned when the user is forbidden
	ErrForbidden = errors.New("forbidden")
	// ErrInvalidInput is returned when the input is invalid
	ErrInvalidInput = errors.New("invalid input")
	// ErrInternalServerError is returned when the server encounters an internal error
	ErrInternalServerError = errors.New("internal server error")
	// ErrDependencyUnavailable is returned when a dependency is unavailable
	ErrDependencyUnavailable = errors.New("dependency unavailable")
	// ErrDependencyTimeout is returned when a dependency times out
	ErrDependencyTimeout = errors.New("dependency timeout")
)
