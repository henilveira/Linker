package repository

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresIdempotencyChecker struct {
	pool *pgxpool.Pool
}

func NewPostgresIdempotencyChecker(pool *pgxpool.Pool) *PostgresIdempotencyChecker {
	return &PostgresIdempotencyChecker{pool: pool}
}

func (c *PostgresIdempotencyChecker) IsProcessed(ctx context.Context, eventID uuid.UUID) (bool, error) {
	query := `SELECT EXISTS(SELECT 1 FROM processed_events WHERE event_id = $1)`

	var exists bool
	err := c.pool.QueryRow(ctx, query, eventID).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check if event is processed: %w", err)
	}

	return exists, nil
}

func (c *PostgresIdempotencyChecker) MarkProcessed(ctx context.Context, eventID uuid.UUID) error {
	query := `INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT DO NOTHING`

	_, err := c.pool.Exec(ctx, query, eventID)
	if err != nil {
		return fmt.Errorf("failed to mark event as processed: %w", err)
	}

	return nil
}
