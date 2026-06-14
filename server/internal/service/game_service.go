package service

import (
	"context"
	"math/rand"
	"time"

	"github.com/chessai/backend/internal/domain"
	"github.com/chessai/backend/internal/service/chesslogic"
	"github.com/chessai/backend/internal/service/engine"
	"github.com/chessai/backend/pkg/apperror"
	"github.com/google/uuid"
)

// GameService contains the game use-cases: creation, move submission, AI moves,
// resignation and retrieval. It coordinates the rules engine (chesslogic), the
// Stockfish pool and persistence.
type GameService struct {
	games  GameRepository
	engine EnginePool
}

// NewGameService wires the game service dependencies.
func NewGameService(games GameRepository, eng EnginePool) *GameService {
	return &GameService{games: games, engine: eng}
}

// CreateGameInput holds parameters for starting a game.
type CreateGameInput struct {
	UserID     *uuid.UUID
	HumanColor domain.Color
	Difficulty domain.Difficulty
}

// GameView bundles a game with its move list for API responses.
type GameView struct {
	Game       *domain.Game  `json:"game"`
	Moves      []domain.Move `json:"moves"`
	LegalMoves []string      `json:"legalMoves"`
}

// CreateGame starts a new game. If the AI plays white, it immediately makes the
// first move so the returned state is ready for the human to respond.
func (s *GameService) CreateGame(ctx context.Context, in CreateGameInput) (*GameView, error) {
	if in.HumanColor != domain.ColorWhite && in.HumanColor != domain.ColorBlack {
		return nil, domain.ErrInvalidColor
	}
	if !in.Difficulty.Valid() {
		return nil, domain.ErrInvalidDifficulty
	}

	start := chesslogic.NewGame()
	now := time.Now().UTC()
	g := &domain.Game{
		ID:            uuid.New(),
		UserID:        in.UserID,
		HumanColor:    in.HumanColor,
		Difficulty:    in.Difficulty,
		Status:        domain.GameStatusActive,
		Result:        domain.ResultInProgress,
		FEN:           start.FEN,
		PGN:           "",
		TurnColor:     domain.ColorWhite,
		CapturedByYou: []string{},
		CapturedByAI:  []string{},
		CreatedAt:     now,
		UpdatedAt:     now,
	}

	if err := s.games.CreateGame(ctx, g); err != nil {
		return nil, err
	}

	// If the AI has the move (human chose black), let it open the game.
	if g.TurnColor != g.HumanColor {
		if _, err := s.playEngineMove(ctx, g); err != nil {
			return nil, err
		}
	}

	return s.view(ctx, g)
}

// SubmitMove applies a human move and (when the game continues) responds with
// the engine's reply in the same call.
func (s *GameService) SubmitMove(ctx context.Context, gameID uuid.UUID, uci string) (*GameView, error) {
	g, err := s.games.GetGame(ctx, gameID)
	if err != nil {
		return nil, err
	}
	if g.IsTerminal() {
		return nil, domain.ErrGameOver
	}
	if g.TurnColor != g.HumanColor {
		return nil, domain.ErrNotYourTurn
	}

	outcome, err := chesslogic.ApplyUCI(g.PGN, uci)
	if err != nil {
		return nil, err
	}

	if err := s.persistMove(ctx, g, outcome, false); err != nil {
		return nil, err
	}

	// Engine replies if the game is still active.
	if g.Status == domain.GameStatusActive {
		if _, err := s.playEngineMove(ctx, g); err != nil {
			return nil, err
		}
	}

	return s.view(ctx, g)
}

// playEngineMove asks Stockfish for the best move at the current difficulty and
// applies it. The caller is responsible for any "is it the engine's turn"
// checks; this is only invoked internally when it is.
func (s *GameService) playEngineMove(ctx context.Context, g *domain.Game) (*chesslogic.MoveOutcome, error) {
	start := time.Now()
	limits := g.Difficulty.Limits()
	res, err := s.engine.BestMove(ctx, engine.SearchRequest{
		FEN:        g.FEN,
		Depth:      limits.Depth,
		MoveTime:   limits.MoveTime,
		SkillLevel: limits.SkillLevel,
	})
	if err != nil {
		return nil, domain.ErrEngineUnavailable.WithCause(err)
	}

	// Make the AI feel like it is deliberating: if the engine answered faster
	// than the difficulty's minimum think time (plus a little jitter), wait out
	// the remainder before responding.
	s.simulateThinking(ctx, g.Difficulty, time.Since(start))

	outcome, err := chesslogic.ApplyUCI(g.PGN, res.BestMove)
	if err != nil {
		// Engine produced a move our validator rejected: treat as internal.
		return nil, apperror.Internal("engine produced an invalid move").WithCause(err)
	}

	if err := s.persistMove(ctx, g, outcome, true); err != nil {
		return nil, err
	}
	return outcome, nil
}

// simulateThinking sleeps for any time remaining between the actual engine
// search duration and a human-like minimum (plus 0-500ms jitter). It is
// context-aware so a cancelled request returns promptly.
func (s *GameService) simulateThinking(ctx context.Context, d domain.Difficulty, elapsed time.Duration) {
	target := d.MinThinkTime() + time.Duration(rand.Intn(500))*time.Millisecond
	remaining := target - elapsed
	if remaining <= 0 {
		return
	}
	timer := time.NewTimer(remaining)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}

