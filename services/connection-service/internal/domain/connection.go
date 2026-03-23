package domain

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Connection struct {
	ID         uuid.UUID `json:"id"`
	UserA      uuid.UUID `json:"user_a"`
	UserB      uuid.UUID `json:"user_b"`
	EventID    uuid.UUID `json:"event_id"`
	UniqueHash string    `json:"unique_hash"`
	CreatedAt  time.Time `json:"created_at"`
}

type ConnectionRequest struct {
	ID          uuid.UUID       `json:"id"`
	FromUserID  uuid.UUID       `json:"from_user_id"`
	ToUserID    uuid.UUID       `json:"to_user_id"`
	EventID     uuid.UUID       `json:"event_id"`
	Status      string          `json:"status"` // pending, accepted, rejected, expired
	SharedLinks json.RawMessage `json:"shared_links"`
	CreatedAt   time.Time       `json:"created_at"`
	RespondedAt *time.Time      `json:"responded_at,omitempty"`
}

type ConnectionRepository interface {
	CreateConnection(ctx context.Context, userA, userB, eventID uuid.UUID, uniqueHash string) (*Connection, error)
	GetConnectionByID(ctx context.Context, id uuid.UUID) (*Connection, error)
	ListByUser(ctx context.Context, userID uuid.UUID, limit, offset int) ([]Connection, int, error)
	CreateRequest(ctx context.Context, req *ConnectionRequest) error
	GetRequestByID(ctx context.Context, id uuid.UUID) (*ConnectionRequest, error)
	UpdateRequestStatus(ctx context.Context, id uuid.UUID, status string) error
	ListPendingRequests(ctx context.Context, userID uuid.UUID) ([]ConnectionRequest, error)
	ConnectionExists(ctx context.Context, uniqueHash string) (bool, error)
}
