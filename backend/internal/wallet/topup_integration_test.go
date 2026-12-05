//go:build integration

package wallet

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"

	"giki-sports-backend/internal/auth"
	"giki-sports-backend/internal/authentication"
	"giki-sports-backend/internal/config"
	"giki-sports-backend/internal/session"
	"giki-sports-backend/internal/user"
)

// TestWalletTopUp_CashierAndJazzCash_Integration verifies FR-05, QR-02, QR-04, and QR-12
// end-to-end against PostgreSQL:
//  1. Non-cashier roles (student, sports_director) are rejected with 403 on cashier cash top-up.
//  2. Explicit cashier permission allows crediting a user's wallet atomically with audit logging,
//     replaying the same receipt idempotently, and rejecting conflicting receipt reuse (409).
//  3. JazzCashAdapter webhook verification rejects forged signatures (401) and rejected codes (400)
//     with 0 credits, and replays the exact same verified provider reference 20 times for 1 credit.
func TestWalletTopUp_CashierAndJazzCash_Integration(t *testing.T) {
	baseSvc, cleanup := setupWalletIntegrationTest(t)
	defer cleanup()

	pool := baseSvc.pool
	ctx := context.Background()

	adapter := NewJazzCashAdapter(JazzCashConfig{
		MerchantID:    "GIKI_INT_MERCHANT",
		Password:      "IntSecret123",
		IntegritySalt: "INT_TEST_SALT_999",
		GatewayURL:    "https://sandbox.jazzcash.com.pk/CustomerPortal/transactionmanagement/merchantform/",
	})
	svc := NewServiceWithGateway(pool, adapter)

	userRepo := user.NewRepository(pool)
	sessionRepo := session.NewRepository(pool)
	authService, err := authentication.NewService(userRepo, sessionRepo)
	if err != nil {
		t.Fatalf("failed to init auth service: %v", err)
	}
	authCfg := config.AuthConfig{
		CookieName:         "giki_session",
		CookieSecure:       false,
		CookiePath:         "/api",
		CookieSameSite:     "Lax",
		TrustedOrigins:     []string{"http://localhost:5173"},
		LoginMaxConcurrent: 4,
		RequestTimeout:     5 * time.Second,
		LoginRateLimit:     50,
		LoginRateWindow:    time.Minute,
	}
	authHandler := authentication.NewHandler(authService, authCfg)
	walletHandler := NewHandler(svc, 5*time.Second)

	app := fiber.New()
	api := app.Group("/api")
	authHandler.RegisterRoutes(api)
	walletHandler.RegisterRoutes(api, authHandler.RequireAuth())
	walletHandler.RegisterTopUpRoutes(
		api,
		authHandler.RequireTrustedOrigin(),
		authHandler.RequireAuth(),
		authentication.RequirePermission(user.PermissionCashier),
	)

	seedUser := func(email, name string, role user.Role, grantCashier bool) (uuid.UUID, string) {
		uid := uuid.New()
		hash, err := auth.Hash("SecretPass123!")
		if err != nil {
			t.Fatalf("hash password: %v", err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO giki_sports.users (id, email, display_name, password_hash)
			VALUES ($1, $2, $3, $4);
		`, uid, email, name, hash); err != nil {
			t.Fatalf("seed user: %v", err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO giki_sports.user_roles (user_id, role)
			VALUES ($1, $2);
		`, uid, role); err != nil {
			t.Fatalf("seed role: %v", err)
		}
		if grantCashier {
			if _, err := pool.Exec(ctx, `
				INSERT INTO giki_sports.user_permissions (user_id, permission)
				VALUES ($1, 'cashier');
			`, uid); err != nil {
				t.Fatalf("grant cashier permission: %v", err)
			}
		}

		loginBody := fmt.Sprintf(`{"email":%q,"password":"SecretPass123!"}`, email)
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(loginBody))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://localhost:5173")
		resp, err := app.Test(req, 10000)
		if err != nil {
			t.Fatalf("login failed: %v", err)
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			b, _ := io.ReadAll(resp.Body)
			t.Fatalf("login %s status %d: %s", email, resp.StatusCode, string(b))
		}
		for _, c := range resp.Cookies() {
			if c.Name == "giki_session" {
				return uid, c.Value
			}
		}
		t.Fatalf("missing session cookie for %s", email)
		return uuid.Nil, ""
	}

	studentID, studentCookie := seedUser("student.topup@giki.edu.pk", "Alice TopUp", user.RoleStudent, false)
	_, directorCookie := seedUser("director.nocash@giki.edu.pk", "Director NoCash", user.RoleSportsDirector, false)
	cashierID, cashierCookie := seedUser("cashier.desk@giki.edu.pk", "Desk Cashier", user.RoleFaculty, true)

	t.Run("non-cashier roles are rejected with 403 on cashier top-up", func(t *testing.T) {
		for _, cookie := range []string{studentCookie, directorCookie} {
			payload := fmt.Sprintf(`{"userId":%q,"amountPaisa":"50000","receiptReference":"REC-UNAUTH-1"}`, studentID)
			req := httptest.NewRequest(http.MethodPost, "/api/wallet/top-up/cash", strings.NewReader(payload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", "http://localhost:5173")
			req.AddCookie(&http.Cookie{Name: "giki_session", Value: cookie})
			resp, err := app.Test(req, 5000)
			if err != nil {
				t.Fatalf("request failed: %v", err)
			}
			resp.Body.Close()
			if resp.StatusCode != http.StatusForbidden {
				t.Errorf("expected 403 Forbidden, got %d", resp.StatusCode)
			}
		}
	})

	t.Run("cashier credits student wallet once, replays idempotently, rejects conflicts, and records audit", func(t *testing.T) {
		payload := fmt.Sprintf(`{"userId":%q,"amountPaisa":"50000","receiptReference":"REC-2026-100"}`, studentID)
		doCashier := func(body string) *http.Response {
			req := httptest.NewRequest(http.MethodPost, "/api/wallet/top-up/cash", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Origin", "http://localhost:5173")
			req.AddCookie(&http.Cookie{Name: "giki_session", Value: cashierCookie})
			resp, err := app.Test(req, 5000)
			if err != nil {
				t.Fatalf("cashier top-up request failed: %v", err)
			}
			return resp
		}

		// First post
		r1 := doCashier(payload)
		defer r1.Body.Close()
		if r1.StatusCode != http.StatusOK {
			b, _ := io.ReadAll(r1.Body)
			t.Fatalf("expected 200 OK, got %d: %s", r1.StatusCode, string(b))
		}
		var res1 TopUpResponse
		_ = json.NewDecoder(r1.Body).Decode(&res1)
		if res1.AlreadyPosted {
			t.Errorf("expected AlreadyPosted=false on initial credit")
		}
		if res1.BalancePaisa != "50000" {
			t.Errorf("expected balance 50000, got %s", res1.BalancePaisa)
		}

		// Identical replay -> AlreadyPosted=true, balance still 50000
		r2 := doCashier(payload)
		defer r2.Body.Close()
		if r2.StatusCode != http.StatusOK {
			t.Fatalf("expected 200 OK on replay, got %d", r2.StatusCode)
		}
		var res2 TopUpResponse
		_ = json.NewDecoder(r2.Body).Decode(&res2)
		if !res2.AlreadyPosted || res2.TransactionID != res1.TransactionID || res2.BalancePaisa != "50000" {
			t.Errorf("unexpected replay result: %+v", res2)
		}

		// Conflicting amount with same receipt -> 409 Conflict
		conflictPayload := fmt.Sprintf(`{"userId":%q,"amountPaisa":"75000","receiptReference":"REC-2026-100"}`, studentID)
		r3 := doCashier(conflictPayload)
		defer r3.Body.Close()
		if r3.StatusCode != http.StatusConflict {
			t.Errorf("expected 409 Conflict on conflicting receipt reuse, got %d", r3.StatusCode)
		}

		// Audit log check
		var auditCount int
		if err := pool.QueryRow(ctx, `
			SELECT COUNT(*) FROM giki_sports.audit_logs
			WHERE actor_id = $1 AND action = 'wallet.cashier_topup';
		`, cashierID).Scan(&auditCount); err != nil {
			t.Fatalf("audit count failed: %v", err)
		}
		if auditCount != 1 {
			t.Errorf("expected 1 cashier audit entry, got %d", auditCount)
		}
	})

	t.Run("JazzCash webhook rejects forged/rejected payloads and replays 20x for 1 credit (QR-04, QR-12)", func(t *testing.T) {
		// Forged webhook -> 401 and balance remains 50000
		forged := JazzCashRawCallback{
			TxnRefNo:        "JC-FORGED-1",
			Amount:          "100000",
			ResponseCode:    "000",
			ResponseMessage: "Approved",
			BillReference:   studentID.String(),
			TxnDateTime:     "20261205121500",
			SecureHash:      "BAD_HMAC",
		}
		forgedBytes, _ := json.Marshal(forged)
		reqForged := httptest.NewRequest(http.MethodPost, "/api/wallet/webhook/jazzcash", bytes.NewReader(forgedBytes))
		respForged, _ := app.Test(reqForged, 5000)
		respForged.Body.Close()
		if respForged.StatusCode != http.StatusUnauthorized {
			t.Errorf("expected 401 for forged webhook, got %d", respForged.StatusCode)
		}

		// Validly signed rejection -> 400 and balance remains 50000
		rejected := JazzCashRawCallback{
			TxnRefNo:        "JC-REJECTED-1",
			Amount:          "100000",
			ResponseCode:    "124",
			ResponseMessage: "Declined",
			BillReference:   studentID.String(),
			TxnDateTime:     "20261205121600",
		}
		rejected.SecureHash = adapter.ComputeWebhookSignature(rejected)
		rejBytes, _ := json.Marshal(rejected)
		reqRej := httptest.NewRequest(http.MethodPost, "/api/wallet/webhook/jazzcash", bytes.NewReader(rejBytes))
		respRej, _ := app.Test(reqRej, 5000)
		respRej.Body.Close()
		if respRej.StatusCode != http.StatusBadRequest {
			t.Errorf("expected 400 for rejected payment, got %d", respRej.StatusCode)
		}

		// Valid verified success replayed 20 times -> exactly 1 credit (+100,000 paisa => 150,000 total)
		valid := JazzCashRawCallback{
			TxnRefNo:        "JC-VERIFIED-20X",
			Amount:          "100000", // 1000 PKR
			ResponseCode:    "000",
			ResponseMessage: "Transaction Approved",
			BillReference:   studentID.String(),
			TxnDateTime:     "20261205121700",
		}
		valid.SecureHash = adapter.ComputeWebhookSignature(valid)
		validBytes, _ := json.Marshal(valid)

		var firstTxID string
		for i := 0; i < 20; i++ {
			req := httptest.NewRequest(http.MethodPost, "/api/wallet/webhook/jazzcash", bytes.NewReader(validBytes))
			resp, err := app.Test(req, 5000)
			if err != nil {
				t.Fatalf("webhook replay %d failed: %v", i, err)
			}
			if resp.StatusCode != http.StatusOK {
				b, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				t.Fatalf("webhook replay %d status %d: %s", i, resp.StatusCode, string(b))
			}
			var res TopUpResponse
			_ = json.NewDecoder(resp.Body).Decode(&res)
			resp.Body.Close()
			if i == 0 {
				firstTxID = res.TransactionID
				if res.AlreadyPosted {
					t.Errorf("expected AlreadyPosted=false on first webhook")
				}
			} else {
				if !res.AlreadyPosted || res.TransactionID != firstTxID {
					t.Errorf("replay %d expected AlreadyPosted=true tx=%s, got %+v", i, firstTxID, res)
				}
			}
		}

		bal, err := svc.GetUserWalletBalance(ctx, studentID)
		if err != nil {
			t.Fatalf("balance check failed: %v", err)
		}
		if bal.Balance != 150000 {
			t.Errorf("expected final balance 150000 paisa (50000 cashier + 100000 JazzCash), got %d", bal.Balance)
		}
	})
}
