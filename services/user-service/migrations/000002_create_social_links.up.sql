CREATE TABLE IF NOT EXISTS user_social_links (
    id       UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    user_id  UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    platform VARCHAR(50) NOT NULL,
    value    TEXT NOT NULL,
    visible  BOOLEAN NOT NULL DEFAULT true,

    CONSTRAINT uq_social_link_user_platform UNIQUE (user_id, platform)
);

CREATE INDEX IF NOT EXISTS idx_social_links_user_id ON user_social_links (user_id);
