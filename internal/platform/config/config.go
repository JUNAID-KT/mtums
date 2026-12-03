// Package config loads application configuration from environment variables.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config is the root application configuration.
type Config struct {
	Env      string
	LogLevel string
	HTTP     HTTPConfig
	DB       DBConfig
	JWT      JWTConfig
	Cache    CacheConfig
}

// HTTPConfig configures the HTTP server.
type HTTPConfig struct {
	Addr            string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

// DBConfig configures the PostgreSQL connection pool.
type DBConfig struct {
	URL             string
	MaxConns        int32
	MinConns        int32
	MaxConnLifetime time.Duration
	MaxConnIdleTime time.Duration
}

// JWTConfig configures token issuance.
type JWTConfig struct {
	Secret     string
	Issuer     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}

// CacheConfig configures the permission cache.
type CacheConfig struct {
	PermissionTTL time.Duration
}

// Load reads configuration from the environment, applying defaults.
func Load() (Config, error) {
	var errs []error
	cfg := Config{
		Env:      getString("APP_ENV", "development"),
		LogLevel: getString("LOG_LEVEL", "info"),
		HTTP: HTTPConfig{
			Addr:            getString("HTTP_ADDR", ":8080"),
			ReadTimeout:     getDuration("HTTP_READ_TIMEOUT", 10*time.Second, &errs),
			WriteTimeout:    getDuration("HTTP_WRITE_TIMEOUT", 15*time.Second, &errs),
			ShutdownTimeout: getDuration("HTTP_SHUTDOWN_TIMEOUT", 15*time.Second, &errs),
		},
		DB: DBConfig{
			URL:             getString("DATABASE_URL", "postgres://mtums:mtums@localhost:5432/mtums?sslmode=disable"),
			MaxConns:        int32(getInt("DB_MAX_CONNS", 25, &errs)),
			MinConns:        int32(getInt("DB_MIN_CONNS", 2, &errs)),
			MaxConnLifetime: getDuration("DB_MAX_CONN_LIFETIME", time.Hour, &errs),
			MaxConnIdleTime: getDuration("DB_MAX_CONN_IDLE_TIME", 30*time.Minute, &errs),
		},
		JWT: JWTConfig{
			Secret:     getString("JWT_SECRET", ""),
			Issuer:     getString("JWT_ISSUER", "mtums"),
			AccessTTL:  getDuration("JWT_ACCESS_TTL", 15*time.Minute, &errs),
			RefreshTTL: getDuration("JWT_REFRESH_TTL", 7*24*time.Hour, &errs),
		},
		Cache: CacheConfig{
			PermissionTTL: getDuration("PERMISSION_CACHE_TTL", 5*time.Minute, &errs),
		},
	}

	if cfg.JWT.Secret == "" {
		if cfg.Env == "production" {
			errs = append(errs, errors.New("JWT_SECRET is required in production"))
		} else {
			cfg.JWT.Secret = "dev-insecure-secret-change-me"
		}
	}
	if len(cfg.JWT.Secret) < 16 {
		errs = append(errs, errors.New("JWT_SECRET must be at least 16 characters"))
	}
	if cfg.DB.MinConns > cfg.DB.MaxConns {
		errs = append(errs, errors.New("DB_MIN_CONNS must not exceed DB_MAX_CONNS"))
	}

	return cfg, errors.Join(errs...)
}

func getString(key, def string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return def
}

func getInt(key string, def int, errs *[]error) int {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s: invalid integer %q", key, v))
		return def
	}
	return n
}

func getDuration(key string, def time.Duration, errs *[]error) time.Duration {
	v, ok := os.LookupEnv(key)
	if !ok || v == "" {
		return def
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		*errs = append(*errs, fmt.Errorf("%s: invalid duration %q", key, v))
		return def
	}
	return d
}
