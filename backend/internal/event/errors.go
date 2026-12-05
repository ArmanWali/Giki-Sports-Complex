package event

import "errors"

var (
	// ErrInvalidInput indicates malformed event request fields or UUIDs.
	ErrInvalidInput = errors.New("invalid event input")
	// ErrInvalidTimeRange indicates endTime is not strictly after startTime.
	ErrInvalidTimeRange = errors.New("endTime must be strictly after startTime")
	// ErrFacilityNotFound indicates the target facility does not exist.
	ErrFacilityNotFound = errors.New("facility not found")
	// ErrEventNotFound indicates the target event does not exist.
	ErrEventNotFound = errors.New("event not found")
	// ErrBlockoutConflict indicates another active event blockout overlaps the requested facility window.
	ErrBlockoutConflict = errors.New("facility already has an active event blockout overlapping this window")
	// ErrCheckedInBookingConflict indicates a player is already checked in on an overlapping slot.
	ErrCheckedInBookingConflict = errors.New("cannot block window with an already checked-in booking")
	// ErrEventAlreadyCancelled indicates the event has already been cancelled.
	ErrEventAlreadyCancelled = errors.New("event is already cancelled")
	// ErrRefundInjection is returned when test fault injection aborts an in-flight event refund.
	ErrRefundInjection = errors.New("injected event refund failure")
)
