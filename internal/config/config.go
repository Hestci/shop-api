package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Port         string
	AppVersion   string
	Hostname     string
	StartupDelay time.Duration
}

func Load() Config {
	cfg := Config{
		Port:       getenv("PORT", "8080"),
		AppVersion: getenv("APP_VERSION", "v1"),
		Hostname:   getenv("HOSTNAME", "local"),
	}

	if sec, err := strconv.Atoi(getenv("STARTUP_DELAY", "0")); err == nil && sec > 0 {
		cfg.StartupDelay = time.Duration(sec) * time.Second
	}

	return cfg
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
