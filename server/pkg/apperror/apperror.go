// Package apperror defines a typed application error used throughout the
// backend. It carries an HTTP status, a stable machine-readable code, a
// human-readable message and an optional wrapped cause for logging.
package apperror

import (
	"errors"
	"fmt"
	"net/http"
)

// Code is a stable, machine-readable error identifier returned to clients.
type Code string

const (
	CodeBadRequest    Code = "BAD_REQUEST"
	CodeValidation    Code = "VALIDATION_ERROR"
	CodeUnauthorized  Code = "UNAUTHORIZED"
	CodeForbidden     Code = "FORBIDDEN"
	CodeNotFound      Code = "NOT_FOUND"
	CodeConflict      Code = "CONFLICT"
	CodeUnprocessable Code = "UNPROCESSABLE"
	CodeInternal      Code = "INTERNAL_ERROR"
	CodeUnavailable   Code = "SERVICE_UNAVAILABLE"
)

// Error is the application's canonical error type.
type Error struct {
	Code    Code           `json:"code"`
	Message string         `json:"message"`
	Status  int            `json:"-"`
	Fields  map[string]any `json:"fields,omitempty"`
	cause   error
}

// Error implements the error interface.
func (e *Error) Error() string {
	if e.cause != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.cause)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

// Unwrap exposes the wrapped cause for errors.Is / errors.As.
func (e *Error) Unwrap() error { return e.cause }

// WithCause attaches an underlying error (kept server-side, never serialized).
func (e *Error) WithCause(err error) *Error {
	clone := *e
	clone.cause = err
	return &clone
}

// WithField adds a validation/context field to the error.
func (e *Error) WithField(key string, val any) *Error {
	clone := *e
	if clone.Fields == nil {
		clone.Fields = map[string]any{}
	}
	// copy to avoid mutating shared maps
	fields := make(map[string]any, len(clone.Fields)+1)
	for k, v := range clone.Fields {
		fields[k] = v
	}
	fields[key] = val
	clone.Fields = fields
	return &clone
}

func newError(code Code, status int, msg string) *Error {
	return &Error{Code: code, Status: status, Message: msg}
}

// Constructors for the common cases.

func BadRequest(msg string) *Error { return newError(CodeBadRequest, http.StatusBadRequest, msg) }
func Validation(msg string) *Error {
	return newError(CodeValidation, http.StatusUnprocessableEntity, msg)
}
func Unauthorized(msg string) *Error { return newError(CodeUnauthorized, http.StatusUnauthorized, msg) }
func Forbidden(msg string) *Error    { return newError(CodeForbidden, http.StatusForbidden, msg) }
func NotFound(msg string) *Error     { return newError(CodeNotFound, http.StatusNotFound, msg) }
func Conflict(msg string) *Error     { return newError(CodeConflict, http.StatusConflict, msg) }
func Unprocessable(msg string) *Error {
	return newError(CodeUnprocessable, http.StatusUnprocessableEntity, msg)
}
func Internal(msg string) *Error { return newError(CodeInternal, http.StatusInternalServerError, msg) }
func Unavailable(msg string) *Error {
	return newError(CodeUnavailable, http.StatusServiceUnavailable, msg)
}

// From maps any error to an *Error, defaulting to a 500 for unknown errors so
// internal details are never leaked to clients.
func From(err error) *Error {
	if err == nil {
		return nil
	}
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr
	}
	return Internal("an unexpected error occurred").WithCause(err)
}
