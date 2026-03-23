package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type Event struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description,omitempty"`
	Location    string    `json:"location"`
	City        string    `json:"city,omitempty"`
	State       string    `json:"state,omitempty"`
	StartsAt    time.Time `json:"starts_at"`
	EndsAt      time.Time `json:"ends_at"`
	OrganizerID uuid.UUID `json:"organizer_id"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type Participant struct {
	EventID  uuid.UUID `json:"event_id"`
	UserID   uuid.UUID `json:"user_id"`
	JoinedAt time.Time `json:"joined_at"`
}

type CreateEventInput struct {
	Name        string
	Description string
	Location    string
	City        string
	State       string
	StartsAt    time.Time
	EndsAt      time.Time
	OrganizerID uuid.UUID
}

type EventRepository interface {
	Create(ctx context.Context, input CreateEventInput) (*Event, error)
	GetByID(ctx context.Context, id uuid.UUID) (*Event, error)
	List(ctx context.Context, status string, limit, offset int) ([]Event, int, error)
	ListByUser(ctx context.Context, userID uuid.UUID, status string) ([]Event, error)
	JoinEvent(ctx context.Context, eventID, userID uuid.UUID) error
	GetParticipants(ctx context.Context, eventID uuid.UUID, limit, offset int) ([]Participant, int, error)
	GetParticipantCount(ctx context.Context, eventID uuid.UUID) (int, error)
}
