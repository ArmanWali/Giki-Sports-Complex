package event

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"giki-sports-backend/internal/database"
	"giki-sports-backend/internal/wallet"
)

// ReadRepository provides read-only queries for campus events and blockouts.
type ReadRepository interface {
	ListEvents(ctx context.Context) ([]Event, error)
}

// TxRepository provides transaction-bound operations for atomic event blockouts and refunds.
type TxRepository interface {
	LockFacility(ctx context.Context, facilityID uuid.UUID) (name string, slug string, err error)
	HasOverlappingActiveBlockout(ctx context.Context, facilityID uuid.UUID, startTime, endTime time.Time) (bool, error)
	InsertEvent(ctx context.Context, e *Event) error
	InsertBlockout(ctx context.Context, b *EventBlockout) error
	LockOverlappingSlots(ctx context.Context, facilityID uuid.UUID, startTime, endTime time.Time) ([]ConflictingSlot, error)
	LockActiveBookingForSlot(ctx context.Context, slotID uuid.UUID) (*ConflictingBooking, error)
	MarkBookingCancelled(ctx context.Context, bookingID, adminID uuid.UUID, reason string, refundTxID uuid.UUID, now time.Time) error
	MarkSlotBlocked(ctx context.Context, slotID uuid.UUID) error
	UpdateBlockoutCancelledCount(ctx context.Context, blockoutID uuid.UUID, count int) error
	LockEventForUpdate(ctx context.Context, eventID uuid.UUID) (*Event, error)
	CancelEventAndBlockouts(ctx context.Context, eventID uuid.UUID, now time.Time) ([]EventBlockout, error)
	ReleaseUnblockedSlots(ctx context.Context, facilityID uuid.UUID, startTime, endTime time.Time) (int, error)
	RefundBooking(ctx context.Context, userID uuid.UUID, bookingID uuid.UUID, amountPaisa int64, eventTitle string) (uuid.UUID, error)
	RecordAuditLog(ctx context.Context, actorID uuid.UUID, action, targetType string, targetID uuid.UUID, details map[string]any) error
}

// UnitOfWork executes transactional event operations inside a single database transaction.
type UnitOfWork interface {
	Execute(ctx context.Context, fn func(tx TxRepository) error) error
}

// PostgresReadRepository implements ReadRepository using pgxpool.
type PostgresReadRepository struct {
	pool *pgxpool.Pool
}

// NewRepository constructs a PostgresReadRepository.
func NewRepository(pool *pgxpool.Pool) *PostgresReadRepository {
	return &PostgresReadRepository{pool: pool}
}

// ListEvents retrieves all events ordered by creation time descending, along with their blockouts.
func (r *PostgresReadRepository) ListEvents(ctx context.Context) ([]Event, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, title, description, organizer_id, status, created_at, updated_at
		FROM giki_sports.events
		ORDER BY created_at DESC;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to list events: %w", err)
	}
	defer rows.Close()

	events := make([]Event, 0)
	indexByID := make(map[uuid.UUID]int)
	for rows.Next() {
		var e Event
		var status string
		if err := rows.Scan(&e.ID, &e.Title, &e.Description, &e.OrganizerID, &status, &e.CreatedAt, &e.UpdatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan event: %w", err)
		}
		e.Status = EventStatus(status)
		e.Blockouts = make([]EventBlockout, 0)
		indexByID[e.ID] = len(events)
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating events: %w", err)
	}

	if len(events) == 0 {
		return events, nil
	}

	bRows, err := r.pool.Query(ctx, `
		SELECT
			b.id,
			b.event_id,
			b.facility_id,
			f.name,
			f.slug,
			b.start_time,
			b.end_time,
			b.status,
			b.cancelled_bookings_count,
			b.created_at,
			b.updated_at
		FROM giki_sports.event_blockouts b
		JOIN giki_sports.facilities f ON f.id = b.facility_id
		ORDER BY b.start_time ASC;
	`)
	if err != nil {
		return nil, fmt.Errorf("failed to list event blockouts: %w", err)
	}
	defer bRows.Close()

	for bRows.Next() {
		var b EventBlockout
		var status string
		if err := bRows.Scan(
			&b.ID,
			&b.EventID,
			&b.FacilityID,
			&b.FacilityName,
			&b.FacilitySlug,
			&b.StartTime,
			&b.EndTime,
			&status,
			&b.CancelledBookingsCount,
			&b.CreatedAt,
			&b.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan event blockout: %w", err)
		}
		b.Status = BlockoutStatus(status)
		if idx, ok := indexByID[b.EventID]; ok {
			events[idx].Blockouts = append(events[idx].Blockouts, b)
		}
	}
	if err := bRows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating event blockouts: %w", err)
	}

	return events, nil
}

