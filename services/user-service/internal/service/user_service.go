package service

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"

	"github.com/henilveira/linker/pkg/auth"
	"github.com/henilveira/linker/pkg/cache"
	"github.com/henilveira/linker/pkg/config"
	"github.com/henilveira/linker/services/user-service/internal/domain"
	"github.com/henilveira/linker/services/user-service/internal/event"
)

const userCacheTTL = 5 * time.Minute

type UserService struct {
	repo      domain.UserRepository
	publisher *event.Publisher
	cache     *redis.Client
	jwtCfg    config.JWTConfig
}

func NewUserService(
	repo domain.UserRepository,
	publisher *event.Publisher,
	cacheClient *redis.Client,
	jwtCfg config.JWTConfig,
) *UserService {
	return &UserService{
		repo:      repo,
		publisher: publisher,
		cache:     cacheClient,
		jwtCfg:    jwtCfg,
	}
}

func (s *UserService) Register(ctx context.Context, input domain.CreateUserInput) (*domain.User, error) {
	user, err := s.repo.Create(ctx, input)
	if err != nil {
		return nil, fmt.Errorf("failed to register user: %w", err)
	}

	if err := s.publisher.PublishUserRegistered(ctx, user); err != nil {
		log.Printf("WARNING: failed to publish user registered event for user %s: %v", user.ID, err)
	}

	cacheKey := fmt.Sprintf("user:%s", user.ID.String())
	if err := cache.Delete(ctx, s.cache, cacheKey); err != nil {
		log.Printf("WARNING: failed to invalidate cache for user %s: %v", user.ID, err)
	}

	return user, nil
}

func (s *UserService) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	cacheKey := fmt.Sprintf("user:%s", id.String())

	cached, err := cache.Get[domain.User](ctx, s.cache, cacheKey)
	if err != nil {
		log.Printf("WARNING: failed to get user from cache: %v", err)
	}
	if cached != nil {
		return cached, nil
	}

	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if err := cache.Set(ctx, s.cache, cacheKey, user, userCacheTTL); err != nil {
		log.Printf("WARNING: failed to cache user %s: %v", id, err)
	}

	return user, nil
}

func (s *UserService) Update(ctx context.Context, id uuid.UUID, input domain.UpdateUserInput) (*domain.User, error) {
	user, err := s.repo.Update(ctx, id, input)
	if err != nil {
		return nil, fmt.Errorf("failed to update user: %w", err)
	}

	var changedFields []string
	if input.Name != nil {
		changedFields = append(changedFields, "name")
	}
	if input.Company != nil {
		changedFields = append(changedFields, "company")
	}
	if input.Role != nil {
		changedFields = append(changedFields, "role")
	}

	if len(changedFields) > 0 {
		if err := s.publisher.PublishUserUpdated(ctx, id, changedFields); err != nil {
			log.Printf("WARNING: failed to publish user updated event for user %s: %v", id, err)
		}
	}

	cacheKey := fmt.Sprintf("user:%s", id.String())
	if err := cache.Delete(ctx, s.cache, cacheKey); err != nil {
		log.Printf("WARNING: failed to invalidate cache for user %s: %v", id, err)
	}

	return user, nil
}

type LoginResult struct {
	User         *domain.User `json:"user"`
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
}

func (s *UserService) LoginOrRegister(ctx context.Context, provider, providerID, email, name string) (*LoginResult, error) {
	user, err := s.repo.GetByProviderID(ctx, provider, providerID)
	if err != nil {
		return nil, fmt.Errorf("failed to lookup user by provider: %w", err)
	}

	if user == nil {
		input := domain.CreateUserInput{
			Name:       name,
			Email:      email,
			Provider:   provider,
			ProviderID: providerID,
		}
		user, err = s.Register(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("failed to register new user: %w", err)
		}
	}

	accessToken, refreshToken, err := auth.GenerateTokenPair(user.ID, user.Email, user.Role, s.jwtCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token pair: %w", err)
	}

	return &LoginResult{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}, nil
}

func (s *UserService) GetSocialLinks(ctx context.Context, userID uuid.UUID) ([]domain.SocialLink, error) {
	return s.repo.GetSocialLinks(ctx, userID)
}

func (s *UserService) SetSocialLinks(ctx context.Context, userID uuid.UUID, links []domain.SocialLink) error {
	return s.repo.SetSocialLinks(ctx, userID, links)
}
