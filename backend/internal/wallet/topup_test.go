package wallet_test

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

	"giki-sports-backend/internal/authentication"
	"giki-sports-backend/internal/user"
	"giki-sports-backend/internal/wallet"
)

type stubGateway struct {
	name     string
	initFn   func(ctx context.Context, req wallet.TopUpRequest) (*wallet.InitiationResponse, error)
	verifyFn func(ctx context.Context, raw []byte, sig string) (*wallet.VerifiedPayment, error)
}

func (s *stubGateway) ProviderName() string { return s.name }
func (s *stubGateway) InitiateTopUp(ctx context.Context, req wallet.TopUpRequest) (*wallet.InitiationResponse, error) {
	return s.initFn(ctx, req)
}
func (s *stubGateway) VerifyWebhook(ctx context.Context, raw []byte, sig string) (*wallet.VerifiedPayment, error) {
	return s.verifyFn(ctx, raw, sig)
}

func setupTopUpTestApp(svc *wallet.Service, principalUser *user.User) *fiber.App {
	app := fiber.New()
	handler := wallet.NewHandler(svc, 2*time.Second)
	api := app.Group("/api")

	allowAll := func(c *fiber.Ctx) error { return c.Next() }
	mockAuth := func(c *fiber.Ctx) error {
		if principalUser != nil {
			authentication.SetPrincipalForTest(c, &authentication.AuthenticatedPrincipal{User: principalUser})
			return c.Next()
		}
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
	}
	handler.RegisterRoutes(api, mockAuth)
	handler.RegisterTopUpRoutes(api, allowAll, mockAuth, authentication.RequirePermission(user.PermissionCashier))
	return app
}

