-- name: CreateTelegramConnectToken :exec
INSERT INTO telegram_connect_tokens (token, instructor_id, expires_at)
VALUES ($1, $2, $3);

-- name: ConsumeTelegramConnectToken :one
UPDATE telegram_connect_tokens
SET used_at = NOW()
WHERE token = $1
  AND used_at IS NULL
  AND expires_at > NOW()
RETURNING instructor_id;

-- name: SetInstructorTelegramChatID :exec
UPDATE instructors SET telegram_chat_id = $2 WHERE id = $1;

-- name: CleanExpiredTelegramTokens :exec
DELETE FROM telegram_connect_tokens WHERE expires_at < NOW() - INTERVAL '1 hour';
