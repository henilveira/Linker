package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/henilveira/linker/pkg/auth"
	"github.com/henilveira/linker/pkg/response"
	"github.com/henilveira/linker/services/notification-service/internal/domain"
	"github.com/henilveira/linker/services/notification-service/internal/service"
)

type DeviceHandler struct {
	pushService *service.PushService
}

func NewDeviceHandler(pushService *service.PushService) *DeviceHandler {
	return &DeviceHandler{pushService: pushService}
}

func (h *DeviceHandler) HandleRegisterToken(c *fiber.Ctx) error {
	userID := auth.GetUserID(c)

	var input domain.RegisterTokenInput
	if err := c.BodyParser(&input); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid request body")
	}

	if input.Token == "" {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "token is required")
	}

	if input.Platform == "" {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "platform is required")
	}

	if err := h.pushService.RegisterToken(c.Context(), userID, input); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}

	return response.Created(c, fiber.Map{
		"message": "push token registered successfully",
	})
}

func (h *DeviceHandler) HandleUnregisterToken(c *fiber.Ctx) error {
	token := c.Params("token")
	if token == "" {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "token is required")
	}

	if err := h.pushService.UnregisterToken(c.Context(), token); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}

	return response.OK(c, fiber.Map{
		"message": "push token unregistered successfully",
	})
}
