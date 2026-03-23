package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/henilveira/linker/pkg/kafka"
	"github.com/henilveira/linker/services/connection-service/internal/service"
)

// PostgresIdempotencyChecker implements kafka.IdempotencyChecker using a
// processed_events table in PostgreSQL.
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
	query := `INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT DO NOTHING`
	_, err := c.pool.Exec(ctx, query, eventID)
	if err != nil {
		return fmt.Errorf("failed to mark event as processed: %w", err)
	}
	return nil
}

// ConnectionRequestedData represents the data payload for a connection.requested event.
type ConnectionRequestedData struct {
	ConnectionID uuid.UUID       `json:"connection_id"`
	RequesterID  uuid.UUID       `json:"requester_id"`
	TargetID     uuid.UUID       `json:"target_id"`
	EventID      uuid.UUID       `json:"event_id"`
	SharedLinks  json.RawMessage `json:"shared_links"`
}

// NewConnectionRequestedConsumer creates a Kafka consumer that processes
// linker.connection.requested events. It deserializes the event data and calls
// service.CreateConnectionFromEvent to create a pending ConnectionRequest.
func NewConnectionRequestedConsumer(
	brokers []string,
	groupID string,
	svc *service.ConnectionService,
	checker kafka.IdempotencyChecker,
	dlqProducer *kafka.Producer,
) *kafka.Consumer {
	handler := func(ctx context.Context, event kafka.Event) error {
		var data ConnectionRequestedData
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return fmt.Errorf("failed to unmarshal ConnectionRequestedData: %w", err)
		}

		log.Printf("[consumer] processing connection.requested: requester=%s target=%s event=%s",
			data.RequesterID, data.TargetID, data.EventID)

		if err := svc.CreateConnectionFromEvent(ctx, data.RequesterID, data.TargetID, data.EventID, data.SharedLinks); err != nil {
			return fmt.Errorf("failed to create connection from event: %w", err)
		}

		log.Printf("[consumer] connection request created for requester=%s target=%s", data.RequesterID, data.TargetID)
		return nil
	}

	return kafka.NewConsumer(
		brokers,
		groupID,
		kafka.TopicConnectionRequested,
		handler,
		checker,
		dlqProducer,
	)
}

// ConnectionAcceptedData represents the data payload for a connection.accepted event.
type ConnectionAcceptedData struct {
	ConnectionID uuid.UUID `json:"connection_id"`
	RequesterID  uuid.UUID `json:"requester_id"`
	TargetID     uuid.UUID `json:"target_id"`
}

// NewConnectionAcceptedConsumer creates a Kafka consumer that processes
// linker.connection.accepted events. This consumer is used for logging and
// auditing purposes; the actual connection creation happens synchronously
// in the AcceptRequest handler.
func NewConnectionAcceptedConsumer(
	brokers []string,
	groupID string,
	checker kafka.IdempotencyChecker,
	dlqProducer *kafka.Producer,
) *kafka.Consumer {
	handler := func(ctx context.Context, event kafka.Event) error {
		var data ConnectionAcceptedData
		if err := json.Unmarshal(event.Data, &data); err != nil {
			return fmt.Errorf("failed to unmarshal ConnectionAcceptedData: %w", err)
		}

		log.Printf("[consumer] connection.accepted: connection=%s requester=%s target=%s (audit log)",
			data.ConnectionID, data.RequesterID, data.TargetID)

		return nil
	}

	return kafka.NewConsumer(
		brokers,
		groupID+"-accepted",
		kafka.TopicConnectionAccepted,
		handler,
		checker,
		dlqProducer,
	)
}
