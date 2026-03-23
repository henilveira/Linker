package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"

	"github.com/henilveira/linker/pkg/kafka"
	"github.com/henilveira/linker/services/connection-service/internal/domain"
)

type ConnectionService struct {
	repo     domain.ConnectionRepository
	producer *kafka.Producer
}

func NewConnectionService(repo domain.ConnectionRepository, producer *kafka.Producer) *ConnectionService {
	return &ConnectionService{
		repo:     repo,
		producer: producer,
	}
}

func (s *ConnectionService) AcceptRequest(ctx context.Context, requestID uuid.UUID) (*domain.Connection, error) {
	req, err := s.repo.GetRequestByID(ctx, requestID)
	if err != nil {
		return nil, fmt.Errorf("failed to get request: %w", err)
	}

	if req.Status != "pending" {
		return nil, fmt.Errorf("connection request is not pending, current status: %s", req.Status)
	}

	if err := s.repo.UpdateRequestStatus(ctx, requestID, "accepted"); err != nil {
		return nil, fmt.Errorf("failed to update request status: %w", err)
	}

	canonA, canonB := domain.CanonicalOrder(req.FromUserID, req.ToUserID)
	uniqueHash := domain.UniqueHash(req.FromUserID, req.ToUserID, req.EventID)

	conn, err := s.repo.CreateConnection(ctx, canonA, canonB, req.EventID, uniqueHash)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection: %w", err)
	}

	// Publish ConnectionAccepted event
	if s.producer != nil {
		now := time.Now().UTC()

		acceptedEvt, err := kafka.NewEvent(kafka.TopicConnectionAccepted, "connection-service", map[string]interface{}{
			"connection_id": req.ID.String(),
			"requester_id":  req.FromUserID.String(),
			"target_id":     req.ToUserID.String(),
			"accepted_at":   now,
		})
		if err != nil {
			log.Printf("[connection-service] failed to create ConnectionAccepted event: %v", err)
		} else {
			if pubErr := s.producer.Publish(ctx, kafka.TopicConnectionAccepted, req.ID.String(), acceptedEvt); pubErr != nil {
				log.Printf("[connection-service] failed to publish ConnectionAccepted: %v", pubErr)
			}
		}

		// Publish ConnectionCreated event
		createdEvt, err := kafka.NewEvent(kafka.TopicConnectionCreated, "connection-service", map[string]interface{}{
			"connection_id": conn.ID.String(),
			"user_a_id":     conn.UserA.String(),
			"user_b_id":     conn.UserB.String(),
			"event_id":      conn.EventID.String(),
			"method":        "request",
			"created_at":    conn.CreatedAt,
		})
		if err != nil {
			log.Printf("[connection-service] failed to create ConnectionCreated event: %v", err)
		} else {
			if pubErr := s.producer.Publish(ctx, kafka.TopicConnectionCreated, conn.ID.String(), createdEvt); pubErr != nil {
				log.Printf("[connection-service] failed to publish ConnectionCreated: %v", pubErr)
			}
		}
	}

	return conn, nil
}

func (s *ConnectionService) RejectRequest(ctx context.Context, requestID uuid.UUID) error {
	req, err := s.repo.GetRequestByID(ctx, requestID)
	if err != nil {
		return fmt.Errorf("failed to get request: %w", err)
	}

	if req.Status != "pending" {
		return fmt.Errorf("connection request is not pending, current status: %s", req.Status)
	}

	if err := s.repo.UpdateRequestStatus(ctx, requestID, "rejected"); err != nil {
		return fmt.Errorf("failed to update request status: %w", err)
	}

	if s.producer != nil {
		rejectedEvt, err := kafka.NewEvent(kafka.TopicConnectionRejected, "connection-service", map[string]interface{}{
			"connection_id": req.ID.String(),
			"requester_id":  req.FromUserID.String(),
			"target_id":     req.ToUserID.String(),
			"rejected_at":   time.Now().UTC(),
		})
		if err != nil {
			log.Printf("[connection-service] failed to create ConnectionRejected event: %v", err)
		} else {
			if pubErr := s.producer.Publish(ctx, kafka.TopicConnectionRejected, req.ID.String(), rejectedEvt); pubErr != nil {
				log.Printf("[connection-service] failed to publish ConnectionRejected: %v", pubErr)
			}
		}
	}

	return nil
}

func (s *ConnectionService) ListConnections(ctx context.Context, userID uuid.UUID, page, perPage int) ([]domain.Connection, int, error) {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	offset := (page - 1) * perPage
	return s.repo.ListByUser(ctx, userID, perPage, offset)
}

func (s *ConnectionService) GetConnection(ctx context.Context, id uuid.UUID) (*domain.Connection, error) {
	return s.repo.GetConnectionByID(ctx, id)
}

func (s *ConnectionService) GetPendingRequests(ctx context.Context, userID uuid.UUID) ([]domain.ConnectionRequest, error) {
	return s.repo.ListPendingRequests(ctx, userID)
}

func (s *ConnectionService) CreateConnectionFromEvent(ctx context.Context, fromUserID, toUserID, eventID uuid.UUID, sharedLinks json.RawMessage) error {
	req := &domain.ConnectionRequest{
		ID:          uuid.New(),
		FromUserID:  fromUserID,
		ToUserID:    toUserID,
		EventID:     eventID,
		Status:      "pending",
		SharedLinks: sharedLinks,
		CreatedAt:   time.Now().UTC(),
	}

	if err := s.repo.CreateRequest(ctx, req); err != nil {
		return fmt.Errorf("failed to create connection request: %w", err)
	}

	return nil
}