// PostgresUnitOfWork coordinates single-transaction execution for event creation and cancellation.
type PostgresUnitOfWork struct {
	pool      *pgxpool.Pool
	walletSvc *wallet.Service
}

// NewUnitOfWork constructs a PostgresUnitOfWork.
func NewUnitOfWork(pool *pgxpool.Pool, walletSvc *wallet.Service) *PostgresUnitOfWork {
	return &PostgresUnitOfWork{pool: pool, walletSvc: walletSvc}
}

// Execute runs fn inside a PostgreSQL transaction and rolls back on error or panic.
func (u *PostgresUnitOfWork) Execute(ctx context.Context, fn func(tx TxRepository) error) error {
	tx, err := u.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin event transaction: %w", err)
	}
	defer database.RollbackUnlessCommitted(ctx, tx, "event.PostgresUnitOfWork.Execute")

	repo := &postgresTxRepository{tx: tx, walletSvc: u.walletSvc}
	if err := fn(repo); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit event transaction: %w", err)
	}
	return nil
}

type postgresTxRepository struct {
	tx        pgx.Tx
	walletSvc *wallet.Service
}

func (r *postgresTxRepository) LockFacility(ctx context.Context, facilityID uuid.UUID) (string, string, error) {
	var name, slug string
	err := r.tx.QueryRow(ctx, `
		SELECT name, slug
		FROM giki_sports.facilities
		WHERE id = $1
		FOR UPDATE;
	`, facilityID).Scan(&name, &slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", "", ErrFacilityNotFound
		}
		return "", "", fmt.Errorf("failed to lock facility %s: %w", facilityID, err)
	}
	return name, slug, nil
}

func (r *postgresTxRepository) HasOverlappingActiveBlockout(ctx context.Context, facilityID uuid.UUID, startTime, endTime time.Time) (bool, error) {
	var exists bool
	err := r.tx.QueryRow(ctx, `
		SELECT EXISTS(
			SELECT 1
			FROM giki_sports.event_blockouts
			WHERE facility_id = $1
			  AND status = 'ACTIVE'
			  AND start_time < $3
			  AND end_time > $2
		);
	`, facilityID, startTime, endTime).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("failed to check overlapping event blockouts: %w", err)
	}
	return exists, nil
}

func (r *postgresTxRepository) InsertEvent(ctx context.Context, e *Event) error {
	if e.ID == uuid.Nil {
		e.ID = uuid.New()
	}
	err := r.tx.QueryRow(ctx, `
		INSERT INTO giki_sports.events (id, title, description, organizer_id, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, now(), now())
		RETURNING created_at, updated_at;
	`, e.ID, e.Title, e.Description, e.OrganizerID, string(e.Status)).Scan(&e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert event: %w", err)
	}
	return nil
}

func (r *postgresTxRepository) InsertBlockout(ctx context.Context, b *EventBlockout) error {
	if b.ID == uuid.Nil {
		b.ID = uuid.New()
	}
	err := r.tx.QueryRow(ctx, `
		INSERT INTO giki_sports.event_blockouts (
			id, event_id, facility_id, start_time, end_time, status, cancelled_bookings_count, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, now(), now())
		RETURNING created_at, updated_at;
	`, b.ID, b.EventID, b.FacilityID, b.StartTime.UTC(), b.EndTime.UTC(), string(b.Status), b.CancelledBookingsCount).Scan(&b.CreatedAt, &b.UpdatedAt)
	if err != nil {
		return fmt.Errorf("failed to insert event blockout: %w", err)
	}
	return nil
}

