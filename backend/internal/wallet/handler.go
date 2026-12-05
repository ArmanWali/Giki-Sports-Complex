package wallet

import (
	"context"
	"errors"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"giki-sports-backend/internal/authentication"
)

// Handler provides HTTP endpoints for wallet queries and ledger views.
type Handler struct {
	service      *Service
	queryTimeout time.Duration
}

// NewHandler constructs a Handler with the given service and bounded query timeout.
// If queryTimeout is non-positive, defaults to 5 seconds.
func NewHandler(service *Service, queryTimeout time.Duration) *Handler {
	if queryTimeout <= 0 {
		queryTimeout = 5 * time.Second
	}
	return &Handler{
		service:      service,
		queryTimeout: queryTimeout,
	}
}

// RegisterRoutes registers wallet endpoints onto the provided Fiber router.
// Route: GET /wallet/me requires a valid session (RequireAuth).
func (h *Handler) RegisterRoutes(router fiber.Router, requireAuth fiber.Handler) {
	router.Get("/wallet/me", requireAuth, h.GetMyWallet)
}

// RegisterTopUpRoutes mounts cashier cash top-up and JazzCash gateway top-up/webhook endpoints (FR-05, QR-04, QR-12).
func (h *Handler) RegisterTopUpRoutes(
	router fiber.Router,
	requireOrigin fiber.Handler,
	requireAuth fiber.Handler,
	requireCashier fiber.Handler,
) {
	router.Post("/wallet/top-up/initiate", requireOrigin, requireAuth, h.InitiateGatewayTopUp)
	router.Post("/wallet/webhook/jazzcash", h.HandleJazzCashWebhook)
	router.Post("/wallet/top-up/cash", requireOrigin, requireAuth, requireCashier, h.CashierTopUp)
}

// GetMyWallet handles GET /api/wallet/me.
//
// Security & Invariants:
//   - Ownership check: User ID is extracted strictly from the authenticated principal in Fiber locals.
//     Client-supplied query parameters, path variables, or headers (e.g. X-User-ID) are ignored.
//   - No administrative role is required; any authenticated user can read their own personal wallet.
//   - Cache-Control: no-store and Pragma: no-cache are set to prevent intermediate and browser caching.
//   - Bounded execution context protects against hanging queries.
//   - Strictly read-only: does not create a wallet or insert ledger records.
//   - Distinguishes "no wallet exists" (returns 200 with wallet: null, activity: []) from an existing wallet
//     with zero balance (returns 200 with wallet: {status, currency, balancePaisa: "0"}, activity: []).
//   - Monetary amounts are serialized as decimal strings in integer paisa (e.g. "40000", "-5000") to prevent
//     precision loss in JavaScript (which limits exact integers to 2^53 - 1).
//   - Privacy: Counterparty information, system balances, and internal reference IDs are not exposed.
//
// CONCURRENCY SNAPSHOT CAVEAT:
// Balance and recent activity are derived via independent database queries under Read Committed isolation.
// If a financial transfer commits concurrently between the balance calculation and the activity fetch,
// the balance and the activity list may reflect slightly different committed states. Callers requiring
// an atomic point-in-time snapshot must execute both queries within a coordinated read-only transaction.
func (h *Handler) GetMyWallet(c *fiber.Ctx) error {
	c.Set("Cache-Control", "no-store")
	c.Set("Pragma", "no-cache")

	principal, ok := authentication.GetPrincipal(c)
	if !ok || principal == nil || principal.User == nil || principal.User.ID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(ErrorResponse{
			Error: "unauthorized: authentication required",
		})
	}

	userID := principal.User.ID

	ctx, cancel := requestContext(c, h.queryTimeout)
	defer cancel()

	// 1. Query personal wallet balance
	balanceInfo, err := h.service.GetUserWalletBalance(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrWalletNotFound) {
			// No wallet exists yet: return 200 with wallet: null and activity: []
			return c.Status(fiber.StatusOK).JSON(WalletMeResponse{
				Wallet:   nil,
				Activity: make([]WalletActivityDTO, 0),
			})
		}
		if errors.Is(err, context.DeadlineExceeded) {
			log.Printf("[WARN] Wallet balance query for user %s timed out after %s: %v", userID, h.queryTimeout, err)
			return c.Status(fiber.StatusServiceUnavailable).JSON(ErrorResponse{
				Error: "service unavailable: request timed out",
			})
		}
		log.Printf("[ERROR] Wallet balance query for user %s failed: %v", userID, err)
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
			Error: "internal server error",
		})
	}

	// 2. Query personal wallet recent activity (latest 50 entries)
	historyItems, err := h.service.GetUserWalletHistory(ctx, userID)
	if err != nil {
		if errors.Is(err, ErrWalletNotFound) {
			// Edge case: wallet was concurrently removed
			return c.Status(fiber.StatusOK).JSON(WalletMeResponse{
				Wallet:   nil,
				Activity: make([]WalletActivityDTO, 0),
			})
		}
		if errors.Is(err, context.DeadlineExceeded) {
			log.Printf("[WARN] Wallet history query for user %s timed out after %s: %v", userID, h.queryTimeout, err)
			return c.Status(fiber.StatusServiceUnavailable).JSON(ErrorResponse{
				Error: "service unavailable: request timed out",
			})
		}
		log.Printf("[ERROR] Wallet history query for user %s failed: %v", userID, err)
		return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
			Error: "internal server error",
		})
	}

	// 3. Map to DTOs with exact decimal string serialization for paisa amounts
	walletDTO := &WalletSummaryDTO{
		Status:       string(balanceInfo.Status),
		Currency:     balanceInfo.Currency,
		BalancePaisa: strconv.FormatInt(balanceInfo.Balance, 10),
	}

	activityDTOs := make([]WalletActivityDTO, 0, len(historyItems))
	for _, item := range historyItems {
		activityDTOs = append(activityDTOs, WalletActivityDTO{
			EntryID:       item.EntryID.String(),
			TransactionID: item.TransactionID.String(),
			Type:          string(item.Type),
			AmountPaisa:   strconv.FormatInt(item.Amount, 10),
			CreatedAt:     item.CreatedAt.UTC().Format(time.RFC3339),
		})
	}

	return c.Status(fiber.StatusOK).JSON(WalletMeResponse{
		Wallet:   walletDTO,
		Activity: activityDTOs,
	})
}

