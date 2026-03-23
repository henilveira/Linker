package handler

import (
	"github.com/gofiber/fiber/v2"

	"github.com/henilveira/linker/pkg/auth"
	"github.com/henilveira/linker/pkg/config"
	"github.com/henilveira/linker/pkg/response"
	"github.com/henilveira/linker/services/user-service/internal/service"
)

type AuthHandler struct {
	svc    *service.UserService
	jwtCfg config.JWTConfig
}

func NewAuthHandler(svc *service.UserService, jwtCfg config.JWTConfig) *AuthHandler {
	return &AuthHandler{
		svc:    svc,
		jwtCfg: jwtCfg,
	}
}

type OAuthLoginRequest struct {
	ProviderToken string `json:"provider_token"`
	Name          string `json:"name"`
	Email         string `json:"email"`
}

type OAuthLoginResponse struct {
	AccessToken  string      `json:"access_token"`
	RefreshToken string      `json:"refresh_token"`
	User         interface{} `json:"user"`
}

func (h *AuthHandler) HandleOAuthLogin(c *fiber.Ctx) error {
	provider := c.Params("provider")
	if provider == "" {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_PROVIDER", "provider is required")
	}

	supportedProviders := map[string]bool{
		"google":   true,
		"github":   true,
		"linkedin": true,
	}
	if !supportedProviders[provider] {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_PROVIDER", "unsupported OAuth provider")
	}

	var req OAuthLoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "failed to parse request body")
	}

	if req.Email == "" {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "email is required")
	}
	if req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "name is required")
	}
	if req.ProviderToken == "" {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "provider_token is required")
	}

	// TODO: In production, validate the provider_token with the actual OAuth provider
	// to verify the identity and extract real user info. For MVP, we trust client-provided data.
	providerID := req.Email // Use email as provider ID for MVP

	result, err := h.svc.LoginOrRegister(c.Context(), provider, providerID, req.Email, req.Name)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "AUTH_ERROR", "authentication failed: "+err.Error())
	}

	return response.OK(c, OAuthLoginResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		User:         result.User,
	})
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type RefreshResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (h *AuthHandler) HandleRefresh(c *fiber.Ctx) error {
	var req RefreshRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "failed to parse request body")
	}

	if req.RefreshToken == "" {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "refresh_token is required")
	}

	claims, err := auth.ValidateToken(req.RefreshToken, h.jwtCfg.Secret)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "INVALID_TOKEN", "invalid or expired refresh token")
	}

	if claims.TokenType != auth.TokenTypeRefresh {
		return response.Error(c, fiber.StatusUnauthorized, "INVALID_TOKEN", "token is not a refresh token")
	}

	accessToken, refreshToken, err := auth.GenerateTokenPair(claims.UserID, claims.Email, claims.Role, h.jwtCfg)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "TOKEN_ERROR", "failed to generate new tokens")
	}

	return response.OK(c, RefreshResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	})
}
