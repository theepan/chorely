package config

import "testing"

func TestLoadDefaults(t *testing.T) {
	// Ensure all relevant env vars are unset for this test.
	for _, k := range []string{
		"DATABASE_URL", "DB_SCHEMA", "HTTP_ADDR",
		"APP_TZ", "SESSION_SECRET", "COOKIE_SECURE",
	} {
		t.Setenv(k, "")
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.DatabaseURL != "" {
		t.Errorf("DatabaseURL = %q, want empty", cfg.DatabaseURL)
	}
	if cfg.DBSchema != "chorely" {
		t.Errorf("DBSchema = %q, want %q", cfg.DBSchema, "chorely")
	}
	if cfg.HTTPAddr != "127.0.0.1:8080" {
		t.Errorf("HTTPAddr = %q, want %q", cfg.HTTPAddr, "127.0.0.1:8080")
	}
	if cfg.AppTZ != "UTC" {
		t.Errorf("AppTZ = %q, want %q", cfg.AppTZ, "UTC")
	}
	if cfg.SessionSecret != "" {
		t.Errorf("SessionSecret = %q, want empty", cfg.SessionSecret)
	}
	if cfg.CookieSecure != true {
		t.Errorf("CookieSecure = %v, want true (default)", cfg.CookieSecure)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db")
	t.Setenv("DB_SCHEMA", "custom_schema")
	t.Setenv("HTTP_ADDR", "0.0.0.0:9090")
	t.Setenv("APP_TZ", "Europe/Berlin")
	t.Setenv("SESSION_SECRET", "s3cr3t")
	t.Setenv("COOKIE_SECURE", "false")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.DatabaseURL != "postgres://user:pass@localhost:5432/db" {
		t.Errorf("DatabaseURL = %q", cfg.DatabaseURL)
	}
	if cfg.DBSchema != "custom_schema" {
		t.Errorf("DBSchema = %q", cfg.DBSchema)
	}
	if cfg.HTTPAddr != "0.0.0.0:9090" {
		t.Errorf("HTTPAddr = %q", cfg.HTTPAddr)
	}
	if cfg.AppTZ != "Europe/Berlin" {
		t.Errorf("AppTZ = %q", cfg.AppTZ)
	}
	if cfg.SessionSecret != "s3cr3t" {
		t.Errorf("SessionSecret = %q", cfg.SessionSecret)
	}
	if cfg.CookieSecure != false {
		t.Errorf("CookieSecure = %v, want false", cfg.CookieSecure)
	}
}

func TestLoadCookieSecureParsing(t *testing.T) {
	tests := []struct {
		val  string
		want bool
	}{
		{"true", true},
		{"1", true},
		{"yes", true},
		{"TRUE", true},
		{"Yes", true},
		{"false", false},
		{"0", false},
		{"no", false},
		{"garbage", false},
		{"", true}, // empty falls back to default "true"
	}

	for _, tt := range tests {
		t.Run(tt.val, func(t *testing.T) {
			t.Setenv("COOKIE_SECURE", tt.val)
			cfg, err := Load()
			if err != nil {
				t.Fatalf("Load() returned error: %v", err)
			}
			if cfg.CookieSecure != tt.want {
				t.Errorf("COOKIE_SECURE=%q → CookieSecure=%v, want %v", tt.val, cfg.CookieSecure, tt.want)
			}
		})
	}
}
