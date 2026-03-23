package handler

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"github.com/henilveira/linker/pkg/auth"
	"github.com/henilveira/linker/pkg/response"
	"github.com/henilveira/linker/services/event-service/internal/domain"
	"github.com/henilveira/linker/services/event-service/internal/service"
)

type EventHandler struct {
	service *service.EventService
}

func NewEventHandler(svc *service.EventService) *EventHandler {
	return &EventHandler{service: svc}
}

type createEventRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Location    string `json:"location"`
	City        string `json:"city"`
	State       string `json:"state"`
	StartsAt    string `json:"starts_at"`
	EndsAt      string `json:"ends_at"`
}

func (h *EventHandler) HandleCreateEvent(c *fiber.Ctx) error {
	var req createEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid request body")
	}

	organizerID := auth.GetUserID(c)
	if organizerID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user not authenticated")
	}

	startsAt, err := time.Parse(time.RFC3339, req.StartsAt)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid starts_at format, use RFC3339")
	}

	endsAt, err := time.Parse(time.RFC3339, req.EndsAt)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid ends_at format, use RFC3339")
	}

	input := domain.CreateEventInput{
		Name:        req.Name,
		Description: req.Description,
		Location:    req.Location,
		City:        req.City,
		State:       req.State,
		StartsAt:    startsAt,
		EndsAt:      endsAt,
		OrganizerID: organizerID,
	}

	event, err := h.service.CreateEvent(c.Context(), input)
	if err != nil {
		if strings.Contains(err.Error(), "required") {
			return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", err.Error())
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "failed to create event")
	}

	return response.Created(c, event)
}

func (h *EventHandler) HandleGetEvent(c *fiber.Ctx) error {
	idStr := c.Params("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid event ID")
	}

	event, err := h.service.GetByID(c.Context(), id)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "event not found")
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "failed to get event")
	}

	return response.OK(c, event)
}

func (h *EventHandler) HandleListEvents(c *fiber.Ctx) error {
	status := c.Query("status")
	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}

	offset := (page - 1) * perPage

	events, total, err := h.service.List(c.Context(), status, perPage, offset)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "failed to list events")
	}

	return response.Paginated(c, events, page, perPage, total)
}

func (h *EventHandler) HandleJoinEvent(c *fiber.Ctx) error {
	idStr := c.Params("id")
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid event ID")
	}

	userID := auth.GetUserID(c)
	if userID == uuid.Nil {
		return response.Error(c, fiber.StatusUnauthorized, "UNAUTHORIZED", "user not authenticated")
	}

	if err := h.service.JoinEvent(c.Context(), eventID, userID); err != nil {
		if strings.Contains(err.Error(), "not found") {
			return response.Error(c, fiber.StatusNotFound, "NOT_FOUND", "event not found")
		}
		if strings.Contains(err.Error(), "ended") {
			return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", err.Error())
		}
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "failed to join event")
	}

	return response.OK(c, fiber.Map{"message": "successfully joined event"})
}

func (h *EventHandler) HandleGetParticipants(c *fiber.Ctx) error {
	idStr := c.Params("id")
	eventID, err := uuid.Parse(idStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid event ID")
	}

	page, _ := strconv.Atoi(c.Query("page", "1"))
	perPage, _ := strconv.Atoi(c.Query("per_page", "20"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}

	offset := (page - 1) * perPage

	participants, total, err := h.service.GetParticipants(c.Context(), eventID, perPage, offset)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "failed to get participants")
	}

	return response.Paginated(c, participants, page, perPage, total)
}

func (h *EventHandler) HandleListUserEvents(c *fiber.Ctx) error {
	userIDStr := c.Params("userId")
	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "BAD_REQUEST", "invalid user ID")
	}

	status := c.Query("status")

	events, err := h.service.ListByUser(c.Context(), userID, status)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "INTERNAL_ERROR", "failed to list user events")
	}

	return response.OK(c, events)
}
