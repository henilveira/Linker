package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/henilveira/linker/pkg/cache"
	"github.com/henilveira/linker/pkg/kafka"
	"github.com/henilveira/linker/services/bracelet-service/internal/domain"
)

const braceletCacheTTL = 24 * time.Hour

type BraceletService struct {
	repo     domain.BraceletRepository
	producer *kafka.Producer
	cache    *redis.Client
}

func NewBraceletService(repo domain.BraceletRepository, producer *kafka.Producer, redisClient *redis.Client) *BraceletService {
	return &BraceletService{
		repo:     repo,
		producer: producer,
		cache:    redisClient,
	}
}

func braceletCacheKey(nfcUID string) string {
	return fmt.Sprintf("bracelet:%s", nfcUID)
}

func (s *BraceletService) LinkBracelet(ctx context.Context, userID uuid.UUID, input domain.LinkBraceletInput) (*domain.Bracelet, error) {
	if input.OTPCode == "" {
		return nil, fmt.Errorf("otp_code is required")
	}
	if input.EventID == uuid.Nil {
		return nil, fmt.Errorf("event_id is required")
	}

	bracelet, err := s.repo.GetByOTP(ctx, input.OTPCode, input.EventID)
	if err != nil {
		return nil, fmt.Errorf("failed to find available bracelet: %w", err)
	}

	if bracelet.Status != "available" {
		return nil, fmt.Errorf("bracelet is not available for linking")
	}

	if err := s.repo.Link(ctx, bracelet.ID, userID, input.EventID); err != nil {
		return nil, fmt.Errorf("failed to link bracelet: %w", err)
	}

	// Cache bracelet:nfc_uid -> user_id in Redis
	if err := cache.Set(ctx, s.cache, braceletCacheKey(bracelet.NFCUID), userID.String(), braceletCacheTTL); err != nil {
		log.Printf("[bracelet-service] failed to cache bracelet mapping: %v", err)
	}

	// Refresh bracelet data after linking
	linked, err := s.repo.GetByID(ctx, bracelet.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get linked bracelet: %w", err)
	}

	// Publish BraceletLinked event
	if s.producer != nil {
		now := time.Now().UTC()
		evt, err := kafka.NewEvent(kafka.TopicBraceletLinked, "bracelet-service", map[string]interface{}{
			"bracelet_id": bracelet.ID.String(),
			"user_id":     userID.String(),
			"nfc_tag":     bracelet.NFCUID,
			"event_id":    input.EventID.String(),
			"linked_at":   now,
		})
		if err != nil {
			log.Printf("[bracelet-service] failed to create BraceletLinked event: %v", err)
		} else {
			if pubErr := s.producer.Publish(ctx, kafka.TopicBraceletLinked, bracelet.ID.String(), evt); pubErr != nil {
				log.Printf("[bracelet-service] failed to publish BraceletLinked: %v", pubErr)
			}
		}
	}

	return linked, nil
}

func (s *BraceletService) UnlinkBracelet(ctx context.Context, braceletID uuid.UUID) error {
	bracelet, err := s.repo.GetByID(ctx, braceletID)
	if err != nil {
		return fmt.Errorf("failed to find bracelet: %w", err)
	}

	var previousUserID uuid.UUID
	if bracelet.UserID != nil {
		previousUserID = *bracelet.UserID
	}

	if err := s.repo.Unlink(ctx, braceletID); err != nil {
		return fmt.Errorf("failed to unlink bracelet: %w", err)
	}

	// Delete from Redis cache
	if err := cache.Delete(ctx, s.cache, braceletCacheKey(bracelet.NFCUID)); err != nil {
		log.Printf("[bracelet-service] failed to delete bracelet cache: %v", err)
	}

	// Publish BraceletUnlinked event
	if s.producer != nil {
		now := time.Now().UTC()
		evt, err := kafka.NewEvent(kafka.TopicBraceletUnlinked, "bracelet-service", map[string]interface{}{
			"bracelet_id": braceletID.String(),
			"user_id":     previousUserID.String(),
			"nfc_tag":     bracelet.NFCUID,
			"unlinked_at": now,
		})
		if err != nil {
			log.Printf("[bracelet-service] failed to create BraceletUnlinked event: %v", err)
		} else {
			if pubErr := s.producer.Publish(ctx, kafka.TopicBraceletUnlinked, braceletID.String(), evt); pubErr != nil {
				log.Printf("[bracelet-service] failed to publish BraceletUnlinked: %v", pubErr)
			}
		}
	}

	return nil
}

