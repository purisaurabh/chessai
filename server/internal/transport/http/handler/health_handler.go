package handler

import (
	"net/http"

	"github.com/chessai/backend/pkg/response"
)

// HealthHandler exposes liveness/readiness endpoints.
type HealthHandler struct{}

// NewHealthHandler constructs a HealthHandler.
func NewHealthHandler() *HealthHandler { return &HealthHandler{} }

// Health responds 200 when the service is up.
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	response.OK(w, map[string]string{"status": "ok"})
}