func (r *postgresTxRepository) LockOverlappingSlots(ctx context.Context, facilityID uuid.UUID, startTime, endTime time.Time) ([]ConflictingSlot, error) {
	rows, err := r.tx.Query(ctx, `
		SELECT id, status
		FROM giki_sports.padel_slots
		WHERE facility_id = $1
		  AND start_time < $3
		  AND end_time > $2
		ORDER BY start_time ASC
		FOR UPDATE;
	`, facilityID, startTime, endTime)
	if err != nil {
		return nil, fmt.Errorf("failed to lock overlapping slots: %w", err)
	}
	defer rows.Close()

	var slots []ConflictingSlot
	for rows.Next() {
		var s ConflictingSlot
		if err := rows.Scan(&s.ID, &s.Status); err != nil {
			return nil, fmt.Errorf("failed to scan overlapping slot: %w", err)
		}
		slots = append(slots, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating overlapping slots: %w", err)
	}
	return slots, nil
}

func (r *postgresTxRepository) LockActiveBookingForSlot(ctx context.Context, slotID uuid.UUID) (*ConflictingBooking, error) {
	var b ConflictingBooking
	err := r.tx.QueryRow(ctx, `
		SELECT id, slot_id, user_id, status, fee_paisa
		FROM giki_sports.padel_bookings
		WHERE slot_id = $1
		  AND status IN ('CONFIRMED', 'CHECKED_IN')
		FOR UPDATE;
	`, slotID).Scan(&b.ID, &b.SlotID, &b.UserID, &b.Status, &b.FeePaisa)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to lock active booking for slot %s: %w", slotID, err)
	}
	return &b, nil
}

func (r *postgresTxRepository) MarkBookingCancelled(ctx context.Context, bookingID, adminID uuid.UUID, reason string, refundTxID uuid.UUID, now time.Time) error {
	tag, err := r.tx.Exec(ctx, `
		UPDATE giki_sports.padel_bookings
		SET
			status = 'CANCELLED',
			cancelled_at = GREATEST($5, created_at),
			cancelled_by = $2,
			cancellation_reason = $3,
			refund_transaction_id = $4,
			updated_at = GREATEST($5, created_at)
		WHERE id = $1 AND status = 'CONFIRMED';
	`, bookingID, adminID, reason, refundTxID, now.UTC())
	if err != nil {
		return fmt.Errorf("failed to cancel conflicting booking %s: %w", bookingID, err)
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("conflicting booking %s could not be cancelled", bookingID)
	}
	return nil
}

func (r *postgresTxRepository) MarkSlotBlocked(ctx context.Context, slotID uuid.UUID) error {
	_, err := r.tx.Exec(ctx, `
		UPDATE giki_sports.padel_slots
		SET
			status = 'BLOCKED',
			holder_id = NULL,
			hold_expires_at = NULL,
			updated_at = GREATEST(now(), created_at)
		WHERE id = $1;
	`, slotID)
	if err != nil {
		return fmt.Errorf("failed to block slot %s: %w", slotID, err)
	}
	return nil
}

func (r *postgresTxRepository) UpdateBlockoutCancelledCount(ctx context.Context, blockoutID uuid.UUID, count int) error {
	_, err := r.tx.Exec(ctx, `
		UPDATE giki_sports.event_blockouts
		SET cancelled_bookings_count = $2, updated_at = GREATEST(now(), created_at)
		WHERE id = $1;
	`, blockoutID, count)
	if err != nil {
		return fmt.Errorf("failed to update blockout cancelled count: %w", err)
	}
	return nil
}

func (r *postgresTxRepository) LockEventForUpdate(ctx context.Context, eventID uuid.UUID) (*Event, error) {
	var e Event
	var status string
	err := r.tx.QueryRow(ctx, `
		SELECT id, title, description, organizer_id, status, created_at, updated_at
		FROM giki_sports.events
		WHERE id = $1
		FOR UPDATE;
	`, eventID).Scan(&e.ID, &e.Title, &e.Description, &e.OrganizerID, &status, &e.CreatedAt, &e.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrEventNotFound
		}
		return nil, fmt.Errorf("failed to lock event %s: %w", eventID, err)
	}
	e.Status = EventStatus(status)
	return &e, nil
}

