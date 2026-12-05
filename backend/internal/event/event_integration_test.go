//go:build integration

package event

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"

	"giki-sports-backend/internal/auth"
	"giki-sports-backend/internal/authentication"
	"giki-sports-backend/internal/config"
	"giki-sports-backend/internal/database"
	"giki-sports-backend/internal/padel"
	"giki-sports-backend/internal/session"
	"giki-sports-backend/internal/user"
	"giki-sports-backend/internal/wallet"
)

func setupEventIntegrationTest(t *testing.T) (*pgxpool.Pool, func()) {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("failed to load config: %v", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	maintenanceDB, err := database.NewSQLDB(ctx, cfg.DB)
	if err != nil {
		t.Fatalf("failed to connect to maintenance DB: %v", err)
	}

	dbName := fmt.Sprintf("giki_sports_disposable_event_%d", time.Now().UnixNano())
	if _, err := maintenanceDB.ExecContext(ctx, fmt.Sprintf("CREATE DATABASE %s;", dbName)); err != nil {
		_ = maintenanceDB.Close()
		t.Fatalf("failed to create disposable DB %s: %v", dbName, err)
	}

	dropDB := func() {
		dctx, dcancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer dcancel()
		_, _ = maintenanceDB.ExecContext(dctx, fmt.Sprintf(`
			SELECT pg_terminate_backend(pid)
			FROM pg_stat_activity
			WHERE datname = '%s' AND pid <> pg_backend_pid();`, dbName))
		_, _ = maintenanceDB.ExecContext(dctx, fmt.Sprintf("DROP DATABASE IF EXISTS %s WITH (FORCE);", dbName))
		_ = maintenanceDB.Close()
	}

	dispCfg := cfg.DB
	dispCfg.Name = dbName

	sqlDB, err := database.NewSQLDB(ctx, dispCfg)
	if err != nil {
		dropDB()
		t.Fatalf("failed to connect to disposable sql.DB: %v", err)
	}
	migrationsDir := filepath.Join("..", "..", "migrations")
	runner, err := database.NewMigrationRunnerFromDir(sqlDB, migrationsDir)
	if err != nil {
		_ = sqlDB.Close()
		dropDB()
		t.Fatalf("failed to init migration runner: %v", err)
	}
	if _, err := runner.Up(ctx); err != nil {
		_ = sqlDB.Close()
		dropDB()
		t.Fatalf("failed to apply migrations: %v", err)
	}
	_ = sqlDB.Close()

	pool, err := database.NewPool(ctx, dispCfg)
	if err != nil {
		dropDB()
		t.Fatalf("failed to open pgxpool: %v", err)
	}

	cleanup := func() {
		pool.Close()
		dropDB()
	}
	return pool, cleanup
}

// TestEventBlockout_CancelsAndRefundsConflictingBookings_Integration verifies FR-08 & R-08:
// Creating a facility blockout atomically blocks overlapping slots (clearing holds),
// cancels conflicting CONFIRMED bookings, credits 100% refunds to user wallets,
// writes audit_logs, blocks subsequent hold/checkout, and rejects overlapping blockouts (409).
func TestEventBlockout_CancelsAndRefundsConflictingBookings_Integration(t *testing.T) {
	pool, cleanup := setupEventIntegrationTest(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	walletSvc := wallet.NewService(pool)
	padelRepo := padel.NewRepository(pool)
	padelUoW := padel.NewUnitOfWork(pool, walletSvc)
	padelSvc := padel.NewService(padelRepo, walletSvc, padelUoW)

	eventRepo := NewRepository(pool)
	eventUoW := NewUnitOfWork(pool, walletSvc)
	eventSvc := NewService(eventRepo, eventUoW)

	facID := uuid.New()
	if _, err := pool.Exec(ctx, `
		INSERT INTO giki_sports.facilities (id, slug, name, status)
		VALUES ($1, 'padel-event-court', 'Padel Event Court', 'active');
	`, facID); err != nil {
		t.Fatalf("seed facility: %v", err)
	}

	studentID := uuid.New()
	holderID := uuid.New()
	directorID := uuid.New()
	for _, u := range []struct {
		id    uuid.UUID
		email string
		name  string
	}{
		{studentID, "student.ev@giki.edu.pk", "Student Booked"},
		{holderID, "holder.ev@giki.edu.pk", "Student Holder"},
		{directorID, "director.ev@giki.edu.pk", "Director Organizer"},
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO giki_sports.users (id, email, display_name, password_hash, status)
			VALUES ($1, $2, $3, 'hash', 'active');
		`, u.id, u.email, u.name); err != nil {
			t.Fatalf("seed user %s: %v", u.email, err)
		}
	}

	studentWallet, err := walletSvc.CreateWallet(ctx, &studentID, "Student Wallet", wallet.WalletTypePersonal, "PKR")
	if err != nil {
		t.Fatalf("create student wallet: %v", err)
	}
	clearingWallet, err := walletSvc.CreateWallet(ctx, nil, "Cashier Clearing", wallet.WalletTypeLiability, "PKR")
	if err != nil {
		t.Fatalf("create clearing wallet: %v", err)
	}
	if _, err := walletSvc.PostTransaction(ctx, wallet.TransferParams{
		SenderWalletID:   clearingWallet.ID,
		ReceiverWalletID: studentWallet.ID,
		Amount:           200000,
		Type:             "CASHIER_CASH_TOPUP",
		ReferenceID:      "EV-REC-1",
		Description:      "Initial balance",
	}); err != nil {
		t.Fatalf("fund wallet: %v", err)
	}

	// Create two contiguous padel slots
	slot1Start := time.Now().Add(24 * time.Hour).UTC().Truncate(time.Hour)
	slot1End := slot1Start.Add(time.Hour)
	slot2Start := slot1End
	slot2End := slot2Start.Add(time.Hour)

	slot1ID := uuid.New()
	slot2ID := uuid.New()
	for _, s := range []struct {
		id         uuid.UUID
		start, end time.Time
	}{
		{slot1ID, slot1Start, slot1End},
		{slot2ID, slot2Start, slot2End},
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO giki_sports.padel_slots (id, facility_id, start_time, end_time, status, price_paisa)
			VALUES ($1, $2, $3, $4, 'AVAILABLE', 100000);
		`, s.id, facID, s.start, s.end); err != nil {
			t.Fatalf("seed slot: %v", err)
		}
	}

	// Student books slot1 (balance 200,000 -> 100,000)
	if _, err := padelSvc.HoldSlot(ctx, slot1ID, studentID); err != nil {
		t.Fatalf("hold slot1: %v", err)
	}
	confirm, err := padelSvc.Checkout(ctx, padel.CheckoutRequest{
		SlotID:         slot1ID.String(),
		IdempotencyKey: "ev-checkout-1",
	}, studentID)
	if err != nil {
		t.Fatalf("checkout slot1: %v", err)
	}

	// Holder holds slot2
	if _, err := padelSvc.HoldSlot(ctx, slot2ID, holderID); err != nil {
		t.Fatalf("hold slot2: %v", err)
	}

	// Director creates an event blockout covering both slots
	res, err := eventSvc.CreateEventWithBlockout(ctx, directorID, CreateEventRequest{
		Title:       "All-GIKI Padel Invitational",
		Description: "Annual university tournament",
		FacilityID:  facID.String(),
		StartTime:   slot1Start.Format(time.RFC3339),
		EndTime:     slot2End.Format(time.RFC3339),
	})
	if err != nil {
		t.Fatalf("create event blockout failed: %v", err)
	}
	if res.RefundedBookingsCount != 1 || res.BlockedSlotsCount != 2 {
		t.Fatalf("expected 1 refunded booking and 2 blocked slots, got %+v", res)
	}

	// Student wallet balance must be restored to 200,000 paisa
	bal, err := walletSvc.GetUserWalletBalance(ctx, studentID)
	if err != nil {
		t.Fatalf("balance check: %v", err)
	}
	if bal.Balance != 200000 {
		t.Errorf("expected full refund restoring 200000 paisa, got %d", bal.Balance)
	}

	// Conflicting booking must be CANCELLED with refund_transaction_id
	var bStatus string
	var refundTxID *uuid.UUID
	if err := pool.QueryRow(ctx, `
		SELECT status, refund_transaction_id
		FROM giki_sports.padel_bookings WHERE id = $1;
	`, confirm.BookingID).Scan(&bStatus, &refundTxID); err != nil {
		t.Fatalf("query booking: %v", err)
	}
	if bStatus != "CANCELLED" || refundTxID == nil || *refundTxID == uuid.Nil {
		t.Errorf("expected CANCELLED booking with refund tx, got status=%s tx=%v", bStatus, refundTxID)
	}

	// Stale hold attempt on blocked slot2 must fail (QR-05)
	if _, err := padelSvc.HoldSlot(ctx, slot2ID, studentID); err == nil {
		t.Errorf("expected HoldSlot on blocked slot to fail")
	}

	// Overlapping active blockout must be rejected with ErrBlockoutConflict
	if _, err := eventSvc.CreateEventWithBlockout(ctx, directorID, CreateEventRequest{
		Title:      "Overlapping Event",
		FacilityID: facID.String(),
		StartTime:  slot1Start.Add(30 * time.Minute).Format(time.RFC3339),
		EndTime:    slot2End.Format(time.RFC3339),
	}); !errors.Is(err, ErrBlockoutConflict) {
		t.Errorf("expected ErrBlockoutConflict, got %v", err)
	}

	// Cancelling the event restores BLOCKED slots back to AVAILABLE
	evID := uuid.MustParse(res.Event.ID)
	if _, err := eventSvc.CancelEvent(ctx, evID, directorID, CancelEventRequest{Reason: "Rescheduled"}); err != nil {
		t.Fatalf("cancel event failed: %v", err)
	}
	var slot1Status string
	if err := pool.QueryRow(ctx, `SELECT status FROM giki_sports.padel_slots WHERE id = $1;`, slot1ID).Scan(&slot1Status); err != nil {
		t.Fatalf("query slot1 status: %v", err)
	}
	if slot1Status != "AVAILABLE" {
		t.Errorf("expected slot1 restored to AVAILABLE after event cancel, got %s", slot1Status)
	}
}

// TestEventBlockout_ForcedRefundFailure_AtomicRollback_Integration verifies TC-FR-08:
// Injecting a refund failure mid-transaction must roll back the entire event, blockout,
// slot blocks, booking cancellation, and audit log with zero partial state committed.
func TestEventBlockout_ForcedRefundFailure_AtomicRollback_Integration(t *testing.T) {
	pool, cleanup := setupEventIntegrationTest(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	walletSvc := wallet.NewService(pool)
	padelRepo := padel.NewRepository(pool)
	padelUoW := padel.NewUnitOfWork(pool, walletSvc)
	padelSvc := padel.NewService(padelRepo, walletSvc, padelUoW)

	eventRepo := NewRepository(pool)
	eventUoW := NewUnitOfWork(pool, walletSvc)
	eventSvc := NewService(eventRepo, eventUoW)
	eventSvc.SetFailRefundForTest(true)

	facID := uuid.New()
	_, _ = pool.Exec(ctx, `INSERT INTO giki_sports.facilities (id, slug, name, status) VALUES ($1, 'padel-fi-court', 'Padel FI Court', 'active');`, facID)

	studentID := uuid.New()
	directorID := uuid.New()
	_, _ = pool.Exec(ctx, `INSERT INTO giki_sports.users (id, email, display_name, password_hash, status) VALUES ($1, 's.fi@giki.edu.pk', 'Student FI', 'hash', 'active');`, studentID)
	_, _ = pool.Exec(ctx, `INSERT INTO giki_sports.users (id, email, display_name, password_hash, status) VALUES ($1, 'd.fi@giki.edu.pk', 'Director FI', 'hash', 'active');`, directorID)

	sw, _ := walletSvc.CreateWallet(ctx, &studentID, "Student Wallet", wallet.WalletTypePersonal, "PKR")
	cw, _ := walletSvc.CreateWallet(ctx, nil, "Cashier Clearing", wallet.WalletTypeLiability, "PKR")
	_, _ = walletSvc.PostTransaction(ctx, wallet.TransferParams{
		SenderWalletID: cw.ID, ReceiverWalletID: sw.ID, Amount: 150000, Type: "CASHIER_CASH_TOPUP", ReferenceID: "FI-REC-1", Description: "Fund",
	})

	start := time.Now().Add(48 * time.Hour).UTC().Truncate(time.Hour)
	end := start.Add(time.Hour)
	slotID := uuid.New()
	_, _ = pool.Exec(ctx, `INSERT INTO giki_sports.padel_slots (id, facility_id, start_time, end_time, status, price_paisa) VALUES ($1, $2, $3, $4, 'AVAILABLE', 100000);`, slotID, facID, start, end)

	_, _ = padelSvc.HoldSlot(ctx, slotID, studentID)
	confirm, err := padelSvc.Checkout(ctx, padel.CheckoutRequest{SlotID: slotID.String(), IdempotencyKey: "fi-checkout-1"}, studentID)
	if err != nil {
		t.Fatalf("checkout failed: %v", err)
	}

	// Attempt event blockout with forced refund failure
	_, err = eventSvc.CreateEventWithBlockout(ctx, directorID, CreateEventRequest{
		Title:      "Should Roll Back Completely",
		FacilityID: facID.String(),
		StartTime:  start.Format(time.RFC3339),
		EndTime:    end.Format(time.RFC3339),
	})
	if !errors.Is(err, ErrRefundInjection) {
		t.Fatalf("expected ErrRefundInjection, got %v", err)
	}

	var eventCount, blockoutCount, auditCount int
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM giki_sports.events;`).Scan(&eventCount)
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM giki_sports.event_blockouts;`).Scan(&blockoutCount)
	_ = pool.QueryRow(ctx, `SELECT COUNT(*) FROM giki_sports.audit_logs WHERE action = 'event.create';`).Scan(&auditCount)
	if eventCount != 0 || blockoutCount != 0 || auditCount != 0 {
		t.Errorf("expected 0 committed events/blockouts/audits after rollback, got events=%d blockouts=%d audits=%d", eventCount, blockoutCount, auditCount)
	}

	var slotStatus, bookingStatus string
	_ = pool.QueryRow(ctx, `SELECT status FROM giki_sports.padel_slots WHERE id = $1;`, slotID).Scan(&slotStatus)
	_ = pool.QueryRow(ctx, `SELECT status FROM giki_sports.padel_bookings WHERE id = $1;`, confirm.BookingID).Scan(&bookingStatus)
	if slotStatus != "BOOKED" || bookingStatus != "CONFIRMED" {
		t.Errorf("expected BOOKED slot and CONFIRMED booking preserved, got slot=%s booking=%s", slotStatus, bookingStatus)
	}
}

func TestEventHTTP_RBAC_Integration(t *testing.T) {
	pool, cleanup := setupEventIntegrationTest(t)
	defer cleanup()

	ctx := context.Background()
	walletSvc := wallet.NewService(pool)
	eventRepo := NewRepository(pool)
	eventUoW := NewUnitOfWork(pool, walletSvc)
	eventSvc := NewService(eventRepo, eventUoW)

	userRepo := user.NewRepository(pool)
	sessionRepo := session.NewRepository(pool)
	authService, _ := authentication.NewService(userRepo, sessionRepo)
	authHandler := authentication.NewHandler(authService, config.AuthConfig{
		CookieName:         "giki_session",
		CookiePath:         "/api",
		CookieSameSite:     "Lax",
		TrustedOrigins:     []string{"http://localhost:5173"},
		LoginMaxConcurrent: 4,
		RequestTimeout:     5 * time.Second,
		LoginRateLimit:     50,
		LoginRateWindow:    time.Minute,
	})
	eventHandler := NewHandler(eventSvc, 5*time.Second)

	app := fiber.New()
	api := app.Group("/api")
	authHandler.RegisterRoutes(api)
	eventHandler.RegisterPublicRoutes(api)
	eventHandler.RegisterAdminRoutes(api, authHandler.RequireTrustedOrigin(), authHandler.RequireAuth(), authentication.RequireAnyRole(user.RoleSportsDirector, user.RoleSuperAdmin))

	facID := uuid.New()
	_, _ = pool.Exec(ctx, `INSERT INTO giki_sports.facilities (id, slug, name, status) VALUES ($1, 'main-ground', 'Main Cricket Ground', 'active');`, facID)

	login := func(email string, role user.Role) string {
		uid := uuid.New()
		hash, _ := auth.Hash("SecretPass123!")
		_, _ = pool.Exec(ctx, `INSERT INTO giki_sports.users (id, email, display_name, password_hash) VALUES ($1, $2, $3, $4);`, uid, email, email, hash)
		_, _ = pool.Exec(ctx, `INSERT INTO giki_sports.user_roles (user_id, role) VALUES ($1, $2);`, uid, role)
		req := httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(fmt.Sprintf(`{"email":%q,"password":"SecretPass123!"}`, email)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", "http://localhost:5173")
		resp, _ := app.Test(req, 10000)
		defer resp.Body.Close()
		for _, c := range resp.Cookies() {
			if c.Name == "giki_session" {
				return c.Value
			}
		}
		t.Fatalf("missing session cookie")
		return ""
	}

	studentCookie := login("stu.http@giki.edu.pk", user.RoleStudent)
	directorCookie := login("dir.http@giki.edu.pk", user.RoleSportsDirector)

	start := time.Now().Add(72 * time.Hour).UTC().Truncate(time.Hour)
	end := start.Add(3 * time.Hour)
	payload, _ := json.Marshal(CreateEventRequest{
		Title:      "Convocation Sports Parade",
		FacilityID: facID.String(),
		StartTime:  start.Format(time.RFC3339),
		EndTime:    end.Format(time.RFC3339),
	})

	// Student -> 403
	reqStu := httptest.NewRequest(http.MethodPost, "/api/admin/events", bytes.NewReader(payload))
	reqStu.Header.Set("Content-Type", "application/json")
	reqStu.Header.Set("Origin", "http://localhost:5173")
	reqStu.AddCookie(&http.Cookie{Name: "giki_session", Value: studentCookie})
	respStu, _ := app.Test(reqStu, 5000)
	respStu.Body.Close()
	if respStu.StatusCode != http.StatusForbidden {
		t.Errorf("expected 403 for student, got %d", respStu.StatusCode)
	}

	// Director -> 201
	reqDir := httptest.NewRequest(http.MethodPost, "/api/admin/events", bytes.NewReader(payload))
	reqDir.Header.Set("Content-Type", "application/json")
	reqDir.Header.Set("Origin", "http://localhost:5173")
	reqDir.AddCookie(&http.Cookie{Name: "giki_session", Value: directorCookie})
	respDir, _ := app.Test(reqDir, 5000)
	b, _ := io.ReadAll(respDir.Body)
	respDir.Body.Close()
	if respDir.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 for director, got %d: %s", respDir.StatusCode, string(b))
	}

	// Public GET /api/events -> 200 with created event
	respPub, _ := app.Test(httptest.NewRequest(http.MethodGet, "/api/events", nil), 5000)
	defer respPub.Body.Close()
	if respPub.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 public GET /api/events, got %d", respPub.StatusCode)
	}
}