// persistMove updates the in-memory game from an outcome, records the move and
// flushes the game to the repository.
func (s *GameService) persistMove(ctx context.Context, g *domain.Game, o *chesslogic.MoveOutcome, byEngine bool) error {
	mover := g.TurnColor
	g.MoveCount++

	move := &domain.Move{
		ID:         uuid.New(),
		GameID:     g.ID,
		Ply:        g.MoveCount,
		Color:      mover,
		UCI:        o.UCI,
		SAN:        o.SAN,
		FENAfter:   o.FEN,
		IsCapture:  o.IsCapture,
		IsCheck:    o.IsCheck,
		IsByEngine: byEngine,
		CreatedAt:  time.Now().UTC(),
	}
	if err := s.games.AddMove(ctx, move); err != nil {
		return err
	}

	if o.IsCapture && o.Captured != "" {
		if byEngine {
			g.CapturedByAI = append(g.CapturedByAI, o.Captured)
		} else {
			g.CapturedByYou = append(g.CapturedByYou, o.Captured)
		}
	}

	g.FEN = o.FEN
	g.PGN = o.PGN
	g.TurnColor = o.TurnColor
	g.InCheck = o.IsCheck && o.Status == domain.GameStatusActive
	g.Status = o.Status
	g.Result = o.Result
	g.UpdatedAt = time.Now().UTC()
	if g.IsTerminal() {
		t := time.Now().UTC()
		g.CompletedAt = &t
		g.InCheck = false
	}

	return s.games.UpdateGame(ctx, g)
}

// Resign ends the game in favor of the opponent.
func (s *GameService) Resign(ctx context.Context, gameID uuid.UUID) (*GameView, error) {
	g, err := s.games.GetGame(ctx, gameID)
	if err != nil {
		return nil, err
	}
	if g.IsTerminal() {
		return nil, domain.ErrGameOver
	}

	g.Status = domain.GameStatusResigned
	if g.HumanColor == domain.ColorWhite {
		g.Result = domain.ResultBlackWins
	} else {
		g.Result = domain.ResultWhiteWins
	}
	g.InCheck = false
	t := time.Now().UTC()
	g.CompletedAt = &t
	g.UpdatedAt = t

	if err := s.games.UpdateGame(ctx, g); err != nil {
		return nil, err
	}
	return s.view(ctx, g)
}

// Hint is a suggested best move for the side to move, with its evaluation.
// It is computed but NOT applied to the game.
type Hint struct {
	UCI     string `json:"uci"`
	SAN     string `json:"san"`
	From    string `json:"from"`
	To      string `json:"to"`
	ScoreCP int    `json:"scoreCp"`
	MateIn  int    `json:"mateIn"`
	Depth   int    `json:"depth"`
}

// Hint asks the engine for the strongest move in the current position without
// playing it. It always analyzes at full strength (independent of the game's
// difficulty) so the suggestion is genuinely the best move.
func (s *GameService) Hint(ctx context.Context, gameID uuid.UUID) (*Hint, error) {
	g, err := s.games.GetGame(ctx, gameID)
	if err != nil {
		return nil, err
	}
	if g.IsTerminal() {
		return nil, domain.ErrGameOver
	}

	res, err := s.engine.BestMove(ctx, engine.SearchRequest{
		FEN:        g.FEN,
		Depth:      16,
		MoveTime:   1000 * time.Millisecond,
		SkillLevel: 20,
	})
	if err != nil {
		return nil, domain.ErrEngineUnavailable.WithCause(err)
	}

	hint := &Hint{
		UCI:     res.BestMove,
		ScoreCP: res.ScoreCP,
		MateIn:  res.MateIn,
		Depth:   res.Depth,
	}
	if len(res.BestMove) >= 4 {
		hint.From = res.BestMove[0:2]
		hint.To = res.BestMove[2:4]
	}

	// Derive SAN for display; this validates the move without persisting it.
	if outcome, err := chesslogic.ApplyUCI(g.PGN, res.BestMove); err == nil {
		hint.SAN = outcome.SAN
	}

	return hint, nil
}

// GetGame returns the full game view.
func (s *GameService) GetGame(ctx context.Context, gameID uuid.UUID) (*GameView, error) {
	g, err := s.games.GetGame(ctx, gameID)
	if err != nil {
		return nil, err
	}
	return s.view(ctx, g)
}

// ListGames returns a page of games, optionally scoped to a user.
func (s *GameService) ListGames(ctx context.Context, userID *uuid.UUID, limit, offset int) ([]domain.Game, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	return s.games.ListGames(ctx, userID, limit, offset)
}

// ChangeDifficulty updates the difficulty mid-game.
func (s *GameService) ChangeDifficulty(ctx context.Context, gameID uuid.UUID, d domain.Difficulty) (*GameView, error) {
	if !d.Valid() {
		return nil, domain.ErrInvalidDifficulty
	}
	g, err := s.games.GetGame(ctx, gameID)
	if err != nil {
		return nil, err
	}
	g.Difficulty = d
	g.UpdatedAt = time.Now().UTC()
	if err := s.games.UpdateGame(ctx, g); err != nil {
		return nil, err
	}
	return s.view(ctx, g)
}

func (s *GameService) view(ctx context.Context, g *domain.Game) (*GameView, error) {
	moves, err := s.games.ListMoves(ctx, g.ID)
	if err != nil {
		return nil, err
	}
	var legal []string
	if !g.IsTerminal() {
		legal, err = chesslogic.LegalMoves(g.PGN)
		if err != nil {
			return nil, err
		}
	}
	return &GameView{Game: g, Moves: moves, LegalMoves: legal}, nil
}
