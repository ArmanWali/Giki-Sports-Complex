package event

import (
	"time"

	"github.com/google/uuid"
)

// EventStatus represents the lifecycle state of a university sports event.
type EventStatus string

const (
	EventStatusConfirmed EventStatus = "CONFIRMED"
	EventStatusCancelled EventStatus = "CANCELLED"
)

// BlockoutStatus represents the lifecycle state of a facility reservation blockout.
type BlockoutStatus string

const (
	BlockoutStatusActive    BlockoutStatus = "ACTIVE"
	BlockoutStatusCancelled BlockoutStatus = "CANCELLED"
)

// Event represents a scheduled campus sports event.
type Event struct {
	ID          uuid.UUID
	Title       string
	Description string
	OrganizerID uuid.UUID
	Status      EventStatus
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Blockouts   []EventBlockout
}

// EventBlockout represents a facility time-window reservation belonging to an Event.
type EventBlockout struct {
	ID                     uuid.UUID
	EventID                uuid.UUID
	FacilityID             uuid.UUID
	FacilityName           string
	FacilitySlug           string
	StartTime              time.Time
	EndTime                time.Time
	Status                 BlockoutStatus
	CancelledBookingsCount int
	CreatedAt              time.Time
	UpdatedAt              time.Time
}

// ConflictingSlot summarizes a locked padel_slots row overlapping an event blockout window.
type ConflictingSlot struct {
	ID     uuid.UUID
	Status string
}

// ConflictingBooking summarizes a locked active padel_bookings row overlapping an event blockout window.
type ConflictingBooking struct {
	ID       uuid.UUID
	SlotID   uuid.UUID
	UserID   uuid.UUID
	Status   string
	FeePaisa int64
}
