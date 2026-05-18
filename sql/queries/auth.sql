-- name: CreateMagicLink :one
INSERT INTO magic_links (email, expires_at)
VALUES ($1, $2)
RETURNING *;

-- name: GetMagicLinkByToken :one
SELECT * FROM magic_links WHERE token = $1;

-- name: MarkMagicLinkUsed :one
UPDATE magic_links SET used = true WHERE id = $1 RETURNING *;

-- name: CreateSession :one
INSERT INTO sessions (email, role, subject_id, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetSessionByToken :one
SELECT * FROM sessions WHERE token = $1 AND expires_at > NOW();

-- name: DeleteSession :exec
DELETE FROM sessions WHERE token = $1;

-- name: DeleteExpiredSessions :exec
DELETE FROM sessions WHERE expires_at < NOW();

-- name: CreateCalendarToken :one
INSERT INTO instructor_calendar_tokens (instructor_id)
VALUES ($1)
RETURNING *;

-- name: GetCalendarToken :one
SELECT ict.*, i.id AS instructor_id
FROM instructor_calendar_tokens ict
JOIN instructors i ON i.id = ict.instructor_id
WHERE ict.token = $1;

-- name: GetCalendarTokenByInstructor :one
SELECT * FROM instructor_calendar_tokens WHERE instructor_id = $1;

-- name: GetOrCreateCalendarToken :one
INSERT INTO instructor_calendar_tokens (instructor_id)
VALUES ($1)
ON CONFLICT (instructor_id) DO UPDATE SET instructor_id = EXCLUDED.instructor_id
RETURNING *;
