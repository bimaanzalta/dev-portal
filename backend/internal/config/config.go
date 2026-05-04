package config

import (
	"os"
	"strconv"
)

type Config struct {
	App      AppConfig
	DB       DBConfig
	JWT      JWTConfig
	GitHub   GitHubConfig
	Discord  DiscordConfig
	Frontend FrontendConfig
	Upload   UploadConfig
}

type AppConfig struct {
	Env  string
	Port int
	URL  string
}

type DBConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	Name     string
}

type JWTConfig struct {
	Secret       string
	CookieDomain string
}

type GitHubConfig struct {
	ClientID     string
	ClientSecret string
	CallbackURL  string
}

type DiscordConfig struct {
	GlobalWebhookURL string
}

type FrontendConfig struct {
	URL string
}

type UploadConfig struct {
	Dir            string
	MaxSizeMB      int64
	MaxAttachments int
}

func Load() *Config {
	return &Config{
		App: AppConfig{
			Env:  getEnv("APP_ENV", "development"),
			Port: getEnvInt("APP_PORT", 8080),
			URL:  getEnv("APP_URL", "http://localhost:8080"),
		},
		DB: DBConfig{
			Host:     getEnv("DB_HOST", "127.0.0.1"),
			Port:     getEnvInt("DB_PORT", 3306),
			User:     getEnv("DB_USER", "root"),
			Password: getEnv("DB_PASSWORD", "password"),
			Name:     getEnv("DB_NAME", "dev_portal"),
		},
		JWT: JWTConfig{
			Secret:       getEnv("JWT_SECRET", "change-me"),
			CookieDomain: getEnv("COOKIE_DOMAIN", "localhost"),
		},
		GitHub: GitHubConfig{
			ClientID:     getEnv("GITHUB_CLIENT_ID", ""),
			ClientSecret: getEnv("GITHUB_CLIENT_SECRET", ""),
			CallbackURL:  getEnv("GITHUB_CALLBACK_URL", "http://localhost:8080/api/auth/github/callback"),
		},
		Discord: DiscordConfig{
			GlobalWebhookURL: getEnv("DISCORD_GLOBAL_WEBHOOK_URL", ""),
		},
		Frontend: FrontendConfig{
			URL: getEnv("FRONTEND_URL", "http://localhost:3000"),
		},
		Upload: UploadConfig{
			Dir:            getEnv("UPLOAD_DIR", "./uploads"),
			MaxSizeMB:      getEnvInt64("UPLOAD_MAX_SIZE_MB", 10),
			MaxAttachments: getEnvInt("MAX_TICKET_ATTACHMENTS", 5),
		},
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if value, exists := os.LookupEnv(key); exists {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return fallback
}

func getEnvInt64(key string, fallback int64) int64 {
	if value, exists := os.LookupEnv(key); exists {
		if intVal, err := strconv.ParseInt(value, 10, 64); err == nil {
			return intVal
		}
	}
	return fallback
}
