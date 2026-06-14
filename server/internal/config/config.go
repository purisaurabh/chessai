// Package config loads and validates application configuration from the
// environment, providing a single typed source of truth for the rest of the app.
package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config is the top-level application configuration.
type Config struct {
	Env       string
	HTTP      HTTPConfig
	Database  DatabaseConfig
	JWT       JWTConfig
	Stockfish StockfishConfig
}

// HTTPConfig holds HTTP server settings.
type HTTPConfig struct {
	Port            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
	AllowedOrigins  []string
}

// DatabaseConfig holds PostgreSQL connection settings.
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	Name     string
	SSLMode  string
	MaxConns int32
}

// JWTConfig holds JSON Web Token signing settings.
type JWTConfig struct {
	Secret          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
	Issuer          string
}

// StockfishConfig holds chess engine settings.
type StockfishConfig struct {
	BinaryPath  string
	PoolSize    int
	Threads     int
	HashMB      int
	MoveTimeout time.Duration
}

// DSN returns a PostgreSQL connection string.
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		d.User, d.Password, d.Host, d.Port, d.Name, d.SSLMode,
	)
}

// Load reads configuration from the environment (and an optional .env file).
func Load() (*Config, error) {
	// Best-effort: ignore error if .env is absent (e.g. in containers).
	_ = godotenv.Load()

	cfg := &Config{
		Env: getEnv("APP_ENV", "development"),
		HTTP: HTTPConfig{
			Port:            getEnv("HTTP_PORT", "8080"),
			ReadTimeout:     getDuration("HTTP_READ_TIMEOUT", 15*time.Second),
			WriteTimeout:    getDuration("HTTP_WRITE_TIMEOUT", 15*time.Second),
			ShutdownTimeout: getDuration("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second),
			AllowedOrigins:  getSlice("HTTP_ALLOWED_ORIGINS", []string{"*"}),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "chess"),
			Password: getEnv("DB_PASSWORD", "chess"),
			Name:     getEnv("DB_NAME", "chess"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
			MaxConns: int32(getInt("DB_MAX_CONNS", 10)),
		},
		JWT: JWTConfig{
			Secret:          getEnv("JWT_SECRET", "change-me-in-production"),
			AccessTokenTTL:  getDuration("JWT_ACCESS_TTL", 15*time.Minute),
			RefreshTokenTTL: getDuration("JWT_REFRESH_TTL", 720*time.Hour),
			Issuer:          getEnv("JWT_ISSUER", "chessai"),
		},
		Stockfish: StockfishConfig{
			BinaryPath:  getEnv("STOCKFISH_PATH", "stockfish"),
			PoolSize:    getInt("STOCKFISH_POOL_SIZE", 2),
			Threads:     getInt("STOCKFISH_THREADS", 1),
			HashMB:      getInt("STOCKFISH_HASH_MB", 64),
			MoveTimeout: getDuration("STOCKFISH_MOVE_TIMEOUT", 10*time.Second),
		},
	}

	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

func (c *Config) validate() error {
	if c.Env == "production" && c.JWT.Secret == "change-me-in-production" {
		return fmt.Errorf("config: JWT_SECRET must be set in production")
	}
	if c.Stockfish.PoolSize < 1 {
		return fmt.Errorf("config: STOCKFISH_POOL_SIZE must be >= 1")
	}
	return nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getDuration(key string, fallback time.Duration) time.Duration {
	if v, ok := os.LookupEnv(key); ok {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}

func getSlice(key string, fallback []string) []string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		var out []string
		start := 0
		for i := 0; i <= len(v); i++ {
			if i == len(v) || v[i] == ',' {
				out = append(out, v[start:i])
				start = i + 1
			}
		}
		return out
	}
	return fallback
}
