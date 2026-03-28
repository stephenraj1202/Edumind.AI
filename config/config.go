package config

import (
	"fmt"
	"strings"
	"time"

	"gopkg.in/ini.v1"
)

// Config holds all application configuration loaded from config.ini.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	AI       AIConfig
	Auth     AuthConfig
	Google   GoogleConfig
	Chat     ChatConfig
}

type ServerConfig struct {
	Port           string
	HTTPS          bool
	FrontendOrigin string
}

type DatabaseConfig struct {
	DSN string
}

// AIConfig holds credentials and the active provider selection.
// The active provider is read from [ai] provider = gemini|claude|openai.
type AIConfig struct {
	Provider     string // "gemini" | "claude" | "openai"
	GeminiAPIKey string
	ClaudeAPIKey string
	OpenAIAPIKey string
}

type AuthConfig struct {
	JWTSecret          string
	AccessTokenExpiry  time.Duration
	RefreshTokenExpiry time.Duration
}

type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

// ChatConfig holds chat-tutor configuration.
// Requirement 4.2
type ChatConfig struct {
	SupportedLanguages []string // e.g. ["en", "hi", "ta"]
}

// Load reads config.ini from the given path and returns a populated Config.
func Load(path string) (*Config, error) {
	f, err := ini.Load(path)
	if err != nil {
		return nil, fmt.Errorf("config: cannot load %q: %w", path, err)
	}

	cfg := &Config{}

	// [server]
	cfg.Server.Port = f.Section("server").Key("port").MustString("8080")
	cfg.Server.HTTPS = f.Section("server").Key("https").MustBool(false)
	cfg.Server.FrontendOrigin = f.Section("server").Key("frontend_origin").MustString("http://localhost:5173")

	// [database]
	cfg.Database.DSN = f.Section("database").Key("dsn").String()
	if cfg.Database.DSN == "" {
		return nil, fmt.Errorf("config: [database] dsn is required")
	}

	// [ai]
	cfg.AI.Provider = f.Section("ai").Key("provider").MustString("gemini")
	cfg.AI.GeminiAPIKey = f.Section("ai").Key("gemini_api_key").String()
	cfg.AI.ClaudeAPIKey = f.Section("ai").Key("claude_api_key").String()
	cfg.AI.OpenAIAPIKey = f.Section("ai").Key("openai_api_key").String()

	// [auth]
	cfg.Auth.JWTSecret = f.Section("auth").Key("jwt_secret").String()
	if cfg.Auth.JWTSecret == "" {
		return nil, fmt.Errorf("config: [auth] jwt_secret is required")
	}

	accessExpiry := f.Section("auth").Key("access_token_expiry").MustString("15m")
	cfg.Auth.AccessTokenExpiry, err = time.ParseDuration(accessExpiry)
	if err != nil {
		return nil, fmt.Errorf("config: invalid access_token_expiry %q: %w", accessExpiry, err)
	}

	refreshExpiry := f.Section("auth").Key("refresh_token_expiry").MustString("168h")
	cfg.Auth.RefreshTokenExpiry, err = time.ParseDuration(refreshExpiry)
	if err != nil {
		return nil, fmt.Errorf("config: invalid refresh_token_expiry %q: %w", refreshExpiry, err)
	}

	// [google]
	cfg.Google.ClientID = f.Section("google").Key("client_id").String()
	cfg.Google.ClientSecret = f.Section("google").Key("client_secret").String()
	cfg.Google.RedirectURL = f.Section("google").Key("redirect_url").MustString("http://localhost:8080/auth/google/callback")

	// [chat]
	rawLangs := f.Section("chat").Key("supported_languages").MustString("en,hi,ta")
	cfg.Chat.SupportedLanguages = splitCSV(rawLangs)

	return cfg, nil
}

// splitCSV splits a comma-separated string into trimmed, non-empty tokens.
func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}