func (r *postgresTxRepository) CancelEventAndBlockouts(ctx context.Context, eventID uuid.UUID, now time.Time) ([]EventBlockout, error) {
	if _, err := r.tx.Exec(ctx, `
		UPDATE giki_sports.events
		SET status = 'CANCELLED', updated_at = GREATEST($2, created_at)
		WHERE id = $1;
	`, eventID, now.UTC()); err != nil {
		return nil, fmt.Errorf("failed to cancel event %s: %w", eventID, err)
	}

	rows, err := r.tx.Query(ctx, `
		UPDATE giki_sports.event_blockouts b
		SET status = 'CANCELLED', updated_at = GREATEST($2, b.created_at)
		FROM giki_sports.facilities f
		WHERE b.event_id = $1 AND b.status = 'ACTIVE' AND f.id = b.facility_id
		RETURNING b.id, b.event_id, b.facility_id, f.name, f.slug, b.start_time, b.end_time, b.status, b.cancelled_bookings_count, b.created_at, b.updated_at;
	`, eventID, now.UTC())
	if err != nil {
		return nil, fmt.Errorf("failed to cancel event blockouts for %s: %w", eventID, err)
	}
	defer rows.Close()

	var cancelled []EventBlockout
	for rows.Next() {
		var b EventBlockout
		var status string
		if err := rows.Scan(
			&b.ID,
			&b.EventID,
			&b.FacilityID,
			&b.FacilityName,
			&b.FacilitySlug,
			&b.StartTime,
			&b.EndTime,
			&status,
			&b.CancelledBookingsCount,
			&b.CreatedAt,
			&b.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed scanning cancelled blockout: %w", err)
		}
		b.Status = BlockoutStatus(status)
		cancelled = append(cancelled, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed iterating cancelled blockouts: %w", err)
	}
	return cancelled, nil
}

func (r *postgresTxRepository) ReleaseUnblockedSlots(ctx context.Context, facilityID uuid.UUID, startTime, endTime time.Time) (int, error) {
	tag, err := r.tx.Exec(ctx, `
		UPDATE giki_sports.padel_slots s
		SET status = 'AVAILABLE', holder_id = NULL, hold_expires_at = NULL, updated_at = GREATEST(now(), s.created_at)
		WHERE s.facility_id = $1
		  AND s.status = 'BLOCKED'
		  AND s.start_time < $3
		  AND s.end_time > $2
		  AND NOT EXISTS (
			SELECT 1
			FROM giki_sports.event_blockouts eb
			WHERE eb.facility_id = s.facility_id
			  AND eb.status = 'ACTIVE'
			  AND eb.start_time < s.end_time
			  AND eb.end_time > s.start_time
		  );
	`, facilityID, startTime, endTime)
	if err != nil {
		return 0, fmt.Errorf("failed to release unblocked slots: %w", err)
	}
	return int(tag.RowsAffected()), nil
}

func (r *postgresTxRepository) RefundBooking(ctx context.Context, userID uuid.UUID, bookingID uuid.UUID, amountPaisa int64, eventTitle string) (uuid.UUID, error) {
	if r.walletSvc == nil {
		return uuid.Nil, errors.New("wallet service is uninitialized")
	}
	sysWalletID, err := r.walletSvc.FindOrCreateSystemWalletTx(ctx, r.tx, "Sports Revenue", wallet.WalletTypeRevenue, "PKR")
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to resolve system revenue wallet: %w", err)
	}
	userWalletID, err := r.walletSvc.FindPersonalWalletTx(ctx, r.tx, userID)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to resolve user personal wallet: %w", err)
	}

	postRes, err := r.walletSvc.PostTransactionTx(ctx, r.tx, wallet.TransferParams{
		SenderWalletID:   sysWalletID,
		ReceiverWalletID: userWalletID,
		Amount:           amountPaisa,
		Type:             "PADEL_REFUND",
		ReferenceID:      fmt.Sprintf("padel_refund:%s", bookingID.String()),
		Description:      fmt.Sprintf("100%% refund for event blockout (%s) on booking %s", eventTitle, bookingID.String()),
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to post event refund transfer: %w", err)
	}
	return postRes.TransactionID, nil
}

func (r *postgresTxRepository) RecordAuditLog(ctx context.Context, actorID uuid.UUID, action, targetType string, targetID uuid.UUID, details map[string]any) error {
	detailsJSON, err := json.Marshal(details)
	if err != nil {
		return fmt.Errorf("failed to marshal event audit details: %w", err)
	}
	_, err = r.tx.Exec(ctx, `
		INSERT INTO giki_sports.audit_logs (
			actor_id, action, target_type, target_id, details, status, created_at
		) VALUES (
			$1, $2, $3, $4, $5, 'SUCCESS', now()
		);
	`, actorID, action, targetType, targetID, detailsJSON)
	if err != nil {
		return fmt.Errorf("failed to record event audit log: %w", err)
	}
	return nil
}
