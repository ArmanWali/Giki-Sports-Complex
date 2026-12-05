package membership

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"giki-sports-backend/internal/authentication"
	"giki-sports-backend/internal/user"
)

type mockMembershipRepo struct {
	memberships     []*Membership
	byID            *Membership
	getByIDErr      error
	listUserErr     error
	listAllErr      error
	defaultPlan     *GymMembershipPlan
	getDefaultErr   error
	updatedPlan     *GymMembershipPlan
	updatePlanErr   error
	auditCalls      []string
	lastUpdatedName string
}

func (m *mockMembershipRepo) CreateMembershipTx(ctx context.Context, tx pgx.Tx, mb *Membership) error {
	return nil
}

func (m *mockMembershipRepo) GetMembershipByIdempotencyTx(ctx context.Context, tx pgx.Tx, userID uuid.UUID, idempotencyKey string) (*Membership, error) {
	return nil, nil
}

func (m *mockMembershipRepo) GetLatestActiveOrUpcomingMembershipTx(ctx context.Context, tx pgx.Tx, userID uuid.UUID, now time.Time) (*Membership, error) {
	return nil, nil
}

func (m *mockMembershipRepo) RecordAuditLogTx(ctx context.Context, tx pgx.Tx, actorID uuid.UUID, action, targetType string, targetID uuid.UUID, details map[string]interface{}) error {
	m.auditCalls = append(m.auditCalls, action)
	return nil
}

func (m *mockMembershipRepo) ListMembershipsByUserID(ctx context.Context, userID uuid.UUID) ([]*Membership, error) {
	if m.listUserErr != nil {
		return nil, m.listUserErr
	}
	return m.memberships, nil
}

func (m *mockMembershipRepo) ListAllMemberships(ctx context.Context, limit, offset int) ([]*Membership, error) {
	if m.listAllErr != nil {
		return nil, m.listAllErr
	}
	return m.memberships, nil
}

func (m *mockMembershipRepo) GetMembershipByID(ctx context.Context, id uuid.UUID) (*Membership, error) {
	if m.getByIDErr != nil {
		return nil, m.getByIDErr
	}
	return m.byID, nil
}

func (m *mockMembershipRepo) GetActivePlan(ctx context.Context, planCode string) (*GymMembershipPlan, error) {
	return m.defaultPlan, m.getDefaultErr
}

func (m *mockMembershipRepo) GetActivePlanTx(ctx context.Context, tx pgx.Tx, planCode string) (*GymMembershipPlan, error) {
	return m.defaultPlan, m.getDefaultErr
}

func (m *mockMembershipRepo) GetDefaultPlan(ctx context.Context) (*GymMembershipPlan, error) {
	if m.getDefaultErr != nil {
		return nil, m.getDefaultErr
	}
	return m.defaultPlan, nil
}

func (m *mockMembershipRepo) GetDefaultPlanTx(ctx context.Context, tx pgx.Tx) (*GymMembershipPlan, error) {
	return m.defaultPlan, m.getDefaultErr
}

func (m *mockMembershipRepo) UpdatePlan(ctx context.Context, planCode string, name string, durationDays int, pricePaisa int64, description string, updatedBy uuid.UUID) (*GymMembershipPlan, error) {
	if m.updatePlanErr != nil {
		return nil, m.updatePlanErr
	}
	m.lastUpdatedName = name
	if m.updatedPlan != nil {
		return m.updatedPlan, nil
	}
	return &GymMembershipPlan{
		ID:           uuid.New(),
		PlanCode:     planCode,
		Name:         name,
		DurationDays: durationDays,
		PricePaisa:   pricePaisa,
		IsActive:     true,
		Description:  description,
	}, nil
}

func (m *mockMembershipRepo) ListPlans(ctx context.Context) ([]*GymMembershipPlan, error) {
	if m.defaultPlan != nil {
		return []*GymMembershipPlan{m.defaultPlan}, nil
	}
	return nil, nil
}

