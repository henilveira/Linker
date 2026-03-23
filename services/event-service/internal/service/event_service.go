package service

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"

	"github.com/henilveira/linker/pkg/kafka"
	"github.com/henilveira/linker/services/event-service/internal/domain"
)

type EventService struct {
	repo     domain.EventRepository
	producer *kafka.Producer
}

func NewEventService(repo domain.EventRepository, producer *kafka.Producer) *EventService {
	return &EventService{
		repo:     repo,
		producer: producer,
	}
}

func (s *EventService) CreateEvent(ctx context.Context, input domain.CreateEventInput) (*domain.Event, error) {
	if input.Name == "" {
		return nil, fmt.Errorf("event name is required")
	}
	if input.Location == "" {
		return nil, fmt.Errorf("event location is required")
	}
	if input.StartsAt.IsZero() || input.EndsAt.IsZero() {
		return nil, fmt.Errorf("event start and end times are required")
	}
	if input.EndsAt.Before(input.StartsAt) {
		return nil, fmt.Errorf("event end time must be after start time")
	}
	if input.OrganizerID == uuid.Nil {
		return nil, fmt.Errorf("organizer ID is required")
	}

	event, err := s.repo.Create(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to create event: %w", err)
	}

	if s.producer != nil {
		evt, err := kafka.NewEvent(kafka.TopicEventCreated, "event-service", map[string]interface{}{
			"event_id":     event.ID.String(),
			"name":         event.Name,
			"location":     event.Location,
			"organizer_id": event.OrganizerID.String(),
			"starts_at":    event.StartsAt,
			"ends_at":      event.EndsAt,
			"status":       event.Status,
		})
		if err != nil {
			log.Printf("[event-service] failed to create kafka event: %v", err)
		} else {
			if pubErr := s.producer.Publish(ctx, kafka.TopicEventCreated, event.ID.String(), evt); pubErr != nil {
				log.Printf("[event-service] failed to publish EventCreated: %v", pubErr)
			}
		}
	}

	return event, nil
}

func (s *EventService) GetByID(ctx context.Context, id uuid.UUID) (*domain.Event, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *EventService) List(ctx context.Context, status string, limit, offset int) ([]domain.Event, int, error) {
	return s.repo.List(ctx, status, limit, offset)
}

func (s *EventService) ListByUser(ctx context.Context, userID uuid.UUID, status string) ([]domain.Event, error) {
	return s.repo.ListByUser(ctx, userID, status)
}

func (s *EventService) JoinEvent(ctx context.Context, eventID, userID uuid.UUID) error {
	event, err := s.repo.GetByID(ctx, eventID)
	if err != nil {
		return fmt.Errorf("event not found: %w", err)
	}

	if event.Status == "ended" {
		return fmt.Errorf("cannot join an ended event")
	}

	if err := s.repo.JoinEvent(ctx, eventID, userID); err != nil {
		return fmt.Errorf("failed to join event: %w", err)
	}

	if s.producer != nil {
		evt, err := kafka.NewEvent(kafka.TopicParticipantJoined, "event-service", map[string]interface{}{
			"event_id": eventID.String(),
			"user_id":  userID.String(),
			"event":    event.Name,
		})
		if err != nil {
			log.Printf("[event-service] failed to create kafka event: %v", err)
		} else {
			if pubErr := s.producer.Publish(ctx, kafka.TopicParticipantJoined, eventID.String(), evt); pubErr != nil {
				log.Printf("[event-service] failed to publish ParticipantJoined: %v", pubErr)
			}
		}
	}

	return nil
}

func (s *EventService) GetParticipants(ctx context.Context, eventID uuid.UUID, limit, offset int) ([]domain.Participant, int, error) {
	return s.repo.GetParticipants(ctx, eventID, limit, offset)
}

func (s *EventService) GetParticipantCount(ctx context.Context, eventID uuid.UUID) (int, error) {
	return s.repo.GetParticipantCount(ctx, eventID)
}
