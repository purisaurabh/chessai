// Package handler contains the HTTP handlers (controllers) that translate
// between transport concerns and the service layer.
package handler

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/chessai/backend/pkg/apperror"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
)

// decodeJSON parses a JSON request body into dst, rejecting unknown fields and
// oversized payloads.
func decodeJSON(r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(nil, r.Body, 1<<20) // 1 MiB cap
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if err == io.EOF {
			return apperror.BadRequest("request body is empty")
		}
		return apperror.BadRequest("invalid JSON request body").WithCause(err)
	}
	return nil
}

// pathUUID extracts and parses a UUID path variable.
func pathUUID(r *http.Request, name string) (uuid.UUID, error) {
	raw := mux.Vars(r)[name]
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, apperror.BadRequest("invalid " + name)
	}
	return id, nil
}
