CREATE TABLE IF NOT EXISTS bracelets (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    nfc_uid   VARCHAR(255) NOT NULL UNIQUE,
    otp_code  VARCHAR(10)  NOT NULL,
    user_id   UUID,
    event_id  UUID,
    linked_at TIMESTAMPTZ,
    status    VARCHAR(20) NOT NULL DEFAULT 'available',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_bracelets_nfc_uid ON bracelets (nfc_uid);
CREATE INDEX idx_bracelets_otp_event ON bracelets (otp_code, event_id) WHERE status = 'available';
CREATE INDEX idx_bracelets_user_id ON bracelets (user_id) WHERE user_id IS NOT NULL;
