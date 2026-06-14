package handler

import (
	"net/http"
	"strconv"

	"github.com/chessai/backend/internal/domain"
	"github.com/chessai/backend/internal/service"
	"github.com/chessai/backend/internal/transport/http/middleware"
	"github.com/chessai/backend/pkg/apperror"
	"github.com/chessai/backend/pkg/response"
	"github.com/google/uuid"
)

// GameHandler exposes the game REST API.
type GameHandler struct {
	games *service.GameService
}

// NewGameHandler constructs a GameHandler.
func NewGameHandler(games *service.GameService) *GameHandler {
	return &GameHandler{games: games}
}

type createGameRequest struct {
	Color      string `json:"color"`
	Difficulty string `json:"difficulty"`
}

// Create starts a new game.
func (h *GameHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req createGameRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}

	var userID *uuid.UUID
	if id, ok := middleware.UserID(r.Context()); ok {
		userID = &id
	}

	view, err := h.games.CreateGame(r.Context(), service.CreateGameInput{
		UserID:     userID,
		HumanColor: domain.Color(req.Color),
		Difficulty: domain.Difficulty(req.Difficulty),
	})
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.Created(w, view)
}

// Get returns a game by ID.
func (h *GameHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}
	view, err := h.games.GetGame(r.Context(), id)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, view)
}

// List returns games, scoped to the authenticated user when present.
func (h *GameHandler) List(w http.ResponseWriter, r *http.Request) {
	var userID *uuid.UUID
	if id, ok := middleware.UserID(r.Context()); ok {
		userID = &id
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	games, err := h.games.ListGames(r.Context(), userID, limit, offset)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, games)
}

type moveRequest struct {
	Move string `json:"move"` // UCI, e.g. "e2e4"
}

// Move submits a human move and returns the updated state (including AI reply).
func (h *GameHandler) Move(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}
	var req moveRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}
	if req.Move == "" {
		response.Error(w, r, apperror.BadRequest("move is required"))
		return
	}
	view, err := h.games.SubmitMove(r.Context(), id, req.Move)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, view)
}

// Hint returns the engine's suggested best move for the current position
// without applying it.
func (h *GameHandler) Hint(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}
	hint, err := h.games.Hint(r.Context(), id)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, hint)
}

// Resign ends a game by resignation.
func (h *GameHandler) Resign(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}
	view, err := h.games.Resign(r.Context(), id)
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, view)
}

type difficultyRequest struct {
	Difficulty string `json:"difficulty"`
}

// ChangeDifficulty updates the engine difficulty mid-game.
func (h *GameHandler) ChangeDifficulty(w http.ResponseWriter, r *http.Request) {
	id, err := pathUUID(r, "id")
	if err != nil {
		response.Error(w, r, err)
		return
	}
	var req difficultyRequest
	if err := decodeJSON(r, &req); err != nil {
		response.Error(w, r, err)
		return
	}
	view, err := h.games.ChangeDifficulty(r.Context(), id, domain.Difficulty(req.Difficulty))
	if err != nil {
		response.Error(w, r, err)
		return
	}
	response.OK(w, view)
}
