//go:build integration

package padel

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"giki-sports-backend/internal/wallet"
)

// TestVerifyTicket_DuplicateCode_RequiresBookingID_Integration covers M3 audit
// finding AUD-02 (reopened CAPA-03). Check-in codes are 4-digit and not unique,
// so two confirmed bookings can share one. A code-only verification must refuse
// to guess (previously QueryRow silently checked in an arbitrary booking) and
// must leave both bookings untouched; supplying the booking ID must still work.
func TestVerifyTicket_DuplicateCode_RequiresBookingID_Integration(t *testing.T) {
	repo, pool, cleanup := setupPadelIntegrationTest(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	walletSvc := wallet.NewService(pool)
	svc := NewService(repo, walletSvc, NewUnitOfWork(pool, walletSvc))

	facID := uuid.MustParse("f0000000-0000-0000-0000-000000000901")
	if _, err := pool.Exec(ctx, `
		INSERT INTO giki_sports.facilities (id, slug, name, status)
		VALUES ($1, 'padel-arena-dup-code', 'Dup Code Arena', 'active');
	`, facID); err != nil {
		t.Fatalf("failed to seed facility: %v", err)
	}

	aliceID := uuid.MustParse("a0000000-0000-0000-0000-000000000901")
	bobID := uuid.MustParse("a0000000-0000-0000-0000-000000000902")
	for _, u := range []struct {
		id          uuid.UUID
		email, role string
	}{
		{aliceID, "alice.dup@example.test", "student"},
		{bobID, "bob.dup@example.test", "sports_director"},
	} {
		if _, err := pool.Exec(ctx, `
			INSERT INTO giki_sports.users (id, email, display_name, password_hash, status)
			VALUES ($1, $2, $2, 'hash', 'active');
		`, u.id, u.email); err != nil {
			t.Fatalf("failed to seed user: %v", err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO giki_sports.user_roles (user_id, role) VALUES ($1, $2);`, u.id, u.role); err != nil {
			t.Fatalf("failed to seed role: %v", err)
		}
	}

	aliceWallet, err := walletSvc.CreateWallet(ctx, &aliceID, "Alice Personal", wallet.WalletTypePersonal, "PKR")
	if err != nil {
		t.Fatalf("failed to create wallet: %v", err)
	}
	clearing, err := walletSvc.CreateWallet(ctx, nil, "Clearing Dup", wallet.WalletTypeLiability, "PKR")
	if err != nil {
		t.Fatalf("failed to create clearing wallet: %v", err)
	}
	if _, err := walletSvc.PostTransaction(ctx, wallet.TransferParams{
		SenderWalletID: clearing.ID, ReceiverWalletID: aliceWallet.ID,
		Amount: 500000, Type: "TOPUP", ReferenceID: "TOPUP-DUP-1",
	}); err != nil {
		t.Fatalf("failed to fund wallet: %v", err)
	}

	// Book two separate slots.
	base := time.Now().Add(3 * time.Hour).UTC().Truncate(time.Hour)
	bookingIDs := make([]uuid.UUID, 0, 2)
	for i := 0; i < 2; i++ {
		slot, err := repo.CreateSlot(ctx, &Slot{
			FacilityID: facID,
			StartTime:  base.Add(time.Duration(i) * time.Hour),
			EndTime:    base.Add(time.Duration(i)*time.Hour + time.Hour),
			Status:     SlotStatusAvailable,
			PricePaisa: 100000,
		})
		if err != nil {
			t.Fatalf("failed to create slot: %v", err)
		}
		if _, err := svc.HoldSlot(ctx, slot.ID, aliceID); err != nil {
			t.Fatalf("failed to hold slot: %v", err)
		}
		conf, err := svc.Checkout(ctx, CheckoutRequest{SlotID: slot.ID.String(), IdempotencyKey: uuid.NewString()}, aliceID)
		if err != nil {
			t.Fatalf("checkout failed: %v", err)
		}
		bookingIDs = append(bookingIDs, uuid.MustParse(conf.BookingID))
	}

	// Inject the collision deterministically.
	const sharedCode = "4242"
	if _, err := pool.Exec(ctx, `UPDATE giki_sports.padel_bookings SET check_in_code = $1 WHERE id = ANY($2);`, sharedCode, bookingIDs); err != nil {
		t.Fatalf("failed to inject duplicate code: %v", err)
	}

	// Code-only verification must refuse to guess.
	_, err = svc.VerifyTicket(ctx, VerifyTicketRequest{CheckInCode: sharedCode}, bobID)
	if !errors.Is(err, ErrAmbiguousCheckInCode) {
		t.Fatalf("expected ErrAmbiguousCheckInCode, got %v", err)
	}

	var checkedIn int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM giki_sports.padel_bookings WHERE id = ANY($1) AND status = 'CHECKED_IN';`, bookingIDs).Scan(&checkedIn); err != nil {
		t.Fatalf("failed to count checked-in bookings: %v", err)
	}
	if checkedIn != 0 {
		t.Fatalf("expected no booking to be checked in after ambiguous code, got %d", checkedIn)
	}

	// Disambiguating with the booking ID checks in exactly that booking.
	resp, err := svc.VerifyTicket(ctx, VerifyTicketRequest{CheckInCode: sharedCode, BookingID: bookingIDs[1].String()}, bobID)
	if err != nil {
		t.Fatalf("verification with booking ID failed: %v", err)
	}
	if resp.BookingID != bookingIDs[1].String() || resp.Status != "CHECKED_IN" {
		t.Fatalf("expected booking %s CHECKED_IN, got %s %s", bookingIDs[1], resp.BookingID, resp.Status)
	}

	// With one of the pair checked in, a code-only lookup is still ambiguous
	// (both rows carry the code), so it must still refuse rather than guess.
	_, err = svc.VerifyTicket(ctx, VerifyTicketRequest{CheckInCode: sharedCode}, bobID)
	if !errors.Is(err, ErrAmbiguousCheckInCode) {
		t.Fatalf("expected ErrAmbiguousCheckInCode on second code-only attempt, got %v", err)
	}
}