func setupMembershipTestApp(repo Repository, principalUser *user.User, clock Clock) *fiber.App {
	svc := NewService(nil, repo, nil, clock)
	handler := NewHandler(svc, 0) // verifies default 5s timeout branch

	app := fiber.New()
	api := app.Group("/api")
	allowOrigin := func(c *fiber.Ctx) error { return c.Next() }
	mockAuth := func(c *fiber.Ctx) error {
		if principalUser == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
		}
		authentication.SetPrincipalForTest(c, &authentication.AuthenticatedPrincipal{User: principalUser})
		return c.Next()
	}
	handler.RegisterRoutes(api, allowOrigin, mockAuth, authentication.RequireAnyRole(user.RoleSportsDirector, user.RoleSuperAdmin))
	return app
}

func TestHandler_GetPlan(t *testing.T) {
	t.Run("returns persisted plan from repository", func(t *testing.T) {
		planID := uuid.New()
		repo := &mockMembershipRepo{
			defaultPlan: &GymMembershipPlan{
				ID:           planID,
				PlanCode:     "STANDARD_30_DAY",
				Name:         "Monthly Gym Pass",
				DurationDays: 30,
				PricePaisa:   250000,
				IsActive:     true,
				Description:  "Full gym access",
			},
		}
		app := setupMembershipTestApp(repo, nil, nil)

		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/membership/plan", nil))
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		var body PlanResponse
		if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if body.ID != planID.String() || body.PricePaisa != 250000 || body.DurationDays != 30 {
			t.Errorf("unexpected plan payload: %+v", body)
		}
	})

	t.Run("falls back to default plan when ErrPlanNotFound", func(t *testing.T) {
		repo := &mockMembershipRepo{getDefaultErr: ErrPlanNotFound}
		app := setupMembershipTestApp(repo, nil, nil)

		resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/api/memberships/plan", nil))
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 fallback, got %d", resp.StatusCode)
		}
		var body PlanResponse
		_ = json.NewDecoder(resp.Body).Decode(&body)
		if body.PlanCode != string(PlanTypeStandard30Day) || body.DurationDays != 30 {
			t.Errorf("unexpected fallback plan: %+v", body)
		}
	})

	t.Run("returns 500 on unexpected repository failure", func(t *testing.T) {
		repo := &mockMembershipRepo{getDefaultErr: errors.New("db offline")}
		app := setupMembershipTestApp(repo, nil, nil)

		resp, _ := app.Test(httptest.NewRequest(http.MethodGet, "/api/membership/plan", nil))
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", resp.StatusCode)
		}
	})
}

