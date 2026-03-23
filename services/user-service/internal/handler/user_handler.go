package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/henilveira/linker/pkg/auth"
	"github.com/henilveira/linker/pkg/response"
	"github.com/henilveira/linker/services/user-service/internal/domain"
	"github.com/henilveira/linker/services/user-service/internal/service"
)

type UserHandler struct {
	svc *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

type CreateUserRequest struct {
	Name       string `json:"name"`
	Email      string `json:"email"`
	Company    string `json:"company,omitempty"`
	Role       string `json:"role,omitempty"`
	Provider   string `json:"provider"`
	ProviderID string `json:"provider_id"`
}

func (h *UserHandler) HandleCreateUser(c *fiber.Ctx) error {
	var req CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "failed to parse request body")
	}

	if req.Name == "" {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "name is required")
	}
	if req.Email == "" {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "email is required")
	}
	if req.Provider == "" {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "provider is required")
	}
	if req.ProviderID == "" {
		return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "provider_id is required")
	}

	input := domain.CreateUserInput{
		Name:       req.Name,
		Email:      req.Email,
		Company:    req.Company,
		Role:       req.Role,
		Provider:   req.Provider,
		ProviderID: req.ProviderID,
	}

	user, err := h.svc.Register(c.Context(), input)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "CREATE_ERROR", "failed to create user: "+err.Error())
	}

	return response.Created(c, user)
}

func (h *UserHandler) HandleGetUser(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user ID format")
	}

	user, err := h.svc.GetByID(c.Context(), id)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "user not found")
	}

	return response.OK(c, user)
}

type UpdateUserRequest struct {
	Name    *string `json:"name,omitempty"`
	Company *string `json:"company,omitempty"`
	Role    *string `json:"role,omitempty"`
}

func (h *UserHandler) HandleUpdateUser(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user ID format")
	}

	currentUserID := auth.GetUserID(c)
	if currentUserID != id {
		return response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "you can only update your own profile")
	}

	var req UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "failed to parse request body")
	}

	input := domain.UpdateUserInput{
		Name:    req.Name,
		Company: req.Company,
		Role:    req.Role,
	}

	user, err := h.svc.Update(c.Context(), id, input)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "UPDATE_ERROR", "failed to update user: "+err.Error())
	}

	return response.OK(c, user)
}

func (h *UserHandler) HandleGetMe(c *fiber.Ctx) error {
	userID := auth.GetUserID(c)
	if userID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "could not identify current user")
	}

	user, err := h.svc.GetByID(c.Context(), userID)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "user not found")
	}

	return response.OK(c, user)
}

func (h *UserHandler) HandleGetSocialLinks(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user ID format")
	}

	links, err := h.svc.GetSocialLinks(c.Context(), id)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "FETCH_ERROR", "failed to get social links: "+err.Error())
	}

	return response.OK(c, links)
}

type SetSocialLinksRequest struct {
	Links []SocialLinkInput `json:"links"`
}

type SocialLinkInput struct {
	Platform string `json:"platform"`
	Value    string `json:"value"`
	Visible  bool   `json:"visible"`
}

func (h *UserHandler) HandleSetSocialLinks(c *fiber.Ctx) error {
	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_ID", "invalid user ID format")
	}

	currentUserID := auth.GetUserID(c)
	if currentUserID != id {
		return response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "you can only update your own social links")
	}

	var req SetSocialLinksRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_BODY", "failed to parse request body")
	}

	links := make([]domain.SocialLink, len(req.Links))
	for i, l := range req.Links {
		if l.Platform == "" {
			return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "platform is required for each social link")
		}
		if l.Value == "" {
			return response.Error(c, fiber.StatusBadRequest, "VALIDATION_ERROR", "value is required for each social link")
		}
		links[i] = domain.SocialLink{
			UserID:   id,
			Platform: l.Platform,
			Value:    l.Value,
			Visible:  l.Visible,
		}
	}

	if err := h.svc.SetSocialLinks(c.Context(), id, links); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "UPDATE_ERROR", "failed to set social links: "+err.Error())
	}

	updatedLinks, err := h.svc.GetSocialLinks(c.Context(), id)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "FETCH_ERROR", "failed to get updated social links: "+err.Error())
	}

	return response.OK(c, updatedLinks)
}
