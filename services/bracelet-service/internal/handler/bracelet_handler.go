package handler

import (
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/henilveira/linker/pkg/auth"
	"github.com/henilveira/linker/pkg/response"
	"github.com/henilveira/linker/services/bracelet-service/internal/domain"
	"github.com/henilveira/linker/services/bracelet-service/internal/service"
)

type BraceletHandler struct {
	svc *service.BraceletService
}

func NewBraceletHandler(svc *service.BraceletService) *BraceletHandler {
	return &BraceletHandler{svc: svc}
}

func (h *BraceletHandler) HandleLinkBracelet(c *fiber.Ctx) error {
	userID := auth.GetUserID(c)
	if userID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "invalid user")
	}

	var input domain.LinkBraceletInput
	if err := c.BodyParser(&input); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid request body")
	}

	bracelet, err := h.svc.LinkBracelet(c.Context(), userID, input)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "LINK_FAILED", err.Error())
	}

	return response.OK(c, bracelet)
}

func (h *BraceletHandler) HandleUnlinkBracelet(c *fiber.Ctx) error {
	idParam := c.Params("id")
	braceletID, err := uuid.Parse(idParam)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid bracelet id")
	}

	if err := h.svc.UnlinkBracelet(c.Context(), braceletID); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "UNLINK_FAILED", err.Error())
	}

	return response.OK(c, fiber.Map{"message": "bracelet unlinked successfully"})
}

func (h *BraceletHandler) HandleNFCScan(c *fiber.Ctx) error {
	scannerUserID := auth.GetUserID(c)
	if scannerUserID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "invalid user")
	}

	var input domain.NFCScanInput
	if err := c.BodyParser(&input); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid request body")
	}

	if err := h.svc.ProcessNFCScan(c.Context(), scannerUserID, input); err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "SCAN_FAILED", err.Error())
	}

	return c.Status(fiber.StatusAccepted).JSON(response.Response{
		Success: true,
		Data:    fiber.Map{"message": "NFC scan processed, connection request sent"},
	})
}

func (h *BraceletHandler) HandleCreateBracelet(c *fiber.Ctx) error {
	var input domain.CreateBraceletInput
	if err := c.BodyParser(&input); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid request body")
	}

	bracelet, err := h.svc.CreateBracelet(c.Context(), input.NFCUID, input.OTPCode, input.EventID)
	if err != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "CREATE_FAILED", err.Error())
	}

	return response.Created(c, bracelet)
}
