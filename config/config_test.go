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

// Regression: production sets CONF_DIR=./config but the image ships only the
// binary, so the file is missing. Startup must fall back to the embedded
// defaults plus env instead of failing.
func TestNewConfDirMissing(t *testing.T) {
	t.Setenv("CONF_DIR", filepath.Join(t.TempDir(), "nope"))
	t.Setenv("ENV", "prod")
	t.Setenv("SERVER_ADDR", "https://stegano.cc")
	t.Setenv("HTTP_ADDR", ":3000")
	cfg, err := New()
	if err != nil {
		t.Fatalf("missing CONF_DIR file must not fail: %v", err)
	}
	if cfg.App.Env != "prod" || cfg.BaseURL() != "https://stegano.cc" || cfg.Http.Addr != ":3000" {
		t.Fatalf("env not applied: %+v", cfg)
	}
	if cfg.App.Name == "" || cfg.App.Version == "" || cfg.Logger.Level == "" {
		t.Fatalf("embedded defaults not applied: %+v", cfg)
	}
}

func TestNewConfDirPartialOverride(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("logger:\n  level: 'debug'\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONF_DIR", dir)
	cfg, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Logger.Level != "debug" || cfg.Http.Addr == "" || cfg.App.Name == "" {
		t.Fatalf("file should override only its keys: %+v", cfg)
	}
}

func TestNewConfDirInvalid(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "config.yaml"), []byte("server: [not a map"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONF_DIR", dir)
	if _, err := New(); err == nil {
		t.Fatal("a broken config file must still fail loudly")
	}
}

func TestNewInjectedVersion(t *testing.T) {
	t.Setenv("CONF_DIR", "")
	old := Version
	t.Cleanup(func() { Version = old })

	Version = "9.8.7"
	cfg, err := New()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.App.Version != "9.8.7" {
		t.Fatalf("injected version not used: %q", cfg.App.Version)
	}

	t.Setenv("APP_VERSION", "1.0.0-rc1")
	if cfg, _ = New(); cfg.App.Version != "1.0.0-rc1" {
		t.Fatalf("APP_VERSION should win: %q", cfg.App.Version)
	}
}