func (s *BraceletService) ResolveBraceletOwner(ctx context.Context, nfcUID string) (*uuid.UUID, error) {
	// Check Redis cache first
	cached, err := cache.Get[string](ctx, s.cache, braceletCacheKey(nfcUID))
	if err != nil {
		log.Printf("[bracelet-service] cache lookup failed for %s: %v", nfcUID, err)
	}
	if cached != nil {
		uid, err := uuid.Parse(*cached)
		if err == nil {
			return &uid, nil
		}
		log.Printf("[bracelet-service] failed to parse cached user_id: %v", err)
	}

	// Fallback to DB
	bracelet, err := s.repo.GetByNFCUID(ctx, nfcUID)
	if err != nil {
		return nil, fmt.Errorf("failed to find bracelet: %w", err)
	}

	if bracelet.UserID == nil {
		return nil, nil
	}

	// Re-populate cache
	if err := cache.Set(ctx, s.cache, braceletCacheKey(nfcUID), bracelet.UserID.String(), braceletCacheTTL); err != nil {
		log.Printf("[bracelet-service] failed to re-cache bracelet mapping: %v", err)
	}

	return bracelet.UserID, nil
}

func (s *BraceletService) ProcessNFCScan(ctx context.Context, scannerUserID uuid.UUID, input domain.NFCScanInput) error {
	if input.ScannedBraceletID == "" {
		return fmt.Errorf("scanned_bracelet_id is required")
	}

	// Resolve the bracelet owner
	ownerID, err := s.ResolveBraceletOwner(ctx, input.ScannedBraceletID)
	if err != nil {
		return fmt.Errorf("failed to resolve bracelet owner: %w", err)
	}
	if ownerID == nil {
		return fmt.Errorf("scanned bracelet has no linked user")
	}

	if *ownerID == scannerUserID {
		return fmt.Errorf("cannot scan your own bracelet")
	}

	// Get bracelet to retrieve event_id
	bracelet, err := s.repo.GetByNFCUID(ctx, input.ScannedBraceletID)
	if err != nil {
		return fmt.Errorf("failed to get bracelet details: %w", err)
	}

	// Publish ConnectionRequested event
	if s.producer != nil {
		requestID := uuid.New()
		var eventIDStr string
		if bracelet.EventID != nil {
			eventIDStr = bracelet.EventID.String()
		}

		evt, err := kafka.NewEvent(kafka.TopicConnectionRequested, "bracelet-service", map[string]interface{}{
			"request_id":   requestID.String(),
			"from_user_id": scannerUserID.String(),
			"to_user_id":   ownerID.String(),
			"event_id":     eventIDStr,
			"shared_links": input.SelectedLinks,
			"method":       "nfc",
		})
		if err != nil {
			return fmt.Errorf("failed to create ConnectionRequested event: %w", err)
		}

		if pubErr := s.producer.Publish(ctx, kafka.TopicConnectionRequested, requestID.String(), evt); pubErr != nil {
			return fmt.Errorf("failed to publish ConnectionRequested: %w", pubErr)
		}
	}

	return nil
}

func (s *BraceletService) CreateBracelet(ctx context.Context, nfcUID, otpCode string, eventID uuid.UUID) (*domain.Bracelet, error) {
	if nfcUID == "" {
		return nil, fmt.Errorf("nfc_uid is required")
	}
	if otpCode == "" {
		return nil, fmt.Errorf("otp_code is required")
	}
	if eventID == uuid.Nil {
		return nil, fmt.Errorf("event_id is required")
	}

	bracelet, err := s.repo.Create(ctx, nfcUID, otpCode, eventID)
	if err != nil {
		return nil, fmt.Errorf("failed to create bracelet: %w", err)
	}

	return bracelet, nil
}
