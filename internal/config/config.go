package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr       string
	InstanceID string
	RedisAddr  string
	RedisDB    int
	RedisPass  string
	BodyLimit  int64
	Shutdown   time.Duration
}

func Load() Config {
	return Config{
		Addr:       getenv("ADDR", ":8000"),
		InstanceID: getenv("INSTANCE_ID", "api"),
		RedisAddr:  getenv("REDIS_ADDR", "storage:6379"),
		RedisDB:    getenvInt("REDIS_DB", 0),
		RedisPass:  os.Getenv("REDIS_PASSWORD"),
		BodyLimit:  int64(getenvInt("BODY_LIMIT_BYTES", 65536)),
		Shutdown:   time.Duration(getenvInt("SHUTDOWN_SECONDS", 10)) * time.Second,
	}
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func getenvInt(key string, fallback int) int {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	return parsed
}
