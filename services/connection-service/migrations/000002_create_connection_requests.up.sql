CREATE TABLE IF NOT EXISTS connection_requests (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    from_user_id UUID NOT NULL,
    to_user_id   UUID NOT NULL,
    event_id     UUID NOT NULL,
    status       VARCHAR(20) NOT NULL DEFAULT 'pending',
    shared_links JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    responded_at TIMESTAMPTZ,

    CONSTRAINT chk_request_status CHECK (status IN ('pending', 'accepted', 'rejected', 'expired'))
);

CREATE INDEX IF NOT EXISTS idx_connection_requests_from_user ON connection_requests (from_user_id);
CREATE INDEX IF NOT EXISTS idx_connection_requests_to_user ON connection_requests (to_user_id);
CREATE INDEX IF NOT EXISTS idx_connection_requests_event_id ON connection_requests (event_id);
CREATE INDEX IF NOT EXISTS idx_connection_requests_status ON connection_requests (status);
CREATE INDEX IF NOT EXISTS idx_connection_requests_pending ON connection_requests (to_user_id) WHERE status = 'pending';
