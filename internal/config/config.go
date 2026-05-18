package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL   string
	Port          string
	BaseURL       string
	AdminEmails   []string
	SMTPHost      string
	SMTPPort      int
	SMTPUser      string
	SMTPPass      string
	SMTPFrom      string
	TelegramToken   string
	TelegramBotName string
	SessionSecret   string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		DatabaseURL:   env("DATABASE_URL", "postgres://belay:belay@localhost:5432/belay?sslmode=disable"),
		Port:          env("PORT", "8080"),
		BaseURL:       env("BASE_URL", "http://localhost:8080"),
		SMTPHost:      env("SMTP_HOST", ""),
		SMTPUser:      env("SMTP_USER", ""),
		SMTPPass:      env("SMTP_PASS", ""),
		SMTPFrom:      env("SMTP_FROM", "belay@example.com"),
		TelegramToken:   env("TELEGRAM_BOT_TOKEN", ""),
		TelegramBotName: env("TELEGRAM_BOT_NAME", ""),
		SessionSecret:   env("SESSION_SECRET", ""),
	}

	if cfg.SessionSecret == "" {
		return nil, fmt.Errorf("SESSION_SECRET must be set")
	}

	rawEmails := env("ADMIN_EMAILS", "")
	for _, e := range strings.Split(rawEmails, ",") {
		e = strings.TrimSpace(e)
		if e != "" {
			cfg.AdminEmails = append(cfg.AdminEmails, e)
		}
	}

	portStr := env("SMTP_PORT", "587")
	p, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid SMTP_PORT: %w", err)
	}
	cfg.SMTPPort = p

	return cfg, nil
}

func (c *Config) IsAdminEmail(email string) bool {
	for _, e := range c.AdminEmails {
		if strings.EqualFold(e, email) {
			return true
		}
	}
	return false
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
