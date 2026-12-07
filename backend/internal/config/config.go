package config

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	AppEnv          string
	APIPort         string
	DatabaseURL     string
	RedisAddr       string
	JWTAccessSecret string
	JWTAccessTTL    time.Duration
	RefreshTokenTTL time.Duration
	AllowedOrigins  []string
	CookieSecure    bool
	UploadDir       string
}

func Load() Config {
	accessMinutes := getEnvInt("JWT_ACCESS_TTL_MINUTES", 15)
	refreshDays := getEnvInt("REFRESH_TOKEN_TTL_DAYS", 7)

	rawOrigins := getEnv("ALLOWED_ORIGINS", "http://localhost,http://localhost:3000")
	var origins []string
	for _, o := range strings.Split(rawOrigins, ",") {
		trimmed := strings.TrimSpace(o)
		if trimmed != "" {
			origins = append(origins, trimmed)
		}
	}

	return Config{
		AppEnv:          getEnv("APP_ENV", "development"),
		APIPort:         getEnv("API_PORT", "8080"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://halumart:halumart_secret_dev@localhost:5432/halumart?sslmode=disable"),
		RedisAddr:       getEnv("REDIS_ADDR", "localhost:6379"),
		JWTAccessSecret: getEnv("JWT_ACCESS_SECRET", "dev_only_secret_change_me_min_32_chars"),
		JWTAccessTTL:    time.Duration(accessMinutes) * time.Minute,
		RefreshTokenTTL: time.Duration(refreshDays) * 24 * time.Hour,
		AllowedOrigins:  origins,
		CookieSecure:    getEnvBool("COOKIE_SECURE", false),
		UploadDir:       getEnv("UPLOAD_DIR", "./uploads"),
	}
}

func getEnv(key, fallback string) string {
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
	parsed, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return parsed
}

func getEnvBool(key string, fallback bool) bool {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(v)
	if err != nil {
		return fallback
	}
	return parsed
}

