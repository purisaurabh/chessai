// Package http wires the HTTP router, middleware stack and route table.
package http

import (
	"log/slog"
	"net/http"

	"github.com/chessai/backend/internal/config"
	"github.com/chessai/backend/internal/service"
	"github.com/chessai/backend/internal/transport/http/handler"
	"github.com/chessai/backend/internal/transport/http/middleware"
	"github.com/chessai/backend/internal/transport/http/ws"
	"github.com/chessai/backend/pkg/apperror"
	"github.com/chessai/backend/pkg/response"
	"github.com/gorilla/mux"
)

// Deps holds everything the router needs to construct handlers.
type Deps struct {
	Cfg    *config.Config
	Logger *slog.Logger
	Auth   *service.AuthService
	Games  *service.GameService
	Users  *service.UserService
	Hub    *ws.Hub
}

// NewRouter builds the fully-wired application router.
func NewRouter(d Deps) http.Handler {
	r := mux.NewRouter()

	// Global middleware (outermost first).
	r.Use(middleware.Recover)
	r.Use(middleware.RequestID(d.Logger))
	r.Use(middleware.Logging)
	r.Use(middleware.CORS(d.Cfg.HTTP.AllowedOrigins))

	r.NotFoundHandler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		response.Error(w, req, apperror.NotFound("route not found"))
	})
	r.MethodNotAllowedHandler = http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		response.Error(w, req, apperror.BadRequest("method not allowed"))
	})

	health := handler.NewHealthHandler()
	authH := handler.NewAuthHandler(d.Auth)
	gameH := handler.NewGameHandler(d.Games)
	userH := handler.NewUserHandler(d.Users)

	r.HandleFunc("/health", health.Health).Methods(http.MethodGet)

	api := r.PathPrefix("/api/v1").Subrouter()

	// Auth (public).
	api.HandleFunc("/auth/register", authH.Register).Methods(http.MethodPost)
	api.HandleFunc("/auth/login", authH.Login).Methods(http.MethodPost)

	// Games: optional auth so guests can play, users get their games scoped.
	optional := middleware.OptionalAuth(d.Auth)
	games := api.PathPrefix("/games").Subrouter()
	games.Use(optional)
	games.HandleFunc("", gameH.Create).Methods(http.MethodPost)
	games.HandleFunc("", gameH.List).Methods(http.MethodGet)
	games.HandleFunc("/{id}", gameH.Get).Methods(http.MethodGet)
	games.HandleFunc("/{id}/moves", gameH.Move).Methods(http.MethodPost)
	games.HandleFunc("/{id}/hint", gameH.Hint).Methods(http.MethodGet)
	games.HandleFunc("/{id}/resign", gameH.Resign).Methods(http.MethodPost)
	games.HandleFunc("/{id}/difficulty", gameH.ChangeDifficulty).Methods(http.MethodPatch)

	// Profile + stats (auth required).
	authed := api.PathPrefix("/me").Subrouter()
	authed.Use(middleware.Authenticate(d.Auth))
	authed.HandleFunc("", userH.Me).Methods(http.MethodGet)
	authed.HandleFunc("", userH.UpdateMe).Methods(http.MethodPatch)
	authed.HandleFunc("/statistics", userH.Statistics).Methods(http.MethodGet)

	// WebSocket game channel.
	checkOrigin := buildOriginCheck(d.Cfg.HTTP.AllowedOrigins)
	wsH := ws.NewHandler(d.Hub, d.Games, checkOrigin)
	r.HandleFunc("/ws/games/{id}", wsH.ServeWS).Methods(http.MethodGet)

	return r
}

func buildOriginCheck(allowed []string) func(*http.Request) bool {
	if len(allowed) == 1 && allowed[0] == "*" {
		return func(*http.Request) bool { return true }
	}
	set := make(map[string]struct{}, len(allowed))
	for _, o := range allowed {
		set[o] = struct{}{}
	}
	return func(r *http.Request) bool {
		_, ok := set[r.Header.Get("Origin")]
		return ok
	}
}
