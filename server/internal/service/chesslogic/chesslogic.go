// Package chesslogic wraps the notnil/chess library to provide authoritative,
// server-side validation of all chess rules: legal move generation, castling,
// en passant, promotion, check/checkmate/stalemate detection, threefold
// repetition, the fifty-move rule and insufficient material.
package chesslogic

import (
	"fmt"
	"strings"

	"github.com/chessai/backend/internal/domain"
	"github.com/notnil/chess"
)

// State is a serializable snapshot of a game used to rebuild engine state.
type State struct {
	FEN string
	PGN string
}

// MoveOutcome describes the result of applying a move.
type MoveOutcome struct {
	FEN        string
	PGN        string
	SAN        string
	UCI        string
	IsCapture  bool
	IsCheck    bool
	TurnColor  domain.Color
	Status     domain.GameStatus
	Result     domain.GameResult
	Method     string
	LegalMoves []string
	Captured   string // piece type captured this move (e.g. "p"), empty if none
}

// NewGame returns the starting position state.
func NewGame() State {
	g := chess.NewGame()
	return State{FEN: g.Position().String(), PGN: ""}
}

// load reconstructs a *chess.Game from a previously produced PGN. An empty PGN
// yields a fresh game. This preserves full move history so repetition and the
// fifty-move rule are evaluated correctly.
func load(pgn string) (*chess.Game, error) {
	if strings.TrimSpace(pgn) == "" {
		return chess.NewGame(), nil
	}
	opt, err := chess.PGN(strings.NewReader(pgn))
	if err != nil {
		return nil, fmt.Errorf("chesslogic: parse pgn: %w", err)
	}
	return chess.NewGame(opt), nil
}

// LegalMoves returns the legal moves (UCI) available in the given game's PGN.
func LegalMoves(pgn string) ([]string, error) {
	g, err := load(pgn)
	if err != nil {
		return nil, err
	}
	return encodeLegalMoves(g), nil
}

func encodeLegalMoves(g *chess.Game) []string {
	enc := chess.UCINotation{}
	pos := g.Position()
	valid := g.ValidMoves()
	out := make([]string, 0, len(valid))
	for _, m := range valid {
		out = append(out, enc.Encode(pos, m))
	}
	return out
}

// ApplyUCI validates and applies a move expressed in UCI notation, returning a
// full outcome including the resulting status and legal continuations.
func ApplyUCI(pgn, uci string) (*MoveOutcome, error) {
	g, err := load(pgn)
	if err != nil {
		return nil, err
	}

	enc := chess.UCINotation{}
	pos := g.Position()

	var chosen *chess.Move
	for _, m := range g.ValidMoves() {
		if enc.Encode(pos, m) == uci {
			chosen = m
			break
		}
	}
	if chosen == nil {
		return nil, domain.ErrIllegalMove
	}

	san := chess.AlgebraicNotation{}.Encode(pos, chosen)

	captured := ""
	if chosen.HasTag(chess.Capture) {
		if p := pos.Board().Piece(chosen.S2()); p != chess.NoPiece {
			captured = strings.ToLower(p.Type().String())
		} else {
			// en passant: the captured pawn is not on the destination square
			captured = "p"
		}
	}

	if err := g.Move(chosen); err != nil {
		return nil, domain.ErrIllegalMove.WithCause(err)
	}

	outcome := buildOutcome(g)
	outcome.SAN = san
	outcome.UCI = uci
	outcome.IsCapture = captured != ""
	outcome.Captured = captured
	outcome.IsCheck = chosen.HasTag(chess.Check)
	return outcome, nil
}

func buildOutcome(g *chess.Game) *MoveOutcome {
	o := &MoveOutcome{
		FEN:        g.Position().String(),
		PGN:        strings.TrimSpace(g.String()),
		TurnColor:  toColor(g.Position().Turn()),
		LegalMoves: encodeLegalMoves(g),
	}

	switch g.Outcome() {
	case chess.NoOutcome:
		o.Status = domain.GameStatusActive
		o.Result = domain.ResultInProgress
	case chess.WhiteWon:
		o.Result = domain.ResultWhiteWins
		o.Status = statusFromMethod(g.Method())
	case chess.BlackWon:
		o.Result = domain.ResultBlackWins
		o.Status = statusFromMethod(g.Method())
	case chess.Draw:
		o.Result = domain.ResultDraw
		o.Status = statusFromMethod(g.Method())
	}
	o.Method = g.Method().String()
	return o
}

func statusFromMethod(m chess.Method) domain.GameStatus {
	switch m {
	case chess.Checkmate:
		return domain.GameStatusCheckmate
	case chess.Stalemate:
		return domain.GameStatusStalemate
	default:
		return domain.GameStatusDraw
	}
}

func toColor(c chess.Color) domain.Color {
	if c == chess.White {
		return domain.ColorWhite
	}
	return domain.ColorBlack
}

// TurnFromFEN returns whose turn it is from a FEN string.
func TurnFromFEN(fen string) domain.Color {
	parts := strings.Fields(fen)
	if len(parts) >= 2 && parts[1] == "b" {
		return domain.ColorBlack
	}
	return domain.ColorWhite
}
