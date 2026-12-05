package event

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// Service orchestrates university sports event scheduling and atomic facility blockouts (FR-08, R-08).
type Service struct {
	readRepo          ReadRepository
	uow               UnitOfWork
	failRefundForTest bool
}

// NewService constructs an Event Service.
func NewService(readRepo ReadRepository, uow UnitOfWork) *Service {
	return &Service{readRepo: readRepo, uow: uow}
}

// SetFailRefundForTest enables fault injection during booking refund processing (TC-FR-08).
func (s *Service) SetFailRefundForTest(enabled bool) {
	s.failRefundForTest = enabled
}

// ListEvents returns all campus events and their facility blockouts.
func (s *Service) ListEvents(ctx context.Context) ([]EventDTO, error) {
	if s.readRepo == nil {
		return nil, fmt.Errorf("read repository is uninitialized")
	}
	events, err := s.readRepo.ListEvents(ctx)
	if err != nil {
		return nil, err
	}
	dtos := make([]EventDTO, 0, len(events))
	for _, e := range events {
		dtos = append(dtos, toEventDTO(e))
	}
	return dtos, nil
}

// CreateEventWithBlockout creates an event and facility blockout, blocks overlapping slots,
// and atomically cancels and 100% refunds conflicting CONFIRMED bookings within one transaction.
func (s *Service) CreateEventWithBlockout(ctx context.Context, organizerID uuid.UUID, req CreateEventRequest) (*CreateEventResponse, error) {
	if organizerID == uuid.Nil {
		return nil, fmt.Errorf("%w: organizer ID is required", ErrInvalidInput)
	}
	title := strings.TrimSpace(req.Title)
	if title == "" || len(title) > 200 {
		return nil, fmt.Errorf("%w: title must be between 1 and 200 characters", ErrInvalidInput)
	}
	facID, err := uuid.Parse(strings.TrimSpace(req.FacilityID))
	if err != nil || facID == uuid.Nil {
		return nil, fmt.Errorf("%w: invalid facilityId", ErrInvalidInput)
	}
	startTime, err := parseTimestamp(req.StartTime)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid startTime", ErrInvalidInput)
	}
	endTime, err := parseTimestamp(req.EndTime)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid endTime", ErrInvalidInput)
	}
	if !endTime.After(startTime) {
		return nil, ErrInvalidTimeRange
	}
	if s.uow == nil {
		return nil, fmt.Errorf("unit of work is uninitialized")
	}

	var result *CreateEventResponse
	err = s.uow.Execute(ctx, func(tx TxRepository) error {
		facName, facSlug, err := tx.LockFacility(ctx, facID)
		if err != nil {
			return err
		}

		overlaps, err := tx.HasOverlappingActiveBlockout(ctx, facID, startTime, endTime)
		if err != nil {
			return err
		}
		if overlaps {
			return ErrBlockoutConflict
		}

		ev := Event{
			ID:          uuid.New(),
			Title:       title,
			Description: strings.TrimSpace(req.Description),
			OrganizerID: organizerID,
			Status:      EventStatusConfirmed,
		}
		if err := tx.InsertEvent(ctx, &ev); err != nil {
			return err
		}

		blockout := EventBlockout{
			ID:           uuid.New(),
			EventID:      ev.ID,
			FacilityID:   facID,
			FacilityName: facName,
			FacilitySlug: facSlug,
			StartTime:    startTime,
			EndTime:      endTime,
			Status:       BlockoutStatusActive,
		}
		if err := tx.InsertBlockout(ctx, &blockout); err != nil {
			return err
		}

		slots, err := tx.LockOverlappingSlots(ctx, facID, startTime, endTime)
		if err != nil {
			return err
		}

		now := time.Now().UTC()
		reason := fmt.Sprintf("Cancelled due to university event: %s", title)
		refundTxIDs := make([]string, 0)
		blockedCount := 0

		for _, slot := range slots {
			booking, err := tx.LockActiveBookingForSlot(ctx, slot.ID)
			if err != nil {
				return err
			}
			if booking != nil {
				if booking.Status == "CHECKED_IN" {
					return ErrCheckedInBookingConflict
				}
				if s.failRefundForTest {
					return ErrRefundInjection
				}
				refundTxID, err := tx.RefundBooking(ctx, booking.UserID, booking.ID, booking.FeePaisa, title)
				if err != nil {
					return err
				}
				if err := tx.MarkBookingCancelled(ctx, booking.ID, organizerID, reason, refundTxID, now); err != nil {
					return err
				}
				refundTxIDs = append(refundTxIDs, refundTxID.String())
			}

			if err := tx.MarkSlotBlocked(ctx, slot.ID); err != nil {
				return err
			}
			blockedCount++
		}

		blockout.CancelledBookingsCount = len(refundTxIDs)
		if err := tx.UpdateBlockoutCancelledCount(ctx, blockout.ID, blockout.CancelledBookingsCount); err != nil {
			return err
		}

		if err := tx.RecordAuditLog(ctx, organizerID, "event.create", "event", ev.ID, map[string]any{
			"title":             title,
			"facility_id":       facID.String(),
			"start_time":        startTime.Format(time.RFC3339),
			"end_time":          endTime.Format(time.RFC3339),
			"blocked_slots":     blockedCount,
			"refunded_bookings": len(refundTxIDs),
		}); err != nil {
			return err
		}

		ev.Blockouts = []EventBlockout{blockout}
		result = &CreateEventResponse{
			Event:                 toEventDTO(ev),
			RefundedBookingsCount: len(refundTxIDs),
			BlockedSlotsCount:     blockedCount,
			RefundTransactionIDs:  refundTxIDs,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

// CancelEvent cancels an active event and restores blocked slots when no other active blockout covers them.
func (s *Service) CancelEvent(ctx context.Context, eventID, adminID uuid.UUID, req CancelEventRequest) (*EventDTO, error) {
	if eventID == uuid.Nil {
		return nil, ErrEventNotFound
	}
	if adminID == uuid.Nil {
		return nil, fmt.Errorf("%w: admin ID is required", ErrInvalidInput)
	}
	if s.uow == nil {
		return nil, fmt.Errorf("unit of work is uninitialized")
	}

	var dto *EventDTO
	err := s.uow.Execute(ctx, func(tx TxRepository) error {
		ev, err := tx.LockEventForUpdate(ctx, eventID)
		if err != nil {
			return err
		}
		if ev.Status == EventStatusCancelled {
			return ErrEventAlreadyCancelled
		}

		now := time.Now().UTC()
		cancelledBlockouts, err := tx.CancelEventAndBlockouts(ctx, eventID, now)
		if err != nil {
			return err
		}

		releasedTotal := 0
		for _, b := range cancelledBlockouts {
			released, err := tx.ReleaseUnblockedSlots(ctx, b.FacilityID, b.StartTime, b.EndTime)
			if err != nil {
				return err
			}
			releasedTotal += released
		}

		reason := strings.TrimSpace(req.Reason)
		if reason == "" {
			reason = "Cancelled by administrator"
		}
		if err := tx.RecordAuditLog(ctx, adminID, "event.cancel", "event", eventID, map[string]any{
			"reason":         reason,
			"released_slots": releasedTotal,
		}); err != nil {
			return err
		}

		ev.Status = EventStatusCancelled
		ev.Blockouts = cancelledBlockouts
		mapped := toEventDTO(*ev)
		dto = &mapped
		return nil
	})
	if err != nil {
		return nil, err
	}
	return dto, nil
}

func parseTimestamp(raw string) (time.Time, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return time.Time{}, ErrInvalidInput
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02T15:04:05"} {
		if t, err := time.Parse(layout, trimmed); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, ErrInvalidInput
}
