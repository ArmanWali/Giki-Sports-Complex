package event

import "time"

// CreateEventRequest is the JSON body for POST /api/admin/events.
type CreateEventRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	FacilityID  string `json:"facilityId"`
	StartTime   string `json:"startTime"`
	EndTime     string `json:"endTime"`
}

// CancelEventRequest is the optional JSON body for POST /api/admin/events/:id/cancel.
type CancelEventRequest struct {
	Reason string `json:"reason"`
}

// EventBlockoutDTO is the serialized representation of an EventBlockout.
type EventBlockoutDTO struct {
	ID                     string `json:"id"`
	EventID                string `json:"eventId"`
	FacilityID             string `json:"facilityId"`
	FacilityName           string `json:"facilityName"`
	FacilitySlug           string `json:"facilitySlug"`
	StartTime              string `json:"startTime"`
	EndTime                string `json:"endTime"`
	Status                 string `json:"status"`
	CancelledBookingsCount int    `json:"cancelledBookingsCount"`
}

// EventDTO is the serialized representation of an Event and its facility blockouts.
type EventDTO struct {
	ID          string             `json:"id"`
	Title       string             `json:"title"`
	Description string             `json:"description"`
	OrganizerID string             `json:"organizerId"`
	Status      string             `json:"status"`
	CreatedAt   string             `json:"createdAt"`
	Blockouts   []EventBlockoutDTO `json:"blockouts"`
}

// CreateEventResponse summarizes the atomic event creation, slot blockout, and refund outcomes.
type CreateEventResponse struct {
	Event                 EventDTO `json:"event"`
	RefundedBookingsCount int      `json:"refundedBookingsCount"`
	BlockedSlotsCount     int      `json:"blockedSlotsCount"`
	RefundTransactionIDs  []string `json:"refundTransactionIds"`
}

// ErrorResponse is the standardized JSON error payload.
type ErrorResponse struct {
	Error string `json:"error"`
}

func toEventDTO(e Event) EventDTO {
	blockouts := make([]EventBlockoutDTO, 0, len(e.Blockouts))
	for _, b := range e.Blockouts {
		blockouts = append(blockouts, EventBlockoutDTO{
			ID:                     b.ID.String(),
			EventID:                b.EventID.String(),
			FacilityID:             b.FacilityID.String(),
			FacilityName:           b.FacilityName,
			FacilitySlug:           b.FacilitySlug,
			StartTime:              b.StartTime.UTC().Format(time.RFC3339),
			EndTime:                b.EndTime.UTC().Format(time.RFC3339),
			Status:                 string(b.Status),
			CancelledBookingsCount: b.CancelledBookingsCount,
		})
	}
	return EventDTO{
		ID:          e.ID.String(),
		Title:       e.Title,
		Description: e.Description,
		OrganizerID: e.OrganizerID.String(),
		Status:      string(e.Status),
		CreatedAt:   e.CreatedAt.UTC().Format(time.RFC3339),
		Blockouts:   blockouts,
	}
}
