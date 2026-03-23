package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/henilveira/linker/pkg/domain"
	"github.com/henilveira/linker/pkg/kafka"
	"github.com/henilveira/linker/services/bracelet-service/internal/service"
)

type NFCConsumerHandler struct {
	svc      *service.BraceletService
	producer *kafka.Producer
}

func NewNFCConsumerHandler(svc *service.BraceletService, producer *kafka.Producer) *NFCConsumerHandler {
	return &NFCConsumerHandler{
		svc:      svc,
		producer: producer,
	}
}

func (h *NFCConsumerHandler) Handle(ctx context.Context, event kafka.Event) error {
	var scanData domain.NFCScannedData
	if err := json.Unmarshal(event.Data, &scanData); err != nil {
		return fmt.Errorf("failed to unmarshal NFCScannedData: %w", err)
	}

	log.Printf("[nfc-consumer] processing NFC scan event: scanner=%s nfc_tag=%s", scanData.ScannerID, scanData.NFCTag)

	// Resolve bracelet owner
	ownerID, err := h.svc.ResolveBraceletOwner(ctx, scanData.NFCTag)
	if err != nil {
		return fmt.Errorf("failed to resolve bracelet owner: %w", err)
	}
	if ownerID == nil {
		log.Printf("[nfc-consumer] no owner found for NFC tag %s, skipping", scanData.NFCTag)
		return nil
	}

	if *ownerID == scanData.ScannerID {
		log.Printf("[nfc-consumer] scanner scanned their own bracelet, skipping")
		return nil
	}

	// Publish ConnectionRequested event
	requestID := uuid.New()
	evt, err := kafka.NewEvent(kafka.TopicConnectionRequested, "bracelet-service", map[string]interface{}{
		"request_id":   requestID.String(),
		"from_user_id": scanData.ScannerID.String(),
		"to_user_id":   ownerID.String(),
		"event_id":     scanData.EventID.String(),
		"method":       "nfc",
		"requested_at": time.Now().UTC(),
	})
	if err != nil {
		return fmt.Errorf("failed to create ConnectionRequested event: %w", err)
	}

	if err := h.producer.Publish(ctx, kafka.TopicConnectionRequested, requestID.String(), evt); err != nil {
		return fmt.Errorf("failed to publish ConnectionRequested: %w", err)
	}

	log.Printf("[nfc-consumer] published ConnectionRequested: from=%s to=%s", scanData.ScannerID, *ownerID)
	return nil
}

// PostgresIdempotencyChecker implements kafka.IdempotencyChecker using a processed_events table.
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
	query := `
		INSERT INTO processed_events (event_id, processed_at)
		VALUES ($1, NOW())
		ON CONFLICT (event_id) DO NOTHING
	`

	_, err := c.pool.Exec(ctx, query, eventID)
	if err != nil {
		return fmt.Errorf("failed to mark event as processed: %w", err)
	}

	return nil
}
