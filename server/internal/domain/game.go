// Package domain holds the core business entities and value objects. It has no
// dependencies on transport, persistence or external engines, keeping the
// domain model pure and testable.
package domain

import (
	"time"

	"github.com/google/uuid"
)

// GameStatus enumerates the lifecycle states of a chess game.
type GameStatus string

const (
	GameStatusActive    GameStatus = "active"
	GameStatusCheckmate GameStatus = "checkmate"
	GameStatusStalemate GameStatus = "stalemate"
	GameStatusDraw      GameStatus = "draw"
	GameStatusResigned  GameStatus = "resigned"
	GameStatusAbandoned GameStatus = "abandoned"
)

// GameResult enumerates the terminal outcome from white's perspective.
type GameResult string

const (
	ResultInProgress GameResult = "in_progress"
	ResultWhiteWins  GameResult = "white_wins"
	ResultBlackWins  GameResult = "black_wins"
	ResultDraw       GameResult = "draw"
)

// Color represents a player's side.
type Color string

const (
	ColorWhite Color = "white"
	ColorBlack Color = "black"
)

// Difficulty maps a human-friendly level to an engine search configuration.
type Difficulty string

const (
	DifficultyBeginner     Difficulty = "beginner"
	DifficultyIntermediate Difficulty = "intermediate"
	DifficultyAdvanced     Difficulty = "advanced"
	DifficultyExpert       Difficulty = "expert"
)

// EngineLimits describes how hard the engine should think for a difficulty.
type EngineLimits struct {
	Depth    int
	MoveTime time.Duration
	// SkillLevel maps to Stockfish's "Skill Level" UCI option (0-20).
	SkillLevel int
}

// Limits returns the engine search limits for a difficulty level.
func (d Difficulty) Limits() EngineLimits {
	switch d {
	case DifficultyBeginner:
		return EngineLimits{Depth: 5, MoveTime: 300 * time.Millisecond, SkillLevel: 3}
	case DifficultyIntermediate:
		return EngineLimits{Depth: 10, MoveTime: 700 * time.Millisecond, SkillLevel: 8}
	case DifficultyAdvanced:
		return EngineLimits{Depth: 15, MoveTime: 1500 * time.Millisecond, SkillLevel: 14}
	case DifficultyExpert:
		return EngineLimits{Depth: 22, MoveTime: 3000 * time.Millisecond, SkillLevel: 20}
	default:
		return DifficultyIntermediate.Limits()
	}
}

// MinThinkTime is the minimum wall-clock time the AI reply should take, so the
// opponent feels like it is genuinely thinking rather than replying instantly.
// Harder levels deliberate a little longer. The service adds small random
// jitter on top of this.
func (d Difficulty) MinThinkTime() time.Duration {
	switch d {
	case DifficultyBeginner:
		return 700 * time.Millisecond
	case DifficultyIntermediate:
		return 900 * time.Millisecond
	case DifficultyAdvanced:
		return 1100 * time.Millisecond
	case DifficultyExpert:
		return 1300 * time.Millisecond
	default:
		return 900 * time.Millisecond
	}
}

// Valid reports whether the difficulty is a known value.
func (d Difficulty) Valid() bool {
	switch d {
	case DifficultyBeginner, DifficultyIntermediate, DifficultyAdvanced, DifficultyExpert:
		return true
	default:
		return false
	}
}

// Game is the aggregate root representing a single chess game.
type Game struct {
	ID            uuid.UUID  `json:"id"`
	UserID        *uuid.UUID `json:"userId,omitempty"`
	HumanColor    Color      `json:"humanColor"`
	Difficulty    Difficulty `json:"difficulty"`
	Status        GameStatus `json:"status"`
	Result        GameResult `json:"result"`
	FEN           string     `json:"fen"`
	PGN           string     `json:"pgn"`
	MoveCount     int        `json:"moveCount"`
	TurnColor     Color      `json:"turnColor"`
	InCheck       bool       `json:"inCheck"`
	CapturedByYou []string   `json:"capturedByYou"`
	CapturedByAI  []string   `json:"capturedByAi"`
	CreatedAt     time.Time  `json:"createdAt"`
	UpdatedAt     time.Time  `json:"updatedAt"`
	CompletedAt   *time.Time `json:"completedAt,omitempty"`
}

// Move records a single ply within a game.
type Move struct {
	ID         uuid.UUID `json:"id"`
	GameID     uuid.UUID `json:"gameId"`
	Ply        int       `json:"ply"`
	Color      Color     `json:"color"`
	UCI        string    `json:"uci"`
	SAN        string    `json:"san"`
	FENAfter   string    `json:"fenAfter"`
	IsCapture  bool      `json:"isCapture"`
	IsCheck    bool      `json:"isCheck"`
	IsByEngine bool      `json:"isByEngine"`
	CreatedAt  time.Time `json:"createdAt"`
}

// IsTerminal reports whether the game has finished.
func (g *Game) IsTerminal() bool {
	return g.Status != GameStatusActive
}
