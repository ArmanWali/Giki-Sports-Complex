package authentication

import (
	"context"
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"giki-sports-backend/internal/session"
	"giki-sports-backend/internal/user"
)

type fakeUserCreator struct {
	calls    int
	lastRole user.Role
	lastHash string
	err      error
}

func (f *fakeUserCreator) CreateWithRole(_ context.Context, email, displayName, passwordHash string, role user.Role) (*user.User, error) {
	f.calls++
	f.lastRole = role
	f.lastHash = passwordHash
	if f.err != nil {
		return nil, f.err
	}
	return &user.User{ID: uuid.New(), Email: email, DisplayName: displayName, Status: user.StatusActive, Roles: []user.Role{role}}, nil
}

type fakeSessionStore struct{ createErr error }

func (f *fakeSessionStore) Create(_ context.Context, userID uuid.UUID, _ string) (*session.Session, error) {
	if f.createErr != nil {
		return nil, f.createErr
	}
	return &session.Session{ID: uuid.New(), UserID: userID, AbsoluteExpiresAt: time.Now().Add(session.AbsoluteLifetime)}, nil
}
func (f *fakeSessionStore) ValidateAndTouch(context.Context, string) (*session.Session, error) {
	return nil, session.ErrInvalidSession
}
func (f *fakeSessionStore) Revoke(context.Context, string) error { return nil }

func newFastSignupService(users UserCreator, sessions SessionStore) *SignupService {
	s := NewSignupService(users, sessions)
	s.hashFn = func(p string) (string, error) { return "hash:" + p, nil }
	s.tokenGen = func() (string, string, error) { return "raw-token-0123456789abcdef0123456789", "token-hash", nil }
	return s
}

func TestValidateSignup(t *testing.T) {
	valid := SignupRequest{DisplayName: "  Ali Khan ", Email: " Ali@GIKI.edu.pk ", Password: " pass word "}
	got, err := ValidateSignup(valid)
	if err != nil {
		t.Fatalf("expected valid input, got %v", err)
	}
	if got.DisplayName != "Ali Khan" || got.Email != "ali@giki.edu.pk" || got.Password != " pass word " {
		t.Fatalf("unexpected normalization: %+v", got)
	}

	cases := map[string]SignupRequest{
		"empty name":     {DisplayName: "  ", Email: "a@giki.edu.pk", Password: "password1"},
		"long name":      {DisplayName: strings.Repeat("x", 101), Email: "a@giki.edu.pk", Password: "password1"},
		"empty email":    {DisplayName: "A", Email: "", Password: "password1"},
		"bad email":      {DisplayName: "A", Email: "not-an-email", Password: "password1"},
		"no tld":         {DisplayName: "A", Email: "a@localhost", Password: "password1"},
		"other domain":   {DisplayName: "A", Email: "a@gmail.com", Password: "password1"},
		"lookalike":      {DisplayName: "A", Email: "a@giki.edu.pk.evil.com", Password: "password1"},
		"subdomain":      {DisplayName: "A", Email: "a@mail.giki.edu.pk", Password: "password1"},
		"prefix domain":  {DisplayName: "A", Email: "a@notgiki.edu.pk", Password: "password1"},
		"display email":  {DisplayName: "A", Email: "Bob <a@b.co>", Password: "password1"},
		"short password": {DisplayName: "A", Email: "a@giki.edu.pk", Password: "short"},
		"long password":  {DisplayName: "A", Email: "a@giki.edu.pk", Password: strings.Repeat("p", 1025)},
	}
	for name, req := range cases {
		if _, err := ValidateSignup(req); !errors.Is(err, ErrInvalidSignup) {
			t.Errorf("%s: expected ErrInvalidSignup, got %v", name, err)
		}
	}
}

