CREATE TABLE IF NOT EXISTS connections (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_a     UUID NOT NULL,
    user_b     UUID NOT NULL,
    event_id   UUID NOT NULL,
    unique_hash VARCHAR(64) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),

    CONSTRAINT chk_user_order CHECK (user_a < user_b),
    CONSTRAINT uq_connections_unique_hash UNIQUE (unique_hash)
);

CREATE INDEX IF NOT EXISTS idx_connections_user_a ON connections (user_a);
CREATE INDEX IF NOT EXISTS idx_connections_user_b ON connections (user_b);
CREATE INDEX IF NOT EXISTS idx_connections_event_id ON connections (event_id);
CREATE INDEX IF NOT EXISTS idx_connections_unique_hash ON connections (unique_hash);
