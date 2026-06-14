package chesslogic

import (
	"testing"

	"github.com/chessai/backend/internal/domain"
)

func TestNewGameHasTwentyLegalMoves(t *testing.T) {
	moves, err := LegalMoves("")
	if err != nil {
		t.Fatalf("LegalMoves: %v", err)
	}
	if len(moves) != 20 {
		t.Fatalf("expected 20 opening moves, got %d", len(moves))
	}
}

func TestApplyLegalMove(t *testing.T) {
	out, err := ApplyUCI("", "e2e4")
	if err != nil {
		t.Fatalf("ApplyUCI: %v", err)
	}
	if out.SAN != "e4" {
		t.Fatalf("expected SAN e4, got %q", out.SAN)
	}
	if out.TurnColor != domain.ColorBlack {
		t.Fatalf("expected black to move, got %s", out.TurnColor)
	}
	if out.Status != domain.GameStatusActive {
		t.Fatalf("expected active game, got %s", out.Status)
	}
}

func TestRejectIllegalMove(t *testing.T) {
	if _, err := ApplyUCI("", "e2e5"); err == nil {
		t.Fatal("expected illegal move to be rejected")
	}
}

func TestFoolsMateIsCheckmate(t *testing.T) {
	// 1. f3 e5 2. g4 Qh4# — fastest checkmate.
	pgn := ""
	for _, uci := range []string{"f2f3", "e7e5", "g2g4", "d8h4"} {
		out, err := ApplyUCI(pgn, uci)
		if err != nil {
			t.Fatalf("ApplyUCI(%s): %v", uci, err)
		}
		pgn = out.PGN
		if uci == "d8h4" {
			if out.Status != domain.GameStatusCheckmate {
				t.Fatalf("expected checkmate, got %s", out.Status)
			}
			if out.Result != domain.ResultBlackWins {
				t.Fatalf("expected black win, got %s", out.Result)
			}
		}
	}
}
