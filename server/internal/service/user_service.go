package service

import (
	"context"
	"strings"
	"time"

	"github.com/chessai/backend/internal/domain"
	"github.com/google/uuid"
)

// UserService handles profile and statistics use-cases.
type UserService struct {
	users UserRepository
}

// NewUserService wires the user service.
func NewUserService(users UserRepository) *UserService {
	return &UserService{users: users}
}

// Profile returns a user by ID.
func (s *UserService) Profile(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	return s.users.GetUserByID(ctx, id)
}

// UpdateProfileInput holds editable profile fields. Nil pointers are left
// unchanged, enabling partial updates.
type UpdateProfileInput struct {
	DisplayName       *string
	AvatarURL         *string
	PreferredColor    *domain.Color
	DefaultDifficulty *domain.Difficulty
	Theme             *string
	NotificationsOn   *bool
}

// UpdateProfile applies a partial update to a user's profile.
func (s *UserService) UpdateProfile(ctx context.Context, id uuid.UUID, in UpdateProfileInput) (*domain.User, error) {
	u, err := s.users.GetUserByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if in.DisplayName != nil && strings.TrimSpace(*in.DisplayName) != "" {
		u.DisplayName = strings.TrimSpace(*in.DisplayName)
	}
	if in.AvatarURL != nil {
		u.AvatarURL = *in.AvatarURL
	}
	if in.PreferredColor != nil {
		u.PreferredColor = *in.PreferredColor
	}
	if in.DefaultDifficulty != nil && in.DefaultDifficulty.Valid() {
		u.DefaultDifficulty = *in.DefaultDifficulty
	}
	if in.Theme != nil {
		u.Theme = *in.Theme
	}
	if in.NotificationsOn != nil {
		u.NotificationsOn = *in.NotificationsOn
	}
	u.UpdatedAt = time.Now().UTC()

	if err := s.users.UpdateUser(ctx, u); err != nil {
		return nil, err
	}
	return u, nil
}

// Statistics returns aggregate statistics for a user.
func (s *UserService) Statistics(ctx context.Context, id uuid.UUID) (*domain.Statistics, error) {
	return s.users.GetStatistics(ctx, id)
}
