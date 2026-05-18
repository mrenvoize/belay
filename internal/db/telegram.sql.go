package db

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"
)

const createTelegramConnectToken = `INSERT INTO telegram_connect_tokens (token, instructor_id, expires_at)
VALUES ($1, $2, $3)`

type CreateTelegramConnectTokenParams struct {
	Token        string             `json:"token"`
	InstructorID uuid.UUID          `json:"instructor_id"`
	ExpiresAt    pgtype.Timestamptz `json:"expires_at"`
}

func (q *Queries) CreateTelegramConnectToken(ctx context.Context, arg CreateTelegramConnectTokenParams) error {
	_, err := q.db.Exec(ctx, createTelegramConnectToken, arg.Token, arg.InstructorID, arg.ExpiresAt)
	return err
}

const consumeTelegramConnectToken = `UPDATE telegram_connect_tokens
SET used_at = NOW()
WHERE token = $1
  AND used_at IS NULL
  AND expires_at > NOW()
RETURNING instructor_id`

func (q *Queries) ConsumeTelegramConnectToken(ctx context.Context, token string) (uuid.UUID, error) {
	row := q.db.QueryRow(ctx, consumeTelegramConnectToken, token)
	var instructorID uuid.UUID
	err := row.Scan(&instructorID)
	return instructorID, err
}

const setInstructorTelegramChatID = `UPDATE instructors SET telegram_chat_id = $2 WHERE id = $1`

type SetInstructorTelegramChatIDParams struct {
	ID             uuid.UUID `json:"id"`
	TelegramChatID *string   `json:"telegram_chat_id"`
}

func (q *Queries) SetInstructorTelegramChatID(ctx context.Context, arg SetInstructorTelegramChatIDParams) error {
	_, err := q.db.Exec(ctx, setInstructorTelegramChatID, arg.ID, arg.TelegramChatID)
	return err
}

const cleanExpiredTelegramTokens = `DELETE FROM telegram_connect_tokens WHERE expires_at < NOW() - INTERVAL '1 hour'`

func (q *Queries) CleanExpiredTelegramTokens(ctx context.Context) error {
	_, err := q.db.Exec(ctx, cleanExpiredTelegramTokens)
	return err
}
