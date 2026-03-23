package service

import (
	"context"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/henilveira/linker/services/notification-service/internal/domain"
)

type PushService struct {
	repo domain.PushTokenRepository
}

func NewPushService(repo domain.PushTokenRepository) *PushService {
	return &PushService{repo: repo}
}

func (s *PushService) RegisterToken(ctx context.Context, userID uuid.UUID, input domain.RegisterTokenInput) error {
	if input.Token == "" {
		return fmt.Errorf("token is required")
	}
	if input.Platform != "ios" && input.Platform != "android" {
		return fmt.Errorf("platform must be 'ios' or 'android'")
	}

	return s.repo.Register(ctx, userID, input)
}

func (s *PushService) UnregisterToken(ctx context.Context, token string) error {
	if token == "" {
		return fmt.Errorf("token is required")
	}

	return s.repo.Unregister(ctx, token)
}

func (s *PushService) SendToUser(ctx context.Context, userID uuid.UUID, title, body string, data map[string]string) error {
	tokens, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get tokens for user %s: %w", userID, err)
	}

	if len(tokens) == 0 {
		log.Printf("[push] no push tokens found for user %s, skipping notification", userID)
		return nil
	}

	for _, t := range tokens {
		// TODO: Integrate with Firebase Cloud Messaging (FCM) to send actual push notifications.
		log.Printf("[push] would send FCM push to token=%s platform=%s | title=%q body=%q data=%v",
			t.Token, t.Platform, title, body, data)
	}

	return nil
}

func (s *PushService) NotifyConnectionRequested(ctx context.Context, toUserID uuid.UUID, fromUserName, fromUserRole, fromUserCompany string) error {
	title := "New Connection Request"
	body := fmt.Sprintf("%s (%s at %s) wants to connect with you", fromUserName, fromUserRole, fromUserCompany)

	data := map[string]string{
		"type":         "connection_requested",
		"from_user":    fromUserName,
		"from_role":    fromUserRole,
		"from_company": fromUserCompany,
	}

	return s.SendToUser(ctx, toUserID, title, body, data)
}

func (s *PushService) NotifyConnectionCreated(ctx context.Context, userAID, userBID uuid.UUID) error {
	title := "Connection Confirmed"
	body := "You have a new connection!"

	data := map[string]string{
		"type": "connection_created",
	}

	if err := s.SendToUser(ctx, userAID, title, body, data); err != nil {
		log.Printf("[push] failed to notify user_a %s about connection created: %v", userAID, err)
	}

	if err := s.SendToUser(ctx, userBID, title, body, data); err != nil {
		log.Printf("[push] failed to notify user_b %s about connection created: %v", userBID, err)
	}

	return nil
}
