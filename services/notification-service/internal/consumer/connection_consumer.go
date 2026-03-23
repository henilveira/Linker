package consumer

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/henilveira/linker/pkg/domain"
	"github.com/henilveira/linker/pkg/kafka"
	"github.com/henilveira/linker/services/notification-service/internal/service"
)

type ConnectionConsumer struct {
	pushService *service.PushService
}

func NewConnectionConsumer(pushService *service.PushService) *ConnectionConsumer {
	return &ConnectionConsumer{pushService: pushService}
}

func (cc *ConnectionConsumer) HandleConnectionRequested(ctx context.Context, event kafka.Event) error {
	var data domain.ConnectionRequestedData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return fmt.Errorf("failed to unmarshal ConnectionRequestedData: %w", err)
	}

	log.Printf("[consumer] processing connection.requested event %s: requester=%s target=%s",
		event.ID, data.RequesterID, data.TargetID)

	// Use requester ID as a placeholder name since the event doesn't carry profile data.
	// In a production system, you would enrich this by querying the user service.
	fromUserName := data.RequesterID.String()
	fromUserRole := "Member"
	fromUserCompany := "Linker"

	if err := cc.pushService.NotifyConnectionRequested(ctx, data.TargetID, fromUserName, fromUserRole, fromUserCompany); err != nil {
		return fmt.Errorf("failed to notify connection requested: %w", err)
	}

	log.Printf("[consumer] connection.requested event %s processed successfully", event.ID)
	return nil
}

func (cc *ConnectionConsumer) HandleConnectionCreated(ctx context.Context, event kafka.Event) error {
	var data domain.ConnectionCreatedData
	if err := json.Unmarshal(event.Data, &data); err != nil {
		return fmt.Errorf("failed to unmarshal ConnectionCreatedData: %w", err)
	}

	log.Printf("[consumer] processing connection.created event %s: user_a=%s user_b=%s",
		event.ID, data.UserAID, data.UserBID)

	if err := cc.pushService.NotifyConnectionCreated(ctx, data.UserAID, data.UserBID); err != nil {
		return fmt.Errorf("failed to notify connection created: %w", err)
	}

	log.Printf("[consumer] connection.created event %s processed successfully", event.ID)
	return nil
}
