package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestNewEmbeddedDefaults(t *testing.T) {
	t.Setenv("CONF_DIR", "")
	cfg, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Http.Addr == "" || cfg.Server.Addr == "" || cfg.App.RateLimit != 20 || !cfg.IsLocal() {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
}

func TestNewEnvOverrides(t *testing.T) {
	t.Setenv("CONF_DIR", "")
	t.Setenv("ENV", "prod")
	t.Setenv("SERVER_ADDR", "https://stegano.cc/")
	t.Setenv("RATE_LIMIT", "5")
	cfg, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.IsLocal() || cfg.BaseURL() != "https://stegano.cc" || cfg.App.RateLimit != 5 {
		t.Fatalf("env not applied: %+v", cfg)
	}
}

func TestNewConfDir(t *testing.T) {
	dir := t.TempDir()
	yaml := "server:\n  addr: 'https://example.test'\napp:\n  env: 'staging'\nhttp:\n  addr: ':9999'\nlogger:\n  level: 'debug'\n"
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte(yaml), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONF_DIR", dir)
	cfg, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Http.Addr != ":9999" || cfg.App.Env != "staging" || cfg.App.RateLimit != 20 {
		t.Fatalf("unexpected: %+v", cfg)
	}
}

func TestNewConfDirMissing(t *testing.T) {
	t.Setenv("CONF_DIR", filepath.Join(t.TempDir(), "nope"))
	if _, err := New(); err == nil {
		t.Fatal("expected error for missing config file")
	}
}
