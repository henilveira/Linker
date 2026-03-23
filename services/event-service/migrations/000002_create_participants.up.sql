CREATE TABLE IF NOT EXISTS participants (
    event_id UUID NOT NULL REFERENCES events(id) ON DELETE CASCADE,
    user_id UUID NOT NULL,
    joined_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY (event_id, user_id)
);

CREATE INDEX idx_participants_user_id ON participants (user_id);
CREATE INDEX idx_participants_event_id ON participants (event_id);
