package notify

import (
	"context"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type TelegramNotifier struct {
	bot *tgbotapi.BotAPI
}

func NewTelegramNotifier(token string) (*TelegramNotifier, error) {
	bot, err := tgbotapi.NewBotAPI(token)
	if err != nil {
		return nil, fmt.Errorf("create telegram bot: %w", err)
	}
	return &TelegramNotifier{bot: bot}, nil
}

func (t *TelegramNotifier) Channel() string { return "telegram" }

func (t *TelegramNotifier) Send(_ context.Context, email, name string, msg Message) error {
	// telegram_chat_id is stored on the instructor; the caller is expected to pass
	// the chat ID as the email parameter when the channel is telegram.
	// This is handled by the Dispatcher which receives the chat ID via a wrapper.
	_ = email
	_ = name

	// email field carries telegram_chat_id when channel = "telegram"
	var chatID int64
	if _, err := fmt.Sscanf(email, "%d", &chatID); err != nil {
		return fmt.Errorf("invalid telegram chat id %q: %w", email, err)
	}

	text := msg.Body
	if msg.Link != "" {
		text += "\n\n" + msg.Link
	}

	cfg := tgbotapi.NewMessage(chatID, text)
	cfg.ParseMode = tgbotapi.ModeMarkdown
	_, err := t.bot.Send(cfg)
	return err
}
