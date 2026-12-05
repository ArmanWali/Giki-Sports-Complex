package event

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"giki-sports-backend/internal/authentication"
)

// Handler exposes HTTP endpoints for campus events and atomic facility blockouts.
type Handler struct {
	service      *Service
	queryTimeout time.Duration
}

// NewHandler constructs an Event Handler.
func NewHandler(service *Service, queryTimeout time.Duration) *Handler {
	return &Handler{
		service:      service,
		queryTimeout: queryTimeout,
	}
}

// RegisterPublicRoutes mounts public read-only event endpoints.
func (h *Handler) RegisterPublicRoutes(router fiber.Router) {
	router.Get("/events", h.ListEvents)
}

// RegisterAdminRoutes mounts administrative event creation and cancellation endpoints.
func (h *Handler) RegisterAdminRoutes(
	router fiber.Router,
	requireOrigin fiber.Handler,
	requireAuth fiber.Handler,
	requireRole fiber.Handler,
) {
	router.Post("/admin/events", requireOrigin, requireAuth, requireRole, h.CreateEvent)
	router.Post("/admin/events/:id/cancel", requireOrigin, requireAuth, requireRole, h.CancelEvent)
}

// ListEvents handles GET /api/events.
func (h *Handler) ListEvents(c *fiber.Ctx) error {
	ctx, cancel := requestContext(c, h.queryTimeout)
	defer cancel()

	events, err := h.service.ListEvents(ctx)
	if err != nil {
		return respondEventError(c, err, "ListEvents")
	}
	return c.Status(fiber.StatusOK).JSON(events)
}

// CreateEvent handles POST /api/admin/events.
func (h *Handler) CreateEvent(c *fiber.Ctx) error {
	c.Set("Cache-Control", "no-store")
	c.Set("Pragma", "no-cache")

	principal, ok := authentication.GetPrincipal(c)
	if !ok || principal == nil || principal.User == nil || principal.User.ID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(ErrorResponse{Error: "unauthorized: authentication required"})
	}

	var req CreateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "invalid JSON request payload"})
	}

	ctx, cancel := requestContext(c, h.queryTimeout)
	defer cancel()

	res, err := h.service.CreateEventWithBlockout(ctx, principal.User.ID, req)
	if err != nil {
		return respondEventError(c, err, "CreateEvent")
	}
	return c.Status(fiber.StatusCreated).JSON(res)
}

// CancelEvent handles POST /api/admin/events/:id/cancel.
func (h *Handler) CancelEvent(c *fiber.Ctx) error {
	c.Set("Cache-Control", "no-store")
	c.Set("Pragma", "no-cache")

	principal, ok := authentication.GetPrincipal(c)
	if !ok || principal == nil || principal.User == nil || principal.User.ID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(ErrorResponse{Error: "unauthorized: authentication required"})
	}

	eventID, err := uuid.Parse(c.Params("id"))
	if err != nil || eventID == uuid.Nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "invalid event ID"})
	}

	var req CancelEventRequest
	if len(c.Body()) > 0 {
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "invalid JSON request payload"})
		}
	}

	ctx, cancel := requestContext(c, h.queryTimeout)
	defer cancel()

	res, err := h.service.CancelEvent(ctx, eventID, principal.User.ID, req)
	if err != nil {
		return respondEventError(c, err, "CancelEvent")
	}
	return c.Status(fiber.StatusOK).JSON(res)
}

func requestContext(c *fiber.Ctx, timeout time.Duration) (context.Context, context.CancelFunc) {
	parent := c.UserContext()
	if parent == nil {
		parent = context.Background()
	}
	return context.WithTimeout(parent, timeout)
}

type eventErrorRule struct {
	target error
	status int
}

var eventErrorRules = []eventErrorRule{
	{target: ErrInvalidInput, status: fiber.StatusBadRequest},
	{target: ErrInvalidTimeRange, status: fiber.StatusBadRequest},
	{target: ErrFacilityNotFound, status: fiber.StatusNotFound},
	{target: ErrEventNotFound, status: fiber.StatusNotFound},
	{target: ErrBlockoutConflict, status: fiber.StatusConflict},
	{target: ErrCheckedInBookingConflict, status: fiber.StatusConflict},
	{target: ErrEventAlreadyCancelled, status: fiber.StatusConflict},
}

func respondEventError(c *fiber.Ctx, err error, op string) error {
	for _, rule := range eventErrorRules {
		if errors.Is(err, rule.target) {
			return c.Status(rule.status).JSON(ErrorResponse{Error: err.Error()})
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return c.Status(fiber.StatusServiceUnavailable).JSON(ErrorResponse{Error: "service unavailable: request timed out"})
	}
	log.Printf("[ERROR] %s failed: %v", op, err)
	return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "internal server error"})
}
