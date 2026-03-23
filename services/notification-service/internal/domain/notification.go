package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type PushToken struct {
	ID        uuid.UUID `json:"id"`
	UserID    uuid.UUID `json:"user_id"`
	Token     string    `json:"token"`
	Platform  string    `json:"platform"` // ios, android
	CreatedAt time.Time `json:"created_at"`
}

type RegisterTokenInput struct {
	Token    string `json:"token"`
	Platform string `json:"platform"`
}

type PushTokenRepository interface {
	Register(ctx context.Context, userID uuid.UUID, input RegisterTokenInput) error
	Unregister(ctx context.Context, token string) error
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]PushToken, error)
}
