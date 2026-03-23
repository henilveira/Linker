package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/henilveira/linker/pkg/kafka"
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
		return false, fmt.Errorf("failed to check processed event: %w", err)
	}
	return exists, nil
}

func (c *PostgresIdempotencyChecker) MarkProcessed(ctx context.Context, eventID uuid.UUID) error {
	query := `INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT (event_id) DO NOTHING`
	_, err := c.pool.Exec(ctx, query, eventID)
	if err != nil {
		return fmt.Errorf("failed to mark event as processed: %w", err)
	}
	return nil
}

func HandleUserRegistered(ctx context.Context, event kafka.Event) error {
	var data map[string]interface{}
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return fmt.Errorf("failed to unmarshal user registered data: %w", err)
	}

	userID, _ := data["user_id"].(string)
	email, _ := data["email"].(string)

	log.Printf("[event-service] user registered: id=%s email=%s — user is now eligible to join events", userID, email)

	return nil
}

func HandleBraceletLinked(ctx context.Context, event kafka.Event) error {
	var data map[string]interface{}
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return fmt.Errorf("failed to unmarshal bracelet linked data: %w", err)
	}

	userID, _ := data["user_id"].(string)
	braceletID, _ := data["bracelet_id"].(string)

	log.Printf("[event-service] bracelet linked: user_id=%s bracelet_id=%s — could mark event check-in", userID, braceletID)

	return nil
}
