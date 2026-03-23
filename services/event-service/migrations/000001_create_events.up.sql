CREATE TABLE IF NOT EXISTS events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name VARCHAR(255) NOT NULL,
    description TEXT DEFAULT '',
    location VARCHAR(255) NOT NULL,
    city VARCHAR(100) DEFAULT '',
    state VARCHAR(100) DEFAULT '',
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    organizer_id UUID NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'upcoming',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT chk_event_status CHECK (status IN ('upcoming', 'active', 'ended')),
    CONSTRAINT chk_event_dates CHECK (ends_at > starts_at)
);

CREATE INDEX idx_events_status ON events (status);
CREATE INDEX idx_events_organizer_id ON events (organizer_id);
CREATE INDEX idx_events_starts_at ON events (starts_at);
