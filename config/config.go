// Package config loads the application configuration.
//
// Defaults come from the embedded config.yaml. When CONF_DIR is set, the
// config.yaml in that directory is used instead. Environment variables always
// override file values (see the env tags).
package config

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ilyakaznacheev/cleanenv"
)

//go:embed config.yaml
var defaults []byte

type (
	Config struct {
		Server Server `yaml:"server"`
		App    App    `yaml:"app"`
		Http   Http   `yaml:"http"`
		Logger Logger `yaml:"logger"`
	}

	Server struct {
		Header string `yaml:"header"`
		// Addr is the public base URL of the site (canonical links, sitemap, Open Graph).
		Addr string `env-required:"true" yaml:"addr" env:"SERVER_ADDR"`
	}

	App struct {
		Name    string `yaml:"name"`
		Env     string `env-required:"true" yaml:"env" env:"ENV"`
		Version string `yaml:"version" env:"APP_VERSION"`
		// RateLimit is the number of form submissions allowed per client IP per minute.
		RateLimit int `yaml:"rateLimit" env:"RATE_LIMIT" env-default:"20"`
	}

	Http struct {
		Addr string `env-required:"true" yaml:"addr" env:"HTTP_ADDR"`
	}

	Logger struct {
		Level string `env-required:"true" yaml:"level" env:"LOGGER_LEVEL"`
	}
)

// IsLocal reports whether the app runs in the local (development) environment.
func (c Config) IsLocal() bool { return c.App.Env == "local" }

// BaseURL returns the public base URL without trailing slash.
func (c Config) BaseURL() string { return strings.TrimRight(c.Server.Addr, "/") }

// New loads the configuration.
func New() (Config, error) {
	var cfg Config

	if dir := os.Getenv("CONF_DIR"); dir != "" {
		path := filepath.Join(dir, "config.yaml")
		if err := cleanenv.ReadConfig(path, &cfg); err != nil {
			return cfg, fmt.Errorf("config: read %s: %w", path, err)
		}
		return cfg, nil
	}

	if err := cleanenv.ParseYAML(bytes.NewReader(defaults), &cfg); err != nil {
		return cfg, fmt.Errorf("config: parse embedded defaults: %w", err)
	}
	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return cfg, fmt.Errorf("config: read env: %w", err)
	}
	return cfg, nil
}
