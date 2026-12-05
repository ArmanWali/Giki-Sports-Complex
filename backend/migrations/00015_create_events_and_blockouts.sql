-- +goose Up
-- Module 7 (FR-08, QR-05, R-08): University Events & Atomic Facility Blockouts.
-- Coordinates facility reservations and atomically cancels/refunds conflicting
-- Padel bookings within a single PostgreSQL transaction.

CREATE TABLE IF NOT EXISTS giki_sports.events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(200) NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    organizer_id UUID NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'CONFIRMED',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_events_organizer FOREIGN KEY (organizer_id) REFERENCES giki_sports.users(id) ON DELETE RESTRICT,
    CONSTRAINT chk_events_title_nonempty CHECK (length(trim(title)) > 0),
    CONSTRAINT chk_events_status_valid CHECK (status IN ('CONFIRMED', 'CANCELLED')),
    CONSTRAINT chk_events_updated_after_created CHECK (updated_at >= created_at)
);

CREATE INDEX IF NOT EXISTS idx_events_status_created
    ON giki_sports.events (status, created_at DESC);

CREATE TABLE IF NOT EXISTS giki_sports.event_blockouts (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    event_id UUID NOT NULL,
    facility_id UUID NOT NULL,
    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    cancelled_bookings_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT fk_event_blockouts_event FOREIGN KEY (event_id) REFERENCES giki_sports.events(id) ON DELETE RESTRICT,
    CONSTRAINT fk_event_blockouts_facility FOREIGN KEY (facility_id) REFERENCES giki_sports.facilities(id) ON DELETE RESTRICT,
    CONSTRAINT chk_event_blockouts_time_valid CHECK (start_time < end_time),
    CONSTRAINT chk_event_blockouts_status_valid CHECK (status IN ('ACTIVE', 'CANCELLED')),
    CONSTRAINT chk_event_blockouts_cancelled_nonnegative CHECK (cancelled_bookings_count >= 0),
    CONSTRAINT chk_event_blockouts_updated_after_created CHECK (updated_at >= created_at)
);

CREATE INDEX IF NOT EXISTS idx_event_blockouts_facility_window
    ON giki_sports.event_blockouts (facility_id, status, start_time, end_time);

CREATE INDEX IF NOT EXISTS idx_event_blockouts_event_id
    ON giki_sports.event_blockouts (event_id);

-- +goose Down
DROP TABLE IF EXISTS giki_sports.event_blockouts RESTRICT;
DROP TABLE IF EXISTS giki_sports.events RESTRICT;
