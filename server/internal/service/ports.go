package service

import (
	"context"

	"github.com/chessai/backend/internal/domain"
	"github.com/chessai/backend/internal/service/engine"
	"github.com/google/uuid"
)

// GameRepository abstracts persistence of games and their moves.
type GameRepository interface {
	CreateGame(ctx context.Context, g *domain.Game) error
	GetGame(ctx context.Context, id uuid.UUID) (*domain.Game, error)
	UpdateGame(ctx context.Context, g *domain.Game) error
	ListGames(ctx context.Context, userID *uuid.UUID, limit, offset int) ([]domain.Game, error)
	AddMove(ctx context.Context, m *domain.Move) error
	ListMoves(ctx context.Context, gameID uuid.UUID) ([]domain.Move, error)
}

// UserRepository abstracts persistence of users and statistics.
type UserRepository interface {
	CreateUser(ctx context.Context, u *domain.User) error
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	UpdateUser(ctx context.Context, u *domain.User) error
	GetStatistics(ctx context.Context, userID uuid.UUID) (*domain.Statistics, error)
}

// EnginePool abstracts the chess engine for testability.
type EnginePool interface {
	BestMove(ctx context.Context, req engine.SearchRequest) (*engine.SearchResult, error)
}
