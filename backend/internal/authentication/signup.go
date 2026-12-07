package authentication

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"mime"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/gofiber/fiber/v2"

	"giki-sports-backend/internal/auth"
	"giki-sports-backend/internal/session"
	"giki-sports-backend/internal/user"
)

// Self-service sign-up limits.
const (
	MinSignupPasswordLength = 8
	MaxDisplayNameLength    = 100 // matches users.display_name VARCHAR(100)
	MaxEmailLength          = 255 // matches users.email VARCHAR(255)

	// AllowedSignupDomain is the only email domain accepted for self-service sign-up.
	AllowedSignupDomain = "giki.edu.pk"
)

var (
	// ErrEmailTaken indicates that the requested email already belongs to an account.
	ErrEmailTaken = errors.New("authentication: email already registered")

	// ErrInvalidSignup wraps a field-level validation failure for sign-up input.
	ErrInvalidSignup = errors.New("authentication: invalid sign-up input")
)

// SignupRequest is the public JSON payload for POST /api/auth/signup.
// Role is deliberately absent: self-service accounts are always students.
type SignupRequest struct {
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	Password    string `json:"password"`
}

// UserCreator is the consumer-owned persistence operation needed for sign-up.
type UserCreator interface {
	CreateWithRole(ctx context.Context, email, displayName, passwordHash string, role user.Role) (*user.User, error)
}

// Registrar creates a new account and signs it in.
type Registrar interface {
	Signup(ctx context.Context, req SignupRequest) (*LoginResult, error)
}

// SignupService registers student accounts and issues their first session.
type SignupService struct {
	users    UserCreator
	sessions SessionStore
	hashFn   func(password string) (string, error)
	tokenGen func() (string, string, error)
}

// NewSignupService constructs a SignupService using production hashing and token generation.
func NewSignupService(users UserCreator, sessions SessionStore) *SignupService {
	return &SignupService{
		users:    users,
		sessions: sessions,
		hashFn:   auth.Hash,
		tokenGen: auth.GenerateSessionToken,
	}
}

