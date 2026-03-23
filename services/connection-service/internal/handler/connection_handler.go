package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/henilveira/linker/pkg/auth"
	"github.com/henilveira/linker/pkg/response"
	"github.com/henilveira/linker/services/connection-service/internal/service"
)

type ConnectionHandler struct {
	svc *service.ConnectionService
}

func NewConnectionHandler(svc *service.ConnectionService) *ConnectionHandler {
	return &ConnectionHandler{svc: svc}
}

func (h *ConnectionHandler) HandleListConnections(c *fiber.Ctx) error {
	userID := auth.GetUserID(c)
	if userID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "invalid user identity")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	connections, total, err := h.svc.ListConnections(c.Context(), userID, page, perPage)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}

	return response.Paginated(c, connections, page, perPage, total)
}

func (h *ConnectionHandler) HandleGetConnection(c *fiber.Ctx) error {
	userID := auth.GetUserID(c)
	if userID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "invalid user identity")
	}

	idParam := c.Params("id")
	id, err := uuid.Parse(idParam)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_ID", "invalid connection ID format")
	}

	conn, err := h.svc.GetConnection(c.Context(), id)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", err.Error())
	}

	// Verify the requesting user is part of this connection
	if conn.UserA != userID && conn.UserB != userID {
		return response.Error(c, fiber.StatusForbidden, "FORBIDDEN", "you are not part of this connection")
	}

	return response.OK(c, conn)
}

func (h *ConnectionHandler) HandleAcceptRequest(c *fiber.Ctx) error {
	userID := auth.GetUserID(c)
	if userID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "invalid user identity")
	}

	idParam := c.Params("id")
	requestID, err := uuid.Parse(idParam)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_ID", "invalid request ID format")
	}

	conn, err := h.svc.AcceptRequest(c.Context(), requestID)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "ACCEPT_FAILED", err.Error())
	}

	return response.OK(c, conn)
}

func (h *ConnectionHandler) HandleRejectRequest(c *fiber.Ctx) error {
	userID := auth.GetUserID(c)
	if userID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "invalid user identity")
	}

	idParam := c.Params("id")
	requestID, err := uuid.Parse(idParam)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "INVALID_ID", "invalid request ID format")
	}

	if err := h.svc.RejectRequest(c.Context(), requestID); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "REJECT_FAILED", err.Error())
	}

	return response.OK(c, fiber.Map{"message": "connection request rejected"})
}

func (h *ConnectionHandler) HandleGetPendingRequests(c *fiber.Ctx) error {
	userID := auth.GetUserID(c)
	if userID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "invalid user identity")
	}

	requests, err := h.svc.GetPendingRequests(c.Context(), userID)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", err.Error())
	}

	return response.OK(c, requests)
}
