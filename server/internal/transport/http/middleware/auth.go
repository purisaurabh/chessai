package middleware

import (
	"context"
	"net/http"

	"github.com/chessai/backend/pkg/apperror"
	"github.com/chessai/backend/pkg/response"
	"github.com/google/uuid"
)

type ctxKey string

const userIDKey ctxKey = "user_id"

// TokenVerifier verifies an access token and returns the user ID.
type TokenVerifier interface {
	Verify(token string) (uuid.UUID, error)
}

// Authenticate enforces a valid bearer token and stores the user ID in context.
func Authenticate(v TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := bearerToken(r)
			if token == "" {
				response.Error(w, r, apperror.Unauthorized("missing authorization token"))
				return
			}
			id, err := v.Verify(token)
			if err != nil {
				response.Error(w, r, err)
				return
			}
			ctx := context.WithValue(r.Context(), userIDKey, id)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// OptionalAuth attaches the user ID when a valid token is present but never
// rejects the request. Useful for endpoints that work for guests and users.
func OptionalAuth(v TokenVerifier) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if token := bearerToken(r); token != "" {
				if id, err := v.Verify(token); err == nil {
					r = r.WithContext(context.WithValue(r.Context(), userIDKey, id))
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}

// UserID returns the authenticated user ID from the context, if any.
func UserID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(userIDKey).(uuid.UUID)
	return id, ok
}