func requestContext(c *fiber.Ctx, timeout time.Duration) (context.Context, context.CancelFunc) {
	parent := c.UserContext()
	if parent == nil {
		parent = context.Background()
	}
	return context.WithTimeout(parent, timeout)
}

// InitiateGatewayTopUp handles POST /api/wallet/top-up/initiate for authenticated users.
func (h *Handler) InitiateGatewayTopUp(c *fiber.Ctx) error {
	c.Set("Cache-Control", "no-store")
	c.Set("Pragma", "no-cache")

	principal, ok := authentication.GetPrincipal(c)
	if !ok || principal == nil || principal.User == nil || principal.User.ID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(ErrorResponse{
			Error: "unauthorized: authentication required",
		})
	}

	var req GatewayTopUpInitiateRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error: "invalid JSON request payload",
		})
	}

	ctx, cancel := requestContext(c, h.queryTimeout)
	defer cancel()

	res, err := h.service.InitiateGatewayTopUp(ctx, principal.User.ID, req.AmountPKR, req.CallbackURL)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidAmount):
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error: "top-up amountPkr must be a positive integer",
			})
		case errors.Is(err, ErrGatewayNotConfigured):
			return c.Status(fiber.StatusServiceUnavailable).JSON(ErrorResponse{
				Error: "payment gateway is not configured",
			})
		case errors.Is(err, context.DeadlineExceeded):
			return c.Status(fiber.StatusServiceUnavailable).JSON(ErrorResponse{
				Error: "service unavailable: request timed out",
			})
		default:
			log.Printf("[ERROR] Failed to initiate gateway top-up for user %s: %v", principal.User.ID, err)
			return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
				Error: "internal server error",
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(res)
}

