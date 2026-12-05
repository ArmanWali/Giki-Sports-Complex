package event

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
)

type mockReadRepo struct {
	events []Event
	err    error
}

func (m *mockReadRepo) ListEvents(ctx context.Context) ([]Event, error) {
	return m.events, m.err
}

type mockTxRepo struct {
	facilityName       string
	facilitySlug       string
	lockFacilityErr    error
	hasOverlap         bool
	overlapErr         error
	overlappingSlots   []ConflictingSlot
	activeBookings     map[uuid.UUID]*ConflictingBooking
	cancelledBookings  []uuid.UUID
	blockedSlots       []uuid.UUID
	releasedWindows    int
	refundFailOnCall   int
	refundCallCount    int
	auditActions       []string
	lockedEvent        *Event
	lockEventErr       error
	cancelledBlockouts []EventBlockout
}

func (m *mockTxRepo) LockFacility(ctx context.Context, facilityID uuid.UUID) (string, string, error) {
	if m.lockFacilityErr != nil {
		return "", "", m.lockFacilityErr
	}
	return m.facilityName, m.facilitySlug, nil
}

func (m *mockTxRepo) HasOverlappingActiveBlockout(ctx context.Context, facilityID uuid.UUID, startTime, endTime time.Time) (bool, error) {
	return m.hasOverlap, m.overlapErr
}

func (m *mockTxRepo) InsertEvent(ctx context.Context, e *Event) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	e.CreatedAt = time.Now().UTC()
	e.UpdatedAt = e.CreatedAt
	return nil
}

func (m *mockTxRepo) InsertBlockout(ctx context.Context, b *EventBlockout) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	b.CreatedAt = time.Now().UTC()
	b.UpdatedAt = b.CreatedAt
	return nil
}

func (m *mockTxRepo) LockOverlappingSlots(ctx context.Context, facilityID uuid.UUID, startTime, endTime time.Time) ([]ConflictingSlot, error) {
	return m.overlappingSlots, nil
}

func (m *mockTxRepo) LockActiveBookingForSlot(ctx context.Context, slotID uuid.UUID) (*ConflictingBooking, error) {
	if b, ok := m.activeBookings[slotID]; ok {
		return b, nil
	}
	return nil, nil
}

func (m *mockTxRepo) MarkBookingCancelled(ctx context.Context, bookingID, adminID uuid.UUID, reason string, refundTxID uuid.UUID, now time.Time) error {
	m.cancelledBookings = append(m.cancelledBookings, bookingID)
	return nil
}

func (m *mockTxRepo) MarkSlotBlocked(ctx context.Context, slotID uuid.UUID) error {
	m.blockedSlots = append(m.blockedSlots, slotID)
	return nil
}

func (m *mockTxRepo) UpdateBlockoutCancelledCount(ctx context.Context, blockoutID uuid.UUID, count int) error {
	return nil
}

func (m *mockTxRepo) LockEventForUpdate(ctx context.Context, eventID uuid.UUID) (*Event, error) {
	if m.lockEventErr != nil {
		return nil, m.lockEventErr
	}
	if m.lockedEvent == nil {
		return nil, ErrEventNotFound
	}
	return m.lockedEvent, nil
}

func (m *mockTxRepo) CancelEventAndBlockouts(ctx context.Context, eventID uuid.UUID, now time.Time) ([]EventBlockout, error) {
	return m.cancelledBlockouts, nil
}

func (m *mockTxRepo) ReleaseUnblockedSlots(ctx context.Context, facilityID uuid.UUID, startTime, endTime time.Time) (int, error) {
	m.releasedWindows++
	return 1, nil
}

func (m *mockTxRepo) RefundBooking(ctx context.Context, userID uuid.UUID, bookingID uuid.UUID, amountPaisa int64, eventTitle string) (uuid.UUID, error) {
	m.refundCallCount++
	if m.refundFailOnCall > 0 && m.refundCallCount >= m.refundFailOnCall {
		return uuid.Nil, errors.New("injected refund failure")
	}
	return uuid.New(), nil
}

