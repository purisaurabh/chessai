package handler

import (
	"net/http"

	"github.com/chessai/backend/internal/domain"
	"github.com/chessai/backend/internal/service"
	"github.com/chessai/backend/internal/transport/http/middleware"
	"github.com/chessai/backend/pkg/apperror"
	"github.com/chessai/backend/pkg/response"
)

// UserHandler exposes profile and statistics endpoints (auth required).
type UserHandler struct {
	users *service.UserService
}

// NewUserHandler constructs a UserHandler.
func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

// Me returns the authenticated user's profile.
func (h *UserHandler) Me(w http.ResponseWriter, r *http.Request) {
	id, ok := middleware.UserID(r.Context())
	if !ok {
		response.Error(w, r, apperror.Unauthorized("authentication required"))
		return
	}
	u, err := h.users.Profile(r.Context(), id)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, u)
}

type updateProfileRequest struct {
	DisplayName       *string `json:"displayName"`
	AvatarURL         *string `json:"avatarUrl"`
	PreferredColor    *string `json:"preferredColor"`
	DefaultDifficulty *string `json:"defaultDifficulty"`
	Theme             *string `json:"theme"`
	NotificationsOn   *bool   `json:"notificationsOn"`
}

// UpdateMe applies a partial profile update.
func (h *UserHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	id, ok := middleware.UserID(r.Context())
	if !ok {
		response.Error(w, r, apperror.Unauthorized("authentication required"))
		return
	}
	var req updateProfileRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	in := service.UpdateProfileInput{
		DisplayName:     req.DisplayName,
		AvatarURL:       req.AvatarURL,
		Theme:           req.Theme,
		NotificationsOn: req.NotificationsOn,
	}
	if req.PreferredColor != nil {
		c := domain.Color(*req.PreferredColor)
		in.PreferredColor = &c
	}
	if req.DefaultDifficulty != nil {
		d := domain.Difficulty(*req.DefaultDifficulty)
		in.DefaultDifficulty = &d
	}

	u, err := h.users.UpdateProfile(r.Context(), id, in)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, u)
}

// Statistics returns the authenticated user's aggregate statistics.
func (h *UserHandler) Statistics(w http.ResponseWriter, r *http.Request) {
	id, ok := middleware.UserID(r.Context())
	if !ok {
		response.Error(w, r, apperror.Unauthorized("authentication required"))
		return
	}
	stats, err := h.users.Statistics(r.Context(), id)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, stats)
}