// HandleJazzCashWebhook handles POST /api/wallet/webhook/jazzcash.
// Protected by HMAC-SHA256 signature verification via JazzCashAdapter.VerifyWebhook.
func (h *Handler) HandleJazzCashWebhook(c *fiber.Ctx) error {
	c.Set("Cache-Control", "no-store")
	c.Set("Pragma", "no-cache")

	ctx, cancel := requestContext(c, h.queryTimeout)
	defer cancel()

	signature := strings.TrimSpace(c.Get("X-JazzCash-Signature"))
	res, err := h.service.ProcessGatewayWebhook(ctx, c.Body(), signature)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidSignature):
			return c.Status(fiber.StatusUnauthorized).JSON(ErrorResponse{
				Error: "invalid payment gateway signature",
			})
		case errors.Is(err, ErrMalformedPayload),
			errors.Is(err, ErrPaymentRejected),
			errors.Is(err, ErrUnverifiedPayment),
			errors.Is(err, ErrInvalidAmount):
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error: err.Error(),
			})
		case errors.Is(err, ErrTargetUserNotFound):
			return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{
				Error: err.Error(),
			})
		case errors.Is(err, ErrTransactionConflict):
			return c.Status(fiber.StatusConflict).JSON(ErrorResponse{
				Error: err.Error(),
			})
		case errors.Is(err, ErrGatewayNotConfigured), errors.Is(err, context.DeadlineExceeded):
			return c.Status(fiber.StatusServiceUnavailable).JSON(ErrorResponse{
				Error: "payment verification temporarily unavailable",
			})
		default:
			log.Printf("[ERROR] JazzCash webhook processing failed: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
				Error: "internal server error",
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(TopUpResponse{
		TransactionID: res.TransactionID.String(),
		UserID:        res.UserID.String(),
		Type:          res.Type,
		ReferenceID:   res.ReferenceID,
		AmountPaisa:   strconv.FormatInt(res.AmountPaisa, 10),
		AlreadyPosted: res.AlreadyPosted,
		BalancePaisa:  strconv.FormatInt(res.BalancePaisa, 10),
	})
}

// CashierTopUp handles POST /api/wallet/top-up/cash for users holding explicit cashier permission.
func (h *Handler) CashierTopUp(c *fiber.Ctx) error {
	c.Set("Cache-Control", "no-store")
	c.Set("Pragma", "no-cache")

	principal, ok := authentication.GetPrincipal(c)
	if !ok || principal == nil || principal.User == nil || principal.User.ID == uuid.Nil {
		return c.Status(fiber.StatusUnauthorized).JSON(ErrorResponse{
			Error: "unauthorized: authentication required",
		})
	}

	var req CashierTopUpRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error: "invalid JSON request payload",
		})
	}

	var targetUserID uuid.UUID
	if strings.TrimSpace(req.UserID) != "" {
		parsed, err := uuid.Parse(strings.TrimSpace(req.UserID))
		if err != nil || parsed == uuid.Nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error: "invalid userId: must be a valid UUID",
			})
		}
		targetUserID = parsed
	}
	if targetUserID == uuid.Nil && strings.TrimSpace(req.Email) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error: "either userId or email is required",
		})
	}

	amountPaisa, err := strconv.ParseInt(strings.TrimSpace(req.AmountPaisa), 10, 64)
	if err != nil || amountPaisa <= 0 {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error: "amountPaisa must be a positive integer decimal string",
		})
	}

	if strings.TrimSpace(req.ReceiptReference) == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
			Error: "receiptReference is required",
		})
	}

	ctx, cancel := requestContext(c, h.queryTimeout)
	defer cancel()

	res, err := h.service.CashierTopUp(
		ctx,
		principal.User.ID,
		targetUserID,
		req.Email,
		amountPaisa,
		req.ReceiptReference,
		req.Description,
	)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidAmount), errors.Is(err, ErrEmptyReference):
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error: err.Error(),
			})
		case errors.Is(err, ErrTargetUserNotFound):
			return c.Status(fiber.StatusNotFound).JSON(ErrorResponse{
				Error: err.Error(),
			})
		case errors.Is(err, ErrWalletInactive):
			return c.Status(fiber.StatusConflict).JSON(ErrorResponse{
				Error: err.Error(),
			})
		case errors.Is(err, ErrTransactionConflict):
			return c.Status(fiber.StatusConflict).JSON(ErrorResponse{
				Error: err.Error(),
			})
		case errors.Is(err, context.DeadlineExceeded):
			return c.Status(fiber.StatusServiceUnavailable).JSON(ErrorResponse{
				Error: "service unavailable: request timed out",
			})
		default:
			log.Printf("[ERROR] Cashier top-up failed: %v", err)
			return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{
				Error: "internal server error",
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(TopUpResponse{
		TransactionID: res.TransactionID.String(),
		UserID:        res.UserID.String(),
		Type:          res.Type,
		ReferenceID:   res.ReferenceID,
		AmountPaisa:   strconv.FormatInt(res.AmountPaisa, 10),
		AlreadyPosted: res.AlreadyPosted,
		BalancePaisa:  strconv.FormatInt(res.BalancePaisa, 10),
	})
}