// ValidateSignup checks sign-up input and returns it normalized (trimmed name, normalized email).
// The password is never trimmed.
func ValidateSignup(req SignupRequest) (SignupRequest, error) {
	name := strings.TrimSpace(req.DisplayName)
	if name == "" {
		return req, fmt.Errorf("%w: full name is required", ErrInvalidSignup)
	}
	if utf8.RuneCountInString(name) > MaxDisplayNameLength {
		return req, fmt.Errorf("%w: full name must be at most %d characters", ErrInvalidSignup, MaxDisplayNameLength)
	}

	email := user.NormalizeEmail(req.Email)
	if email == "" {
		return req, fmt.Errorf("%w: email address is required", ErrInvalidSignup)
	}
	if len(email) > MaxEmailLength {
		return req, fmt.Errorf("%w: email address is too long", ErrInvalidSignup)
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email || !strings.Contains(email[strings.LastIndex(email, "@"):], ".") {
		return req, fmt.Errorf("%w: email address is not valid", ErrInvalidSignup)
	}
	if !strings.HasSuffix(email, "@"+AllowedSignupDomain) {
		return req, fmt.Errorf("%w: sign up requires a GIKI email address (@%s)", ErrInvalidSignup, AllowedSignupDomain)
	}

	if len(req.Password) < MinSignupPasswordLength {
		return req, fmt.Errorf("%w: password must be at least %d characters", ErrInvalidSignup, MinSignupPasswordLength)
	}
	if len(req.Password) > auth.MaxPasswordLength {
		return req, fmt.Errorf("%w: password must be at most %d bytes", ErrInvalidSignup, auth.MaxPasswordLength)
	}

	return SignupRequest{DisplayName: name, Email: email, Password: req.Password}, nil
}

// Signup validates input, creates an active student account, and opens a session for it.
func (s *SignupService) Signup(ctx context.Context, req SignupRequest) (*LoginResult, error) {
	clean, err := ValidateSignup(req)
	if err != nil {
		return nil, err
	}

	hash, err := s.hashFn(clean.Password)
	if err != nil {
		return nil, fmt.Errorf("authentication: password hashing failed: %w", err)
	}

	u, err := s.users.CreateWithRole(ctx, clean.Email, clean.DisplayName, hash, user.RoleStudent)
	if err != nil {
		if errors.Is(err, user.ErrEmailTaken) {
			return nil, ErrEmailTaken
		}
		return nil, fmt.Errorf("authentication: account creation failed: %w", err)
	}

	rawToken, tokenHash, err := s.tokenGen()
	if err != nil {
		return nil, fmt.Errorf("authentication: token generation failed: %w", err)
	}

	sess, err := s.sessions.Create(ctx, u.ID, tokenHash)
	if err != nil {
		if errors.Is(err, session.ErrUserNotFoundOrInactive) {
			return nil, ErrInvalidCredentials
		}
		return nil, fmt.Errorf("authentication: session creation failed: %w", err)
	}

	return &LoginResult{RawToken: rawToken, User: u, Session: sess}, nil
}

// RegisterSignupRoute mounts POST /api/auth/signup. It shares the login rate limiter and
// Argon2id concurrency limit, and requires a trusted Origin like the other cookie-issuing routes.
func (h *Handler) RegisterSignupRoute(router fiber.Router, registrar Registrar) {
	router.Post("/auth/signup", h.RequireTrustedOrigin(), h.rateLimiter, h.signupHandler(registrar))
}

func (h *Handler) signupHandler(registrar Registrar) fiber.Handler {
	return func(c *fiber.Ctx) error {
		c.Set("Cache-Control", "no-store")
		c.Set("Pragma", "no-cache")

		mediaType, _, _ := mime.ParseMediaType(c.Get("Content-Type"))
		if mediaType != "application/json" {
			return c.Status(fiber.StatusUnsupportedMediaType).JSON(ErrorResponse{
				Error: "unsupported media type: Content-Type must be application/json",
			})
		}

		body := c.Body()
		if len(body) > 4096 {
			return c.Status(fiber.StatusRequestEntityTooLarge).JSON(ErrorResponse{Error: "request body too large"})
		}

		var req SignupRequest
		if err := json.Unmarshal(body, &req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{Error: "malformed request payload"})
		}

		// Validate before taking an Argon2id slot so bad input never costs a hash.
		if _, err := ValidateSignup(req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
				Error: strings.TrimPrefix(err.Error(), ErrInvalidSignup.Error()+": "),
			})
		}

		select {
		case h.concurrencySem <- struct{}{}:
			defer func() { <-h.concurrencySem }()
		default:
			c.Set("Retry-After", "1")
			return c.Status(fiber.StatusServiceUnavailable).JSON(ErrorResponse{
				Error: "authentication service is busy; please retry shortly",
			})
		}

		ctx, cancel := context.WithTimeout(c.Context(), h.requestTimeout)
		defer cancel()

		res, err := registrar.Signup(ctx, req)
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidSignup):
				return c.Status(fiber.StatusBadRequest).JSON(ErrorResponse{
					Error: strings.TrimPrefix(err.Error(), ErrInvalidSignup.Error()+": "),
				})
			case errors.Is(err, ErrEmailTaken):
				return c.Status(fiber.StatusConflict).JSON(ErrorResponse{
					Error: "an account with this email already exists",
				})
			case errors.Is(err, context.DeadlineExceeded):
				return c.Status(fiber.StatusServiceUnavailable).JSON(ErrorResponse{
					Error: "service unavailable: request timed out",
				})
			}
			log.Printf("[ERROR] Sign-up failure for %q: %v", user.NormalizeEmail(req.Email), err)
			return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "internal server error"})
		}

		if err := h.cookieManager.SetSessionCookie(c, res.RawToken, res.Session.AbsoluteExpiresAt); err != nil {
			log.Printf("[ERROR] Failed to set session cookie after sign-up for %q: %v", res.User.Email, err)
			return c.Status(fiber.StatusInternalServerError).JSON(ErrorResponse{Error: "internal server error"})
		}

		return c.Status(fiber.StatusCreated).JSON(ToUserResponse(res.User))
	}
}
