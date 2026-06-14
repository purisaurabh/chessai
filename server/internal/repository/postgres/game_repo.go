package postgres

import (
	"context"
	"errors"

	"github.com/chessai/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// GameRepo is a PostgreSQL-backed game/move repository.
type GameRepo struct {
	pool *pgxpool.Pool
}

// NewGameRepo constructs a GameRepo.
func NewGameRepo(pool *pgxpool.Pool) *GameRepo {
	return &GameRepo{pool: pool}
}

func (r *GameRepo) CreateGame(ctx context.Context, g *domain.Game) error {
	const q = `
		INSERT INTO games (
			id, user_id, human_color, difficulty, status, result, fen, pgn,
			move_count, turn_color, in_check, captured_by_you, captured_by_ai,
			created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`
	_, err := r.pool.Exec(ctx, q,
		g.ID, g.UserID, g.HumanColor, g.Difficulty, g.Status, g.Result, g.FEN, g.PGN,
		g.MoveCount, g.TurnColor, g.InCheck, g.CapturedByYou, g.CapturedByAI,
		g.CreatedAt, g.UpdatedAt,
	)
	return err
}

func (r *GameRepo) GetGame(ctx context.Context, id uuid.UUID) (*domain.Game, error) {
	const q = `
		SELECT id, user_id, human_color, difficulty, status, result, fen, pgn,
			move_count, turn_color, in_check, captured_by_you, captured_by_ai,
			created_at, updated_at, completed_at
		FROM games WHERE id = $1`
	g, err := scanGame(r.pool.QueryRow(ctx, q, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrGameNotFound
	}
	return g, err
}

func (r *GameRepo) UpdateGame(ctx context.Context, g *domain.Game) error {
	const q = `
		UPDATE games SET
			status=$2, result=$3, fen=$4, pgn=$5, move_count=$6, turn_color=$7,
			in_check=$8, captured_by_you=$9, captured_by_ai=$10, difficulty=$11,
			updated_at=$12, completed_at=$13
		WHERE id=$1`
	ct, err := r.pool.Exec(ctx, q,
		g.ID, g.Status, g.Result, g.FEN, g.PGN, g.MoveCount, g.TurnColor,
		g.InCheck, g.CapturedByYou, g.CapturedByAI, g.Difficulty,
		g.UpdatedAt, g.CompletedAt,
	)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrGameNotFound
	}
	return nil
}

func (r *GameRepo) ListGames(ctx context.Context, userID *uuid.UUID, limit, offset int) ([]domain.Game, error) {
	var rows pgx.Rows
	var err error
	if userID != nil {
		rows, err = r.pool.Query(ctx, `
			SELECT id, user_id, human_color, difficulty, status, result, fen, pgn,
				move_count, turn_color, in_check, captured_by_you, captured_by_ai,
				created_at, updated_at, completed_at
			FROM games WHERE user_id = $1
			ORDER BY created_at DESC LIMIT $2 OFFSET $3`, *userID, limit, offset)
	} else {
		rows, err = r.pool.Query(ctx, `
			SELECT id, user_id, human_color, difficulty, status, result, fen, pgn,
				move_count, turn_color, in_check, captured_by_you, captured_by_ai,
				created_at, updated_at, completed_at
			FROM games ORDER BY created_at DESC LIMIT $1 OFFSET $2`, limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Game
	for rows.Next() {
		g, err := scanGame(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, *g)
	}
	return out, rows.Err()
}

func (r *GameRepo) AddMove(ctx context.Context, m *domain.Move) error {
	const q = `
		INSERT INTO moves (
			id, game_id, ply, color, uci, san, fen_after,
			is_capture, is_check, is_by_engine, created_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)`
	_, err := r.pool.Exec(ctx, q,
		m.ID, m.GameID, m.Ply, m.Color, m.UCI, m.SAN, m.FENAfter,
		m.IsCapture, m.IsCheck, m.IsByEngine, m.CreatedAt,
	)
	return err
}

func (r *GameRepo) ListMoves(ctx context.Context, gameID uuid.UUID) ([]domain.Move, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, game_id, ply, color, uci, san, fen_after,
			is_capture, is_check, is_by_engine, created_at
		FROM moves WHERE game_id = $1 ORDER BY ply ASC`, gameID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]domain.Move, 0)
	for rows.Next() {
		var m domain.Move
		if err := rows.Scan(
			&m.ID, &m.GameID, &m.Ply, &m.Color, &m.UCI, &m.SAN, &m.FENAfter,
			&m.IsCapture, &m.IsCheck, &m.IsByEngine, &m.CreatedAt,
		); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// rowScanner is satisfied by both pgx.Row and pgx.Rows.
type rowScanner interface {
	Scan(dest ...any) error
}

func scanGame(row rowScanner) (*domain.Game, error) {
	var g domain.Game
	err := row.Scan(
		&g.ID, &g.UserID, &g.HumanColor, &g.Difficulty, &g.Status, &g.Result,
		&g.FEN, &g.PGN, &g.MoveCount, &g.TurnColor, &g.InCheck,
		&g.CapturedByYou, &g.CapturedByAI, &g.CreatedAt, &g.UpdatedAt, &g.CompletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &g, nil
}
