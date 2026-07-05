// Package config loads runtime configuration from the environment (12-factor).
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all runtime settings for the service.
type Config struct {
	Port string

	// Transport is how updates are received: "polling" (outbound-only, suits a
	// VPS) or "webhook" (public HTTPS endpoint, suits Cloud Run).
	Transport string

	TelegramBotToken      string
	TelegramWebhookSecret string
	TelegramAllowedChats  []int64

	AIProvider   string
	GeminiAPIKey string
	GeminiModel  string

	GoogleSheetID string
	// GoogleCredentialsFile is optional: when empty, Application Default
	// Credentials are used (e.g. Cloud Run's built-in service account).
	GoogleCredentialsFile string

	// MaxPDFBytes caps the accepted file size before we call the model.
	MaxPDFBytes int64

	// DevMode enables the local /dev/extract upload endpoint and relaxes the
	// Telegram/Sheet requirements so you can test extraction without them.
	DevMode bool
}

// Load reads configuration from environment variables and validates the
// required ones. It returns an error listing every missing/invalid value so
// the operator fixes them in one pass.
func Load() (*Config, error) {
	// Best-effort: load a local .env into the process environment if one exists.
	// Real environment variables (e.g. those injected by Cloud Run, docker
	// compose, or systemd) always win, and a missing .env is not an error.
	_ = godotenv.Load()

	cfg := &Config{
		Port:                  getenv("PORT", "8080"),
		Transport:             getenv("TRANSPORT", "polling"),
		TelegramBotToken:      os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramWebhookSecret: os.Getenv("TELEGRAM_WEBHOOK_SECRET"),
		AIProvider:            getenv("AI_PROVIDER", "gemini"),
		GeminiAPIKey:          os.Getenv("GEMINI_API_KEY"),
		GeminiModel:           getenv("GEMINI_MODEL", "gemini-2.5-flash"),
		GoogleSheetID:         os.Getenv("GOOGLE_SHEET_ID"),
		GoogleCredentialsFile: os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"),
		MaxPDFBytes:           getenvInt64("MAX_PDF_BYTES", 20<<20), // 20 MiB
		DevMode:               os.Getenv("DEV_MODE") == "true",
	}

	chats, err := parseChatIDs(os.Getenv("TELEGRAM_ALLOWED_CHAT_IDS"))
	if err != nil {
		return nil, err
	}
	cfg.TelegramAllowedChats = chats

	if cfg.Transport != "polling" && cfg.Transport != "webhook" {
		return nil, fmt.Errorf("invalid TRANSPORT %q (want \"polling\" or \"webhook\")", cfg.Transport)
	}

	var missing []string
	// Extraction is needed in every mode.
	if cfg.AIProvider == "gemini" && cfg.GeminiAPIKey == "" {
		missing = append(missing, "GEMINI_API_KEY")
	}
	// Telegram + Sheet are only required when serving real traffic. In dev mode
	// the /dev/extract endpoint stands in for them.
	if !cfg.DevMode {
		if cfg.TelegramBotToken == "" {
			missing = append(missing, "TELEGRAM_BOT_TOKEN")
		}
		if len(cfg.TelegramAllowedChats) == 0 {
			missing = append(missing, "TELEGRAM_ALLOWED_CHAT_IDS")
		}
		if cfg.GoogleSheetID == "" {
			missing = append(missing, "GOOGLE_SHEET_ID")
		}
		// The shared secret only matters for the public webhook; polling needs
		// no inbound endpoint, so no secret.
		if cfg.Transport == "webhook" && cfg.TelegramWebhookSecret == "" {
			missing = append(missing, "TELEGRAM_WEBHOOK_SECRET")
		}
	}
	if len(missing) > 0 {
		return nil, fmt.Errorf("missing required env vars: %s", strings.Join(missing, ", "))
	}

	return cfg, nil
}

// AllowedChat reports whether the given chat ID is permitted to use the bot.
func (c *Config) AllowedChat(id int64) bool {
	for _, allowed := range c.TelegramAllowedChats {
		if allowed == id {
			return true
		}
	}
	return false
}

func parseChatIDs(raw string) ([]int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	var ids []int64
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		id, err := strconv.ParseInt(part, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("invalid chat id %q in TELEGRAM_ALLOWED_CHAT_IDS: %w", part, err)
		}
		ids = append(ids, id)
	}
	return ids, nil
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getenvInt64(key string, fallback int64) int64 {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			return n
		}
	}
	return fallback
}
