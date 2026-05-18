CREATE TABLE telegram_connect_tokens (
    token         TEXT PRIMARY KEY,
    instructor_id UUID NOT NULL REFERENCES instructors(id) ON DELETE CASCADE,
    expires_at    TIMESTAMPTZ NOT NULL,
    used_at       TIMESTAMPTZ
);
