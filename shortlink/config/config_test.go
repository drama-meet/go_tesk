package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfigUsesEnvironmentOverrides(t *testing.T) {
	tempDir := t.TempDir()
	configDir := filepath.Join(tempDir, "config")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		t.Fatal(err)
	}
	configFile := filepath.Join(configDir, "config.yaml")
	if err := os.WriteFile(configFile, []byte(`
server:
  port: 80
database:
  dsn: file-dsn
auth:
  jwt_secret: file-secret
  token_ttl_hour: 12
quota:
  daily_create_limit: 5
`), 0600); err != nil {
		t.Fatal(err)
	}

	workingDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(workingDir); err != nil {
			t.Errorf("restore working directory: %v", err)
		}
	})

	t.Setenv("SERVER_PORT", "8080")
	t.Setenv("DATABASE_DSN", "environment-dsn")
	t.Setenv("QUOTA_DAILY_CREATE_LIMIT", "8")
	t.Setenv("AUTH_JWT_SECRET", "environment-secret")
	t.Setenv("AUTH_TOKEN_TTL_HOUR", "24")

	cfg, err := LoadConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Server.Port != 8080 || cfg.Database.Dsn != "environment-dsn" {
		t.Fatalf("server/database environment overrides not loaded: %+v", cfg)
	}
	if cfg.Quota.DailyCreateLimit != 8 || cfg.Auth.Secret != "environment-secret" || cfg.Auth.TokenTotalTime != 24 {
		t.Fatalf("quota/auth environment overrides not loaded: %+v", cfg)
	}
}
