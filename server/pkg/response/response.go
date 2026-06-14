// Package response standardizes JSON HTTP responses (success and error
// envelopes) across all handlers.
package response

import (
	"encoding/json"
	"net/http"

	"github.com/chessai/backend/pkg/apperror"
	"github.com/chessai/backend/pkg/logger"
)

// Envelope is the standard success response shape.
type Envelope struct {
	Success bool `json:"success"`
	Data    any  `json:"data,omitempty"`
}

// ErrorEnvelope is the standard error response shape.
type ErrorEnvelope struct {
	Success bool            `json:"success"`
	Error   *apperror.Error `json:"error"`
}

// JSON writes a success response with the given status and payload.
func JSON(w http.ResponseWriter, status int, data any) {
	write(w, status, Envelope{Success: true, Data: data})
}

// Created is a convenience for 201 responses.
func Created(w http.ResponseWriter, data any) {
	JSON(w, http.StatusCreated, data)
}

// OK is a convenience for 200 responses.
func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, data)
}

// NoContent writes a 204.
func NoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

// Error converts any error into the standard error envelope. Internal errors
// are logged with their cause but never expose internals to the client.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	appErr := apperror.From(err)

	if appErr.Status >= http.StatusInternalServerError {
		logger.FromContext(r.Context()).Error("request failed",
			"error", appErr.Error(),
			"code", appErr.Code,
			"path", r.URL.Path,
			"method", r.Method,
		)
	}

	write(w, appErr.Status, ErrorEnvelope{Success: false, Error: appErr})
}

func write(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
