package content

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"giki-sports-backend/internal/authentication"
)

// draftErrorRule maps one domain error to an HTTP response. message == "" means
// "return err.Error()" (safe: these are validation messages written for users).
type draftErrorRule struct {
	target  error
	status  int
	message string
}

// draftErrorRules is evaluated in order. IncompleteDraftError also matches
// ErrInvalidInput, so it must stay ahead of the generic 400 rules.
//
// RF-03 (M3): replaces four hand-written copies of this if-chain in CreateDraft,
// GetDraftByID, UpdateDraft and PublishDraft. The typed errors implement Is(),
// so the previous `errors.As(...) || errors.Is(...)` double checks were redundant.
var draftErrorRules = []draftErrorRule{
	{ErrIncompleteDraft, fiber.StatusUnprocessableEntity, ""},
	{ErrDraftNotFound, fiber.StatusNotFound, "draft not found"},
	{ErrNotADraft, fiber.StatusConflict, "content item is not a draft"},
	{ErrInvalidInput, fiber.StatusBadRequest, ""},
	{ErrInvalidKind, fiber.StatusBadRequest, ""},
}

// respondDraftError writes the HTTP response for an error returned by the content
// repository. Unknown errors are logged with the operation and draft ID and
// returned to the client as a generic 500 so internal details never leak.
func respondDraftError(c *fiber.Ctx, err error, operation string, id uuid.UUID, timeout time.Duration) error {
	for _, rule := range draftErrorRules {
		if errors.Is(err, rule.target) {
			msg := rule.message
			if msg == "" {
				msg = err.Error()
			}
			return c.Status(rule.status).JSON(ErrorResponse{Error: msg})
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		log.Printf("[WARN] %s for %s timed out after %s: %v", operation, id, timeout, err)
		return c.Status(fiber.StatusServiceUnavailable).JSON(ErrorResponse{Error: "service unavailable: request timed out"})
	}
	log.Printf("[ERROR] %s failed for %s: %v", operation, id, err)
	return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "internal server error"})
}

// auditFromPrincipal builds the audit actor for a write from the authenticated
// session principal. ok is false when no valid principal is attached.
func auditFromPrincipal(c *fiber.Ctx) (AuditParams, bool) {
	principal, ok := authentication.GetPrincipal(c)
	if !ok || principal == nil || principal.User == nil || principal.User.ID == uuid.Nil {
		return AuditParams{}, false
	}
	return AuditParams{
		ActorID:   principal.User.ID,
		IPAddress: c.IP(),
		UserAgent: c.Get("User-Agent"),
	}, true
}

func respondUnauthorized(c *fiber.Ctx) error {
	return c.Status(fiber.StatusUnauthorized).JSON(ErrorResponse{Error: "unauthorized: authentication required"})
}