func TestTopUp_ValidationAndGatewayContracts(t *testing.T) {
	student := &user.User{
		ID:          uuid.New(),
		Email:       "student@example.test",
		DisplayName: "Student User",
		Status:      user.StatusActive,
		Roles:       []user.Role{user.RoleStudent},
	}

	t.Run("initiate without gateway returns 503", func(t *testing.T) {
		svc := wallet.NewService(nil)
		app := setupTopUpTestApp(svc, student)

		req := httptest.NewRequest(http.MethodPost, "/api/wallet/top-up/initiate", bytes.NewBufferString(`{"amountPkr":500}`))
		req.Header.Set("Content-Type", "application/json")
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if resp.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("expected 503, got %d", resp.StatusCode)
		}
	})

	t.Run("initiate with JazzCashAdapter validates positive amount and computes signature", func(t *testing.T) {
		adapter := wallet.NewJazzCashAdapter(wallet.JazzCashConfig{
			MerchantID:    "GIKI_TEST",
			Password:      "secret",
			IntegritySalt: "TEST_SALT",
			GatewayURL:    "https://sandbox.jazzcash.com.pk/pay",
		})
		svc := wallet.NewServiceWithGateway(nil, adapter)
		app := setupTopUpTestApp(svc, student)

		// Invalid zero amount -> 400
		badReq := httptest.NewRequest(http.MethodPost, "/api/wallet/top-up/initiate", bytes.NewBufferString(`{"amountPkr":0}`))
		badReq.Header.Set("Content-Type", "application/json")
		badResp, _ := app.Test(badReq)
		if badResp.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 for zero amountPkr, got %d", badResp.StatusCode)
		}

		// Valid amount -> 200 with paisa form fields + HMAC
		goodReq := httptest.NewRequest(http.MethodPost, "/api/wallet/top-up/initiate", bytes.NewBufferString(`{"amountPkr":1000}`))
		goodReq.Header.Set("Content-Type", "application/json")
		goodResp, _ := app.Test(goodReq)
		if goodResp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d", goodResp.StatusCode)
		}
		var initRes wallet.InitiationResponse
		if err := json.NewDecoder(goodResp.Body).Decode(&initRes); err != nil {
			t.Fatalf("decode failed: %v", err)
		}
		if initRes.FormFields["pp_Amount"] != "100000" {
			t.Errorf("expected 100000 paisas, got %s", initRes.FormFields["pp_Amount"])
		}
		if initRes.FormFields["pp_SecureHash"] == "" {
			t.Errorf("expected non-empty pp_SecureHash")
		}
	})

	t.Run("webhook rejects forged signature, malformed JSON, rejection, timeout, and uncertain status", func(t *testing.T) {
		adapter := wallet.NewJazzCashAdapter(wallet.JazzCashConfig{
			MerchantID:    "GIKI_TEST",
			Password:      "secret",
			IntegritySalt: "TEST_SALT",
		})
		svc := wallet.NewServiceWithGateway(nil, adapter)
		app := setupTopUpTestApp(svc, nil)

		cb := wallet.JazzCashRawCallback{
			TxnRefNo:        "TXN-1",
			Amount:          "50000",
			ResponseCode:    "000",
			ResponseMessage: "Approved",
			BillReference:   student.ID.String(),
			TxnDateTime:     "20261205120000",
		}
		cb.SecureHash = "FORGED"
		forgedBytes, _ := json.Marshal(cb)
		req1 := httptest.NewRequest(http.MethodPost, "/api/wallet/webhook/jazzcash", bytes.NewReader(forgedBytes))
		resp1, _ := app.Test(req1)
		if resp1.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401 for forged signature, got %d", resp1.StatusCode)
		}

		// Malformed payload -> 400
		req2 := httptest.NewRequest(http.MethodPost, "/api/wallet/webhook/jazzcash", bytes.NewBufferString("not-json"))
		resp2, _ := app.Test(req2)
		if resp2.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 for malformed payload, got %d", resp2.StatusCode)
		}

		// Provider rejection with valid HMAC -> 400
		cb.ResponseCode = "124"
		cb.ResponseMessage = "Insufficient Balance"
		cb.SecureHash = adapter.ComputeWebhookSignature(cb)
		rejBytes, _ := json.Marshal(cb)
		req3 := httptest.NewRequest(http.MethodPost, "/api/wallet/webhook/jazzcash", bytes.NewReader(rejBytes))
		resp3, _ := app.Test(req3)
		if resp3.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 for rejected payment, got %d", resp3.StatusCode)
		}

		// Timeout from gateway -> 503
		timeoutSvc := wallet.NewServiceWithGateway(nil, &stubGateway{
			name: "TimeoutGW",
			verifyFn: func(ctx context.Context, raw []byte, sig string) (*wallet.VerifiedPayment, error) {
				return nil, context.DeadlineExceeded
			},
		})
		timeoutApp := setupTopUpTestApp(timeoutSvc, nil)
		req4 := httptest.NewRequest(http.MethodPost, "/api/wallet/webhook/jazzcash", bytes.NewBufferString(`{}`))
		resp4, _ := timeoutApp.Test(req4)
		if resp4.StatusCode != http.StatusServiceUnavailable {
			t.Errorf("expected 503 on gateway timeout, got %d", resp4.StatusCode)
		}

		// Uncertain / PENDING outcome -> 400 ErrUnverifiedPayment
		pendingSvc := wallet.NewServiceWithGateway(nil, &stubGateway{
			name: "PendingGW",
			verifyFn: func(ctx context.Context, raw []byte, sig string) (*wallet.VerifiedPayment, error) {
				return &wallet.VerifiedPayment{
					ProviderReference: "REF-PENDING",
					UserID:            student.ID,
					AmountPKR:         500,
					Status:            "PENDING",
				}, nil
			},
		})
		if _, err := pendingSvc.ProcessGatewayWebhook(context.Background(), []byte(`{}`), ""); !errors.Is(err, wallet.ErrUnverifiedPayment) {
			t.Errorf("expected ErrUnverifiedPayment for PENDING outcome, got %v", err)
		}
	})

	t.Run("cashier top-up enforces permission and input validation", func(t *testing.T) {
		svc := wallet.NewService(nil)

		// Director without cashier permission -> 403
		directorApp := setupTopUpTestApp(svc, &user.User{
			ID:     uuid.New(),
			Status: user.StatusActive,
			Roles:  []user.Role{user.RoleSportsDirector},
		})
		req := httptest.NewRequest(http.MethodPost, "/api/wallet/top-up/cash", bytes.NewBufferString(`{"email":"a@giki.edu.pk","amountPaisa":"50000","receiptReference":"REC-1"}`))
		req.Header.Set("Content-Type", "application/json")
		resp, _ := directorApp.Test(req)
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403 when director lacks cashier permission, got %d", resp.StatusCode)
		}

		// Cashier with bad inputs -> 400
		cashierApp := setupTopUpTestApp(svc, &user.User{
			ID:          uuid.New(),
			Status:      user.StatusActive,
			Permissions: []user.Permission{user.PermissionCashier},
		})
		for _, payload := range []string{
			`{"amountPaisa":"50000","receiptReference":"REC-1"}`,
			`{"userId":"not-a-uuid","amountPaisa":"50000","receiptReference":"REC-1"}`,
			`{"email":"a@giki.edu.pk","amountPaisa":"0","receiptReference":"REC-1"}`,
			`{"email":"a@giki.edu.pk","amountPaisa":"-100","receiptReference":"REC-1"}`,
			`{"email":"a@giki.edu.pk","amountPaisa":"50000","receiptReference":"   "}`,
		} {
			r := httptest.NewRequest(http.MethodPost, "/api/wallet/top-up/cash", bytes.NewBufferString(payload))
			r.Header.Set("Content-Type", "application/json")
			res, _ := cashierApp.Test(r)
			if res.StatusCode != http.StatusBadRequest {
				t.Errorf("expected 400 for payload %s, got %d", payload, res.StatusCode)
			}
		}
	})
}