func TestHandler_UpdatePlan_ValidationAndAuth(t *testing.T) {
	student := &user.User{ID: uuid.New(), Status: user.StatusActive, Roles: []user.Role{user.RoleStudent}}
	director := &user.User{ID: uuid.New(), Status: user.StatusActive, Roles: []user.Role{user.RoleSportsDirector}}

	t.Run("rejects unauthenticated (401) and student (403) callers", func(t *testing.T) {
		unauthApp := setupMembershipTestApp(&mockMembershipRepo{}, nil, nil)
		req1 := httptest.NewRequest(http.MethodPatch, "/api/admin/membership/plan", bytes.NewBufferString(`{"durationDays":30,"pricePaisa":200000}`))
		req1.Header.Set("Content-Type", "application/json")
		resp1, _ := unauthApp.Test(req1)
		resp1.Body.Close()
		if resp1.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", resp1.StatusCode)
		}

		stuApp := setupMembershipTestApp(&mockMembershipRepo{}, student, nil)
		req2 := httptest.NewRequest(http.MethodPatch, "/api/admin/membership/plan", bytes.NewBufferString(`{"durationDays":30,"pricePaisa":200000}`))
		req2.Header.Set("Content-Type", "application/json")
		resp2, _ := stuApp.Test(req2)
		resp2.Body.Close()
		if resp2.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403, got %d", resp2.StatusCode)
		}
	})

	t.Run("rejects malformed JSON, non-positive duration, and negative fee (400)", func(t *testing.T) {
		app := setupMembershipTestApp(&mockMembershipRepo{}, director, nil)

		for _, tc := range []struct {
			name string
			body string
		}{
			{"malformed JSON", "{bad"},
			{"zero durationDays", `{"name":"Pass","durationDays":0,"pricePaisa":100000}`},
			{"negative pricePaisa", `{"name":"Pass","durationDays":30,"pricePaisa":-500}`},
		} {
			req := httptest.NewRequest(http.MethodPatch, "/api/admin/membership/plan", bytes.NewBufferString(tc.body))
			req.Header.Set("Content-Type", "application/json")
			resp, _ := app.Test(req)
			resp.Body.Close()
			if resp.StatusCode != http.StatusBadRequest {
				t.Errorf("%s: expected 400, got %d", tc.name, resp.StatusCode)
			}
		}
	})

	t.Run("maps ErrPlanNotFound to 404 and repo failure to 500", func(t *testing.T) {
		app404 := setupMembershipTestApp(&mockMembershipRepo{updatePlanErr: ErrPlanNotFound}, director, nil)
		req404 := httptest.NewRequest(http.MethodPut, "/api/admin/membership/plan", bytes.NewBufferString(`{"name":"Pass","durationDays":30,"pricePaisa":100000}`))
		req404.Header.Set("Content-Type", "application/json")
		resp404, _ := app404.Test(req404)
		resp404.Body.Close()
		if resp404.StatusCode != http.StatusNotFound {
			t.Errorf("expected 404, got %d", resp404.StatusCode)
		}

		app500 := setupMembershipTestApp(&mockMembershipRepo{updatePlanErr: errors.New("boom")}, director, nil)
		req500 := httptest.NewRequest(http.MethodPut, "/api/admin/membership/plan", bytes.NewBufferString(`{"name":"Pass","durationDays":30,"pricePaisa":100000}`))
		req500.Header.Set("Content-Type", "application/json")
		resp500, _ := app500.Test(req500)
		resp500.Body.Close()
		if resp500.StatusCode != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", resp500.StatusCode)
		}
	})

	t.Run("updates plan cleanly and records audit log", func(t *testing.T) {
		repo := &mockMembershipRepo{}
		app := setupMembershipTestApp(repo, director, nil)

		req := httptest.NewRequest(http.MethodPatch, "/api/admin/membership/plan", bytes.NewBufferString(`{"name":"  Pro Gym  ","durationDays":45,"pricePaisa":300000,"description":"  All access  "}`))
		req.Header.Set("Content-Type", "application/json")
		resp, _ := app.Test(req)
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", resp.StatusCode)
		}
		var out PlanResponse
		_ = json.NewDecoder(resp.Body).Decode(&out)
		if out.Name != "Pro Gym" || out.DurationDays != 45 || out.PricePaisa != 300000 {
			t.Errorf("unexpected plan response: %+v", out)
		}
		if len(repo.auditCalls) != 1 || repo.auditCalls[0] != "membership.plan_update" {
			t.Errorf("expected membership.plan_update audit log, got %+v", repo.auditCalls)
		}
	})
}

