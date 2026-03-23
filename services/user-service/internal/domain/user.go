package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID         uuid.UUID `json:"id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Company    string    `json:"company,omitempty"`
	Role       string    `json:"role,omitempty"`
	AvatarURL  string    `json:"avatar_url,omitempty"`
	Provider   string    `json:"provider"`
	ProviderID string    `json:"provider_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type SocialLink struct {
	ID       uuid.UUID `json:"id"`
	UserID   uuid.UUID `json:"user_id"`
	Platform string    `json:"platform"`
	Value    string    `json:"value"`
	Visible  bool      `json:"visible"`
}

type CreateUserInput struct {
	Name       string
	Email      string
	Company    string
	Role       string
	Provider   string
	ProviderID string
}

type UpdateUserInput struct {
	Name    *string
	Company *string
	Role    *string
}

type UserRepository interface {
	Create(ctx context.Context, input CreateUserInput) (*User, error)
	GetByID(ctx context.Context, id uuid.UUID) (*User, error)
	GetByProviderID(ctx context.Context, provider, providerID string) (*User, error)
	Update(ctx context.Context, id uuid.UUID, input UpdateUserInput) (*User, error)
	GetSocialLinks(ctx context.Context, userID uuid.UUID) ([]SocialLink, error)
	SetSocialLinks(ctx context.Context, userID uuid.UUID, links []SocialLink) error
}
