package domain

import (
	"time"

	"github.com/google/uuid"
)

// AuthProvider identifies how a user authenticates.
type AuthProvider string

const (
	AuthProviderEmail  AuthProvider = "email"
	AuthProviderGoogle AuthProvider = "google"
)

// User represents an authenticated account.
type User struct {
	ID                uuid.UUID    `json:"id"`
	Email             string       `json:"email"`
	DisplayName       string       `json:"displayName"`
	AvatarURL         string       `json:"avatarUrl,omitempty"`
	Provider          AuthProvider `json:"provider"`
	PreferredColor    Color        `json:"preferredColor"`
	DefaultDifficulty Difficulty   `json:"defaultDifficulty"`
	Theme             string       `json:"theme"`
	NotificationsOn   bool         `json:"notificationsOn"`
	CreatedAt         time.Time    `json:"createdAt"`
	UpdatedAt         time.Time    `json:"updatedAt"`

	// PasswordHash is never serialized to clients.
	PasswordHash string `json:"-"`
}

// Statistics is a per-user aggregate of game outcomes.
type Statistics struct {
	UserID          uuid.UUID `json:"userId"`
	GamesPlayed     int       `json:"gamesPlayed"`
	Wins            int       `json:"wins"`
	Losses          int       `json:"losses"`
	Draws           int       `json:"draws"`
	WinPercentage   float64   `json:"winPercentage"`
	AvgDurationSec  int       `json:"avgDurationSec"`
	FavoriteOpening string    `json:"favoriteOpening"`
	CurrentStreak   int       `json:"currentStreak"`
	UpdatedAt       time.Time `json:"updatedAt"`
}
