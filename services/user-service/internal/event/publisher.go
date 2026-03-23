package event

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/henilveira/linker/pkg/kafka"
	"github.com/henilveira/linker/services/user-service/internal/domain"
)

type Publisher struct {
	producer *kafka.Producer
}

func NewPublisher(producer *kafka.Producer) *Publisher {
	return &Publisher{producer: producer}
}

type UserRegisteredPayload struct {
	UserID    uuid.UUID `json:"user_id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Company   string    `json:"company,omitempty"`
	Role      string    `json:"role,omitempty"`
	Provider  string    `json:"provider"`
	CreatedAt time.Time `json:"created_at"`
}

type UserUpdatedPayload struct {
	UserID        uuid.UUID `json:"user_id"`
	ChangedFields []string  `json:"changed_fields"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (p *Publisher) PublishUserRegistered(ctx context.Context, user *domain.User) error {
	payload := UserRegisteredPayload{
		UserID:    user.ID,
		Name:      user.Name,
		Email:     user.Email,
		Company:   user.Company,
		Role:      user.Role,
		Provider:  user.Provider,
		CreatedAt: user.CreatedAt,
	}

	event, err := kafka.NewEvent("user.registered", "user-service", payload)
	if err != nil {
		return fmt.Errorf("failed to create user registered event: %w", err)
	}

	if err := p.producer.Publish(ctx, kafka.TopicUserRegistered, user.ID.String(), event); err != nil {
		return fmt.Errorf("failed to publish user registered event: %w", err)
	}

	return nil
}

func (p *Publisher) PublishUserUpdated(ctx context.Context, userID uuid.UUID, changedFields []string) error {
	payload := UserUpdatedPayload{
		UserID:        userID,
		ChangedFields: changedFields,
		UpdatedAt:     time.Now().UTC(),
	}

	event, err := kafka.NewEvent("user.updated", "user-service", payload)
	if err != nil {
		return fmt.Errorf("failed to create user updated event: %w", err)
	}

	if err := p.producer.Publish(ctx, kafka.TopicUserUpdated, userID.String(), event); err != nil {
		return fmt.Errorf("failed to publish user updated event: %w", err)
	}

	return nil
}