func TestHandler_SummaryPurchaseAndAdminList(t *testing.T) {
	stuID := uuid.New()
	student := &user.User{ID: stuID, Status: user.StatusActive, Roles: []user.Role{user.RoleStudent}}
	director := &user.User{ID: uuid.New(), Status: user.StatusActive, Roles: []user.Role{user.RoleSportsDirector}}
	now := time.Date(2026, 12, 5, 10, 0, 0, 0, time.UTC)
	clock := NewControlledClock(now)

	t.Run("GetMySummary returns 401 when unauthenticated, 500 on error, and 200 with active pass", func(t *testing.T) {
		unauthApp := setupMembershipTestApp(&mockMembershipRepo{}, nil, clock)
		r1, _ := unauthApp.Test(httptest.NewRequest(http.MethodGet, "/api/memberships/me", nil))
		r1.Body.Close()
		if r1.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", r1.StatusCode)
		}

		errApp := setupMembershipTestApp(&mockMembershipRepo{listUserErr: errors.New("query error")}, student, clock)
		r2, _ := errApp.Test(httptest.NewRequest(http.MethodGet, "/api/memberships/me", nil))
		r2.Body.Close()
		if r2.StatusCode != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", r2.StatusCode)
		}

		repo := &mockMembershipRepo{
			memberships: []*Membership{
				{
					ID:                 uuid.New(),
					UserID:             stuID,
					PlanType:           PlanTypeStandard30Day,
					Status:             MembershipStatusActive,
					StartTime:          now.Add(-24 * time.Hour),
					EndTime:            now.Add(29 * 24 * time.Hour),
					PricePaisa:         200000,
					DebitTransactionID: uuid.New(),
					IdempotencyKey:     "k-1",
					CreatedAt:          now.Add(-24 * time.Hour),
				},
			},
		}
		okApp := setupMembershipTestApp(repo, student, clock)
		r3, _ := okApp.Test(httptest.NewRequest(http.MethodGet, "/api/memberships/me", nil))
		defer r3.Body.Close()
		if r3.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", r3.StatusCode)
		}
		var sum SummaryResponse
		_ = json.NewDecoder(r3.Body).Decode(&sum)
		if !sum.IsActive || sum.CurrentMembership == nil || len(sum.History) != 1 {
			t.Errorf("unexpected summary response: %+v", sum)
		}
	})

	t.Run("PurchasePass validates auth, JSON body, and planType", func(t *testing.T) {
		unauthApp := setupMembershipTestApp(&mockMembershipRepo{}, nil, clock)
		r1, _ := unauthApp.Test(httptest.NewRequest(http.MethodPost, "/api/memberships/purchase", nil))
		r1.Body.Close()
		if r1.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401, got %d", r1.StatusCode)
		}

		app := setupMembershipTestApp(&mockMembershipRepo{}, student, clock)
		reqBadJSON := httptest.NewRequest(http.MethodPost, "/api/memberships/purchase", bytes.NewBufferString("{bad"))
		reqBadJSON.Header.Set("Content-Type", "application/json")
		r2, _ := app.Test(reqBadJSON)
		r2.Body.Close()
		if r2.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 on malformed JSON, got %d", r2.StatusCode)
		}

		reqBadPlan := httptest.NewRequest(http.MethodPost, "/api/memberships/purchase", bytes.NewBufferString(`{"plan":"VIP_ANNUAL"}`))
		reqBadPlan.Header.Set("Content-Type", "application/json")
		r3, _ := app.Test(reqBadPlan)
		r3.Body.Close()
		if r3.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 on unknown plan, got %d", r3.StatusCode)
		}
	})

	t.Run("ListMembershipsAdmin enforces staff role and maps errors", func(t *testing.T) {
		stuApp := setupMembershipTestApp(&mockMembershipRepo{}, student, clock)
		r1, _ := stuApp.Test(httptest.NewRequest(http.MethodGet, "/api/admin/memberships", nil))
		r1.Body.Close()
		if r1.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 for student, got %d", r1.StatusCode)
		}

		errApp := setupMembershipTestApp(&mockMembershipRepo{listAllErr: errors.New("db err")}, director, clock)
		r2, _ := errApp.Test(httptest.NewRequest(http.MethodGet, "/api/admin/memberships", nil))
		r2.Body.Close()
		if r2.StatusCode != http.StatusInternalServerError {
			t.Errorf("expected 500, got %d", r2.StatusCode)
		}

		okApp := setupMembershipTestApp(&mockMembershipRepo{
			memberships: []*Membership{{ID: uuid.New(), UserID: stuID, PlanType: PlanTypeStandard30Day, Status: MembershipStatusActive}},
		}, director, clock)
		r3, _ := okApp.Test(httptest.NewRequest(http.MethodGet, "/api/admin/memberships?limit=10&offset=0", nil))
		r3.Body.Close()
		if r3.StatusCode != http.StatusOK {
			t.Errorf("expected 200, got %d", r3.StatusCode)
		}
	})

	t.Run("Service.UpdatePlan validation and GetMembershipByID", func(t *testing.T) {
		expectedID := uuid.New()
		repo := &mockMembershipRepo{byID: &Membership{ID: expectedID}}
		svc := NewService(nil, repo, nil, clock)

		if _, err := svc.UpdatePlan(context.Background(), "", "Pass", 0, 1000, "", director.ID); !errors.Is(err, ErrInvalidPlanDuration) {
			t.Errorf("expected ErrInvalidPlanDuration, got %v", err)
		}
		if _, err := svc.UpdatePlan(context.Background(), "", "Pass", 30, -1, "", director.ID); !errors.Is(err, ErrNegativePlanFee) {
			t.Errorf("expected ErrNegativePlanFee, got %v", err)
		}
		got, err := svc.GetMembershipByID(context.Background(), expectedID)
		if err != nil || got == nil || got.ID != expectedID {
			t.Errorf("unexpected GetMembershipByID result: got=%v err=%v", got, err)
		}
	})
}