func (m *mockTxRepo) RecordAuditLog(ctx context.Context, actorID uuid.UUID, action, targetType string, targetID uuid.UUID, details map[string]any) error {
	m.auditActions = append(m.auditActions, action)
	return nil
}

type mockUoW struct {
	tx         *mockTxRepo
	committed  bool
	rolledBack bool
}

func (u *mockUoW) Execute(ctx context.Context, fn func(tx TxRepository) error) error {
	err := fn(u.tx)
	if err != nil {
		u.rolledBack = true
		return err
	}
	u.committed = true
	return nil
}

func TestService_CreateEventWithBlockout_ValidationAndConflicts(t *testing.T) {
	facID := uuid.New()
	adminID := uuid.New()
	start := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	end := start.Add(2 * time.Hour)

	t.Run("rejects empty title, invalid facility, and inverted time range", func(t *testing.T) {
		svc := NewService(&mockReadRepo{}, &mockUoW{tx: &mockTxRepo{}})

		if _, err := svc.CreateEventWithBlockout(context.Background(), adminID, CreateEventRequest{
			Title:      "   ",
			FacilityID: facID.String(),
			StartTime:  start.Format(time.RFC3339),
			EndTime:    end.Format(time.RFC3339),
		}); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for blank title, got %v", err)
		}

		if _, err := svc.CreateEventWithBlockout(context.Background(), adminID, CreateEventRequest{
			Title:      "Inter-Hostel Cup",
			FacilityID: "not-a-uuid",
			StartTime:  start.Format(time.RFC3339),
			EndTime:    end.Format(time.RFC3339),
		}); !errors.Is(err, ErrInvalidInput) {
			t.Errorf("expected ErrInvalidInput for bad facility ID, got %v", err)
		}

		if _, err := svc.CreateEventWithBlockout(context.Background(), adminID, CreateEventRequest{
			Title:      "Inter-Hostel Cup",
			FacilityID: facID.String(),
			StartTime:  end.Format(time.RFC3339),
			EndTime:    start.Format(time.RFC3339),
		}); !errors.Is(err, ErrInvalidTimeRange) {
			t.Errorf("expected ErrInvalidTimeRange, got %v", err)
		}
	})

	t.Run("rejects overlapping active blockout with ErrBlockoutConflict", func(t *testing.T) {
		uow := &mockUoW{tx: &mockTxRepo{
			facilityName: "Padel Court 1",
			facilitySlug: "padel-court-1",
			hasOverlap:   true,
		}}
		svc := NewService(&mockReadRepo{}, uow)

		_, err := svc.CreateEventWithBlockout(context.Background(), adminID, CreateEventRequest{
			Title:      "Annual Tournament",
			FacilityID: facID.String(),
			StartTime:  start.Format(time.RFC3339),
			EndTime:    end.Format(time.RFC3339),
		})
		if !errors.Is(err, ErrBlockoutConflict) {
			t.Fatalf("expected ErrBlockoutConflict, got %v", err)
		}
		if !uow.rolledBack || uow.committed {
			t.Errorf("expected transaction rollback on overlap conflict")
		}
	})

	t.Run("rejects blockout when a conflicting booking is already CHECKED_IN", func(t *testing.T) {
		slotID := uuid.New()
		uow := &mockUoW{tx: &mockTxRepo{
			facilityName: "Padel Court 1",
			facilitySlug: "padel-court-1",
			overlappingSlots: []ConflictingSlot{
				{ID: slotID, Status: "BOOKED"},
			},
			activeBookings: map[uuid.UUID]*ConflictingBooking{
				slotID: {ID: uuid.New(), SlotID: slotID, UserID: uuid.New(), Status: "CHECKED_IN", FeePaisa: 100000},
			},
		}}
		svc := NewService(&mockReadRepo{}, uow)

		_, err := svc.CreateEventWithBlockout(context.Background(), adminID, CreateEventRequest{
			Title:      "Sudden Event",
			FacilityID: facID.String(),
			StartTime:  start.Format(time.RFC3339),
			EndTime:    end.Format(time.RFC3339),
		})
		if !errors.Is(err, ErrCheckedInBookingConflict) {
			t.Fatalf("expected ErrCheckedInBookingConflict, got %v", err)
		}
		if !uow.rolledBack {
			t.Errorf("expected rollback when checked-in booking conflicts")
		}
	})

	t.Run("cancels and refunds conflicting CONFIRMED bookings, blocks slots, and logs audit", func(t *testing.T) {
		slot1 := uuid.New()
		slot2 := uuid.New()
		booking1 := uuid.New()
		uow := &mockUoW{tx: &mockTxRepo{
			facilityName: "Padel Court 1",
			facilitySlug: "padel-court-1",
			overlappingSlots: []ConflictingSlot{
				{ID: slot1, Status: "BOOKED"},
				{ID: slot2, Status: "HELD"},
			},
			activeBookings: map[uuid.UUID]*ConflictingBooking{
				slot1: {ID: booking1, SlotID: slot1, UserID: uuid.New(), Status: "CONFIRMED", FeePaisa: 100000},
			},
		}}
		svc := NewService(&mockReadRepo{}, uow)

		res, err := svc.CreateEventWithBlockout(context.Background(), adminID, CreateEventRequest{
			Title:       "GIKI Open Padel Finals",
			Description: "Main court finals",
			FacilityID:  facID.String(),
			StartTime:   start.Format(time.RFC3339),
			EndTime:     end.Format(time.RFC3339),
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if !uow.committed {
			t.Errorf("expected UoW commit")
		}
		if res.RefundedBookingsCount != 1 || res.BlockedSlotsCount != 2 {
			t.Errorf("unexpected counts: %+v", res)
		}
		if len(uow.tx.cancelledBookings) != 1 || uow.tx.cancelledBookings[0] != booking1 {
			t.Errorf("expected booking1 to be cancelled, got %+v", uow.tx.cancelledBookings)
		}
		if len(uow.tx.blockedSlots) != 2 {
			t.Errorf("expected 2 blocked slots, got %d", len(uow.tx.blockedSlots))
		}
		if len(uow.tx.auditActions) != 1 || uow.tx.auditActions[0] != "event.create" {
			t.Errorf("expected event.create audit log, got %+v", uow.tx.auditActions)
		}
	})

	t.Run("rolls back atomically when refund fails mid-transaction (TC-FR-08)", func(t *testing.T) {
		slot1 := uuid.New()
		uow := &mockUoW{tx: &mockTxRepo{
			facilityName:     "Padel Court 1",
			facilitySlug:     "padel-court-1",
			refundFailOnCall: 1,
			overlappingSlots: []ConflictingSlot{
				{ID: slot1, Status: "BOOKED"},
			},
			activeBookings: map[uuid.UUID]*ConflictingBooking{
				slot1: {ID: uuid.New(), SlotID: slot1, UserID: uuid.New(), Status: "CONFIRMED", FeePaisa: 100000},
			},
		}}
		svc := NewService(&mockReadRepo{}, uow)

		_, err := svc.CreateEventWithBlockout(context.Background(), adminID, CreateEventRequest{
			Title:      "Rollback Verification Event",
			FacilityID: facID.String(),
			StartTime:  start.Format(time.RFC3339),
			EndTime:    end.Format(time.RFC3339),
		})
		if err == nil {
			t.Fatalf("expected error on forced refund failure")
		}
		if !uow.rolledBack || uow.committed {
			t.Errorf("expected full rollback when refund fails")
		}
	})
}

func TestService_CancelEvent(t *testing.T) {
	adminID := uuid.New()
	eventID := uuid.New()
	facID := uuid.New()

	t.Run("rejects already cancelled event", func(t *testing.T) {
		uow := &mockUoW{tx: &mockTxRepo{
			lockedEvent: &Event{ID: eventID, Status: EventStatusCancelled},
		}}
		svc := NewService(&mockReadRepo{}, uow)
		if _, err := svc.CancelEvent(context.Background(), eventID, adminID, CancelEventRequest{}); !errors.Is(err, ErrEventAlreadyCancelled) {
			t.Fatalf("expected ErrEventAlreadyCancelled, got %v", err)
		}
	})

	t.Run("cancels confirmed event, releases slots, and records audit", func(t *testing.T) {
		uow := &mockUoW{tx: &mockTxRepo{
			lockedEvent: &Event{ID: eventID, Title: "Sports Gala", Status: EventStatusConfirmed},
			cancelledBlockouts: []EventBlockout{
				{ID: uuid.New(), EventID: eventID, FacilityID: facID, StartTime: time.Now(), EndTime: time.Now().Add(time.Hour)},
			},
		}}
		svc := NewService(&mockReadRepo{}, uow)
		res, err := svc.CancelEvent(context.Background(), eventID, adminID, CancelEventRequest{Reason: "Weather"})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if res.Status != string(EventStatusCancelled) || uow.tx.releasedWindows != 1 {
			t.Errorf("unexpected cancel result: %+v, releasedWindows=%d", res, uow.tx.releasedWindows)
		}
		if len(uow.tx.auditActions) != 1 || uow.tx.auditActions[0] != "event.cancel" {
			t.Errorf("expected event.cancel audit action, got %+v", uow.tx.auditActions)
		}
	})
}

func TestEventHandler_RoutesAndRBAC(t *testing.T) {
	facID := uuid.New()
	uow := &mockUoW{tx: &mockTxRepo{
		facilityName: "Padel Court 1",
		facilitySlug: "padel-court-1",
	}}
	svc := NewService(&mockReadRepo{
		events: []Event{
			{ID: uuid.New(), Title: "All GIKI Padel", Status: EventStatusConfirmed},
		},
	}, uow)
	handler := NewHandler(svc, 2*time.Second)

	makeApp := func(u *user.User) *fiber.App {
		app := fiber.New()
		api := app.Group("/api")
		allowOrigin := func(c *fiber.Ctx) error { return c.Next() }
		mockAuth := func(c *fiber.Ctx) error {
			if u == nil {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{"error": "unauthorized"})
			}
			authentication.SetPrincipalForTest(c, &authentication.AuthenticatedPrincipal{User: u})
			return c.Next()
		}
		handler.RegisterPublicRoutes(api)
		handler.RegisterAdminRoutes(api, allowOrigin, mockAuth, authentication.RequireAnyRole(user.RoleSportsDirector, user.RoleSuperAdmin))
		return app
	}

	t.Run("GET /api/events is public", func(t *testing.T) {
		app := makeApp(nil)
		resp, err := app.Test(httptest.NewRequest(http.MethodGet, "/api/events", nil))
		if err != nil || resp.StatusCode != http.StatusOK {
			t.Fatalf("expected 200, got %d err=%v", resp.StatusCode, err)
		}
	})

	t.Run("student cannot POST /api/admin/events (403)", func(t *testing.T) {
		app := makeApp(&user.User{ID: uuid.New(), Status: user.StatusActive, Roles: []user.Role{user.RoleStudent}})
		body, _ := json.Marshal(CreateEventRequest{
			Title:      "Unauthorized",
			FacilityID: facID.String(),
			StartTime:  time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
			EndTime:    time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339),
		})
		req := httptest.NewRequest(http.MethodPost, "/api/admin/events", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, _ := app.Test(req)
		if resp.StatusCode != http.StatusForbidden {
			t.Errorf("expected 403, got %d", resp.StatusCode)
		}
	})

	t.Run("sports_director can POST /api/admin/events (201)", func(t *testing.T) {
		app := makeApp(&user.User{ID: uuid.New(), Status: user.StatusActive, Roles: []user.Role{user.RoleSportsDirector}})
		body, _ := json.Marshal(CreateEventRequest{
			Title:      "Founder's Cup",
			FacilityID: facID.String(),
			StartTime:  time.Now().Add(time.Hour).UTC().Format(time.RFC3339),
			EndTime:    time.Now().Add(2 * time.Hour).UTC().Format(time.RFC3339),
		})
		req := httptest.NewRequest(http.MethodPost, "/api/admin/events", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp, _ := app.Test(req)
		if resp.StatusCode != http.StatusCreated {
			t.Errorf("expected 201, got %d", resp.StatusCode)
		}
	})
}
