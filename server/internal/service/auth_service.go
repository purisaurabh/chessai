package service

import (
	"context"
	"strings"
	"time"

	"github.com/chessai/backend/internal/config"
	"github.com/chessai/backend/internal/domain"
	"github.com/chessai/backend/pkg/apperror"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

// AuthService implements registration, login and JWT issuance/verification.
type AuthService struct {
	users UserRepository
	cfg   config.JWTConfig
}

// NewAuthService wires the auth service.
func NewAuthService(users UserRepository, cfg config.JWTConfig) *AuthService {
	return &AuthService{users: users, cfg: cfg}
}

// TokenPair is the access/refresh token response.
type TokenPair struct {
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	ExpiresAt    time.Time `json:"expiresAt"`
}

// AuthResult bundles the user and issued tokens.
type AuthResult struct {
	User   *domain.User `json:"user"`
	Tokens TokenPair    `json:"tokens"`
}

// Claims is the JWT payload.
type Claims struct {
	jwt.RegisteredClaims
	Email string `json:"email"`
}

// RegisterInput holds sign-up data.
type RegisterInput struct {
	Email       string
	Password    string
	DisplayName string
}

// Register creates a new email/password user.
func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*AuthResult, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	if !strings.Contains(email, "@") {
		return nil, apperror.Validation("a valid email is required").WithField("email", "invalid")
	}
	if len(in.Password) < 8 {
		return nil, apperror.Validation("password must be at least 8 characters").WithField("password", "too_short")
	}
	if strings.TrimSpace(in.DisplayName) == "" {
		in.DisplayName = strings.Split(email, "@")[0]
	}

	if existing, _ := s.users.GetUserByEmail(ctx, email); existing != nil {
		return nil, domain.ErrEmailTaken
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, apperror.Internal("failed to hash password").WithCause(err)
	}

	now := time.Now().UTC()
	u := &domain.User{
		ID:                uuid.New(),
		Email:             email,
		DisplayName:       in.DisplayName,
		Provider:          domain.AuthProviderEmail,
		PasswordHash:      string(hash),
		PreferredColor:    domain.ColorWhite,
		DefaultDifficulty: domain.DifficultyIntermediate,
		Theme:             "system",
		NotificationsOn:   true,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
	if err := s.users.CreateUser(ctx, u); err != nil {
		return nil, err
	}

	return s.issue(u)
}

// Login authenticates an email/password user.
func (s *AuthService) Login(ctx context.Context, email, password string) (*AuthResult, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	u, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		// Avoid leaking whether the account exists.
		return nil, domain.ErrInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)) != nil {
		return nil, domain.ErrInvalidCredentials
	}
	return s.issue(u)
}

// Verify parses and validates an access token, returning the user ID.
func (s *AuthService) Verify(token string) (uuid.UUID, error) {
	claims := &Claims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrSignatureInvalid
		}
		return []byte(s.cfg.Secret), nil
	}, jwt.WithIssuer(s.cfg.Issuer))
	if err != nil || !parsed.Valid {
		return uuid.Nil, apperror.Unauthorized("invalid or expired token")
	}
	id, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, apperror.Unauthorized("invalid token subject")
	}
	return id, nil
}

func (s *AuthService) issue(u *domain.User) (*AuthResult, error) {
	now := time.Now().UTC()
	accessExp := now.Add(s.cfg.AccessTokenTTL)

	access, err := s.sign(u, now, accessExp)
	if err != nil {
		return nil, err
	}
	refresh, err := s.sign(u, now, now.Add(s.cfg.RefreshTokenTTL))
	if err != nil {
		return nil, err
	}

	return &AuthResult{
		User: u,
		Tokens: TokenPair{
			AccessToken:  access,
			RefreshToken: refresh,
			ExpiresAt:    accessExp,
		},
	}, nil
}

func (s *AuthService) sign(u *domain.User, now, exp time.Time) (string, error) {
	claims := Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   u.ID.String(),
			Issuer:    s.cfg.Issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(exp),
		},
		Email: u.Email,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString([]byte(s.cfg.Secret))
	if err != nil {
		return "", apperror.Internal("failed to sign token").WithCause(err)
	}
	return signed, nil
}
