-- name: CreatePoll :one
INSERT INTO availability_polls (enquiry_id, instructor_id, channel, expires_at)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetPollByID :one
SELECT ap.*, i.name AS instructor_name, i.email AS instructor_email, i.telegram_chat_id AS instructor_telegram_chat_id
FROM availability_polls ap
JOIN instructors i ON i.id = ap.instructor_id
WHERE ap.id = $1;

-- name: GetPollByToken :one
SELECT ap.*, i.name AS instructor_name, i.email AS instructor_email, i.telegram_chat_id AS instructor_telegram_chat_id
FROM availability_polls ap
JOIN instructors i ON i.id = ap.instructor_id
WHERE ap.token = $1;

-- name: GetPollsByEnquiry :many
SELECT ap.*, i.name AS instructor_name
FROM availability_polls ap
JOIN instructors i ON i.id = ap.instructor_id
WHERE ap.enquiry_id = $1
ORDER BY i.name;

-- name: UpdatePollSent :one
UPDATE availability_polls
SET status = 'sent', sent_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdatePollStatus :one
UPDATE availability_polls SET status = $2 WHERE id = $1 RETURNING *;

-- name: ExpirePolls :many
UPDATE availability_polls
SET status = 'expired'
WHERE status IN ('pending', 'sent')
  AND expires_at < NOW()
RETURNING *;

-- name: CreateResponse :one
INSERT INTO availability_responses (poll_id, response, willing_to_dual_supervise, notes)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetResponseByPoll :one
SELECT * FROM availability_responses WHERE poll_id = $1;

-- name: GetResponsesForEnquiry :many
SELECT ar.*, ap.instructor_id, ap.enquiry_id, i.name AS instructor_name
FROM availability_responses ar
JOIN availability_polls ap ON ap.id = ar.poll_id
JOIN instructors i ON i.id = ap.instructor_id
WHERE ap.enquiry_id = $1;

-- name: GetPollsExpiringWithin :many
SELECT ap.*, i.name AS instructor_name, i.email AS instructor_email,
       i.notification_channel, i.telegram_chat_id
FROM availability_polls ap
JOIN instructors i ON i.id = ap.instructor_id
WHERE ap.status = 'sent'
  AND ap.expires_at BETWEEN NOW() AND NOW() + $1::interval;
