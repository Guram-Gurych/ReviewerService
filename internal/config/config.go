package config

import (
	"flag"
	"os"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	ServerAddress    string
	DatabaseDSN      string
	LogLevel         string
	ContextTimeout   time.Duration
	HTTPReadTimeout  time.Duration
	HTTPWriteTimeout time.Duration
	HTTPIdleTimeout  time.Duration
}

func InitConfig() *Config {
	_ = godotenv.Load()

	var cfg Config

	defaultAddr := getEnv("SERVER_ADDRESS", ":8080")
	defaultDSN := getEnv("DATABASE_URL", "postgres://user:password@localhost:5432/reviewer_db?sslmode=disable")
	defaultLogLevel := getEnv("LOG_LEVEL", "info")

	defaultCtxTimeout := parseDuration(getEnv("CONTEXT_TIMEOUT", "10s"))
	defaultReadTimeout := parseDuration(getEnv("HTTP_READ_TIMEOUT", "5s"))
	defaultWriteTimeout := parseDuration(getEnv("HTTP_WRITE_TIMEOUT", "10s"))
	defaultIdleTimeout := parseDuration(getEnv("HTTP_IDLE_TIMEOUT", "60s"))

	flag.StringVar(&cfg.ServerAddress, "a", defaultAddr, "address and port to run server")
	flag.StringVar(&cfg.DatabaseDSN, "d", defaultDSN, "database DSN")
	flag.StringVar(&cfg.LogLevel, "l", defaultLogLevel, "log level")

	cfg.ContextTimeout = defaultCtxTimeout
	cfg.HTTPReadTimeout = defaultReadTimeout
	cfg.HTTPWriteTimeout = defaultWriteTimeout
	cfg.HTTPIdleTimeout = defaultIdleTimeout

	flag.Parse()

	return &cfg
}

func getEnv(key, defaultVal string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultVal
}

func parseDuration(value string) time.Duration {
	d, err := time.ParseDuration(value)
	if err != nil {
		return 5 * time.Second
	}
	return d
}
