package postgres

import (
	"context"
	"errors"

	"github.com/chessai/backend/internal/domain"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// UserRepo is a PostgreSQL-backed user/statistics repository.
type UserRepo struct {
	pool *pgxpool.Pool
}

// NewUserRepo constructs a UserRepo.
func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

func (r *UserRepo) CreateUser(ctx context.Context, u *domain.User) error {
	const q = `
		INSERT INTO users (
			id, email, display_name, avatar_url, provider, password_hash,
			preferred_color, default_difficulty, theme, notifications_on,
			created_at, updated_at
		) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`
	_, err := r.pool.Exec(ctx, q,
		u.ID, u.Email, u.DisplayName, u.AvatarURL, u.Provider, u.PasswordHash,
		u.PreferredColor, u.DefaultDifficulty, u.Theme, u.NotificationsOn,
		u.CreatedAt, u.UpdatedAt,
	)
	return err
}

func (r *UserRepo) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	const q = `
		SELECT id, email, display_name, avatar_url, provider, password_hash,
			preferred_color, default_difficulty, theme, notifications_on,
			created_at, updated_at
		FROM users WHERE email = $1`
	u, err := scanUser(r.pool.QueryRow(ctx, q, email))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	return u, err
}

func (r *UserRepo) GetUserByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	const q = `
		SELECT id, email, display_name, avatar_url, provider, password_hash,
			preferred_color, default_difficulty, theme, notifications_on,
			created_at, updated_at
		FROM users WHERE id = $1`
	u, err := scanUser(r.pool.QueryRow(ctx, q, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	return u, err
}

func (r *UserRepo) UpdateUser(ctx context.Context, u *domain.User) error {
	const q = `
		UPDATE users SET
			display_name=$2, avatar_url=$3, preferred_color=$4,
			default_difficulty=$5, theme=$6, notifications_on=$7, updated_at=$8
		WHERE id=$1`
	ct, err := r.pool.Exec(ctx, q,
		u.ID, u.DisplayName, u.AvatarURL, u.PreferredColor,
		u.DefaultDifficulty, u.Theme, u.NotificationsOn, u.UpdatedAt,
	)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return domain.ErrUserNotFound
	}
	return nil
}

// GetStatistics computes aggregate statistics on the fly from the games table.
func (r *UserRepo) GetStatistics(ctx context.Context, userID uuid.UUID) (*domain.Statistics, error) {
	stats := &domain.Statistics{UserID: userID}

	const q = `
		SELECT
			COUNT(*) FILTER (WHERE status <> 'active') AS played,
			COUNT(*) FILTER (WHERE
				(human_color = 'white' AND result = 'white_wins') OR
				(human_color = 'black' AND result = 'black_wins')) AS wins,
			COUNT(*) FILTER (WHERE
				(human_color = 'white' AND result = 'black_wins') OR
				(human_color = 'black' AND result = 'white_wins')) AS losses,
			COUNT(*) FILTER (WHERE result = 'draw') AS draws,
			COALESCE(AVG(EXTRACT(EPOCH FROM (completed_at - created_at)))
				FILTER (WHERE completed_at IS NOT NULL), 0) AS avg_dur
		FROM games WHERE user_id = $1`

	var avg float64
	if err := r.pool.QueryRow(ctx, q, userID).Scan(
		&stats.GamesPlayed, &stats.Wins, &stats.Losses, &stats.Draws, &avg,
	); err != nil {
		return nil, err
	}
	stats.AvgDurationSec = int(avg)
	if stats.GamesPlayed > 0 {
		stats.WinPercentage = float64(stats.Wins) / float64(stats.GamesPlayed) * 100
	}
	return stats, nil
}

func scanUser(row rowScanner) (*domain.User, error) {
	var u domain.User
	err := row.Scan(
		&u.ID, &u.Email, &u.DisplayName, &u.AvatarURL, &u.Provider, &u.PasswordHash,
		&u.PreferredColor, &u.DefaultDifficulty, &u.Theme, &u.NotificationsOn,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &u, nil
}