func TestSignupService_CreatesStudentAndSession(t *testing.T) {
	users := &fakeUserCreator{}
	svc := newFastSignupService(users, &fakeSessionStore{})

	res, err := svc.Signup(context.Background(), SignupRequest{DisplayName: "Ali", Email: "ali@giki.edu.pk", Password: "password1"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if users.lastRole != user.RoleStudent {
		t.Errorf("expected student role, got %q", users.lastRole)
	}
	if users.lastHash != "hash:password1" {
		t.Errorf("expected hashed password to be stored, got %q", users.lastHash)
	}
	if res.RawToken == "" || res.Session == nil || res.User.Email != "ali@giki.edu.pk" {
		t.Errorf("unexpected result: %v", res)
	}
}

func TestSignupService_DuplicateEmail(t *testing.T) {
	svc := newFastSignupService(&fakeUserCreator{err: user.ErrEmailTaken}, &fakeSessionStore{})
	_, err := svc.Signup(context.Background(), SignupRequest{DisplayName: "Ali", Email: "ali@giki.edu.pk", Password: "password1"})
	if !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("expected ErrEmailTaken, got %v", err)
	}
}

func setupSignupApp(t *testing.T, svc Registrar) *fiber.App {
	t.Helper()
	app := fiber.New(fiber.Config{DisableStartupMessage: true})
	h := NewHandler(&fakeAuthenticator{}, defaultTestAuthConfig())
	h.RegisterSignupRoute(app.Group("/api"), svc)
	return app
}

func postSignup(t *testing.T, app *fiber.App, origin, body string) (int, string, string) {
	t.Helper()
	req := httptest.NewRequest("POST", "/api/auth/signup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if origin != "" {
		req.Header.Set("Origin", origin)
	}
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("request failed: %v", err)
	}
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b), resp.Header.Get("Set-Cookie")
}

func TestHandler_Signup(t *testing.T) {
	const origin = "http://localhost:5173"
	good := `{"displayName":"Ali Khan","email":"ali@giki.edu.pk","password":"password1"}`

	t.Run("created sets cookie", func(t *testing.T) {
		users := &fakeUserCreator{}
		app := setupSignupApp(t, newFastSignupService(users, &fakeSessionStore{}))
		status, body, cookie := postSignup(t, app, origin, good)
		if status != fiber.StatusCreated {
			t.Fatalf("expected 201, got %d: %s", status, body)
		}
		if !strings.Contains(cookie, "giki_session=") {
			t.Errorf("expected session cookie, got %q", cookie)
		}
		if !strings.Contains(body, `"roles":["student"]`) || strings.Contains(body, "password") {
			t.Errorf("unexpected body: %s", body)
		}
	})

	t.Run("role in payload is ignored", func(t *testing.T) {
		users := &fakeUserCreator{}
		app := setupSignupApp(t, newFastSignupService(users, &fakeSessionStore{}))
		status, _, _ := postSignup(t, app, origin, `{"displayName":"A","email":"a@giki.edu.pk","password":"password1","role":"super_admin"}`)
		if status != fiber.StatusCreated || users.lastRole != user.RoleStudent {
			t.Fatalf("expected student account, got status %d role %q", status, users.lastRole)
		}
	})

	t.Run("non-GIKI email is 400 and not persisted", func(t *testing.T) {
		users := &fakeUserCreator{}
		app := setupSignupApp(t, newFastSignupService(users, &fakeSessionStore{}))
		status, body, _ := postSignup(t, app, origin, `{"displayName":"A","email":"a@gmail.com","password":"password1"}`)
		if status != fiber.StatusBadRequest || !strings.Contains(body, "@giki.edu.pk") {
			t.Fatalf("expected 400 naming the domain, got %d: %s", status, body)
		}
		if users.calls != 0 {
			t.Errorf("expected no account creation, got %d calls", users.calls)
		}
	})

	t.Run("duplicate email is 409", func(t *testing.T) {
		app := setupSignupApp(t, newFastSignupService(&fakeUserCreator{err: user.ErrEmailTaken}, &fakeSessionStore{}))
		if status, body, _ := postSignup(t, app, origin, good); status != fiber.StatusConflict {
			t.Fatalf("expected 409, got %d: %s", status, body)
		}
	})

	t.Run("invalid input is 400 and not persisted", func(t *testing.T) {
		users := &fakeUserCreator{}
		app := setupSignupApp(t, newFastSignupService(users, &fakeSessionStore{}))
		status, body, _ := postSignup(t, app, origin, `{"displayName":"A","email":"a@giki.edu.pk","password":"short"}`)
		if status != fiber.StatusBadRequest || !strings.Contains(body, "at least 8") {
			t.Fatalf("expected 400 with reason, got %d: %s", status, body)
		}
		if users.calls != 0 {
			t.Errorf("expected no account creation, got %d calls", users.calls)
		}
	})

	t.Run("untrusted origin is rejected", func(t *testing.T) {
		users := &fakeUserCreator{}
		app := setupSignupApp(t, newFastSignupService(users, &fakeSessionStore{}))
		if status, _, _ := postSignup(t, app, "http://evil.example", good); status != fiber.StatusForbidden {
			t.Fatalf("expected 403, got %d", status)
		}
		if users.calls != 0 {
			t.Errorf("expected no account creation, got %d calls", users.calls)
		}
	})
}
