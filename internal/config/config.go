package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

// Config holds all gateway configuration loaded from environment variables.
type Config struct {
	Port             int
	GatewayKeys      []string
	ProviderAPIKey   string
	ProviderBaseURL  string
	RequestTimeoutMs int
	MaxBodyBytes     int
}

// Load reads configuration from environment variables, validates required
// fields, and returns a Config. It calls os.Exit(1) on missing required vars.
func Load() *Config {
	// Load .env file if present (silently ignored in production where real
	// env vars are set). Must run before any os.Getenv calls.
	_ = godotenv.Load()

	cfg := &Config{
		Port:             getEnvInt("PORT", 8080),
		GatewayKeys:      getEnvList("GATEWAY_KEYS", nil),
		ProviderAPIKey:   os.Getenv("PROVIDER_API_KEY"),
		ProviderBaseURL:  getEnvStr("PROVIDER_BASE_URL", "https://api.openai.com"),
		RequestTimeoutMs: getEnvInt("REQUEST_TIMEOUT_MS", 30000),
		MaxBodyBytes:     getEnvInt("MAX_BODY_BYTES", 1048576),
	}

	var errors []string

	if len(cfg.GatewayKeys) == 0 {
		errors = append(errors, "GATEWAY_KEYS is required (comma-separated list)")
	}
	if cfg.ProviderAPIKey == "" {
		errors = append(errors, "PROVIDER_API_KEY is required")
	}

	if len(errors) > 0 {
		for _, e := range errors {
			slog.Error("config validation failed", "error", e)
		}
		fmt.Fprintln(os.Stderr, "fatal: missing required configuration, exiting")
		os.Exit(1)
	}

	cfg.LogRedacted()
	return cfg
}

// LogRedacted logs the loaded configuration with secrets masked.
func (c *Config) LogRedacted() {
	redactedKey := redact(c.ProviderAPIKey)
	slog.Info("config loaded",
		"port", c.Port,
		"gateway_keys_count", len(c.GatewayKeys),
		"provider_base_url", c.ProviderBaseURL,
		"provider_api_key", redactedKey,
		"request_timeout_ms", c.RequestTimeoutMs,
		"max_body_bytes", c.MaxBodyBytes,
	)
}

// --- helpers ---

func getEnvStr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		slog.Warn("invalid integer env var, using default", "key", key, "value", v, "default", fallback)
		return fallback
	}
	return n
}

func getEnvList(key string, fallback []string) []string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	var out []string
	for _, s := range strings.Split(v, ",") {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

func redact(s string) string {
	if len(s) <= 8 {
		return "***"
	}
	return s[:4] + "***" + s[len(s)-4:]
}
