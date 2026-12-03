package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "development")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.HTTP.Addr != ":8080" {
		t.Errorf("addr = %q, want :8080", cfg.HTTP.Addr)
	}
	if cfg.JWT.AccessTTL != 15*time.Minute {
		t.Errorf("access ttl = %v", cfg.JWT.AccessTTL)
	}
	if cfg.JWT.Secret == "" {
		t.Error("expected dev secret fallback")
	}
}

func TestLoadRequiresSecretInProduction(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("JWT_SECRET", "")
	if _, err := Load(); err == nil {
		t.Fatal("expected error when JWT_SECRET missing in production")
	}
}

func TestLoadInvalidValues(t *testing.T) {
	t.Setenv("DB_MAX_CONNS", "abc")
	t.Setenv("JWT_ACCESS_TTL", "soon")
	if _, err := Load(); err == nil {
		t.Fatal("expected error for invalid values")
	}
}
