package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr          string
	DBPath        string
	SessionTTL    time.Duration
	SecureCookies bool
	StaticDir     string
}

func Load() Config {
	ttl := 12 * time.Hour
	if raw := os.Getenv("AIAM_SESSION_TTL"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			ttl = parsed
		}
	}
	secure := true
	if raw := os.Getenv("AIAM_SECURE_COOKIE"); raw != "" {
		if parsed, err := strconv.ParseBool(raw); err == nil {
			secure = parsed
		}
	}
	dbPath := os.Getenv("AIAM_DB_PATH")
	if dbPath == "" {
		dbPath = "data/aiam.db"
	}
	addr := os.Getenv("AIAM_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	return Config{
		Addr:          addr,
		DBPath:        dbPath,
		SessionTTL:    ttl,
		SecureCookies: secure,
		StaticDir:     os.Getenv("AIAM_STATIC_DIR"),
	}
}
