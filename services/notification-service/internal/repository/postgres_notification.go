package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/henilveira/linker/services/notification-service/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresPushTokenRepository struct {
	pool *pgxpool.Pool
}

func NewPostgresPushTokenRepository(pool *pgxpool.Pool) *PostgresPushTokenRepository {
	return &PostgresPushTokenRepository{pool: pool}
}

func (r *PostgresPushTokenRepository) Register(ctx context.Context, userID uuid.UUID, input domain.RegisterTokenInput) error {
	query := `
		INSERT INTO push_tokens (user_id, token, platform)
		VALUES ($1, $2, $3)
		ON CONFLICT (token) DO UPDATE
		SET user_id = EXCLUDED.user_id,
		    platform = EXCLUDED.platform,
		    created_at = now()
	`

	_, err := r.pool.Exec(ctx, query, userID, input.Token, input.Platform)
	if err != nil {
		return fmt.Errorf("failed to register push token: %w", err)
	}

	return nil
}

func (r *PostgresPushTokenRepository) Unregister(ctx context.Context, token string) error {
	query := `DELETE FROM push_tokens WHERE token = $1`

	_, err := r.pool.Exec(ctx, query, token)
	if err != nil {
		return fmt.Errorf("failed to unregister push token: %w", err)
	}

	return nil
}

func (r *PostgresPushTokenRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]domain.PushToken, error) {
	query := `SELECT id, user_id, token, platform, created_at FROM push_tokens WHERE user_id = $1`

	rows, err := r.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get push tokens: %w", err)
	}
	defer rows.Close()

	var tokens []domain.PushToken
	for rows.Next() {
		var t domain.PushToken
		if err := rows.Scan(&t.ID, &t.UserID, &t.Token, &t.Platform, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan push token: %w", err)
		}
		tokens = append(tokens, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating push tokens: %w", err)
	}

	return tokens, nil
}
