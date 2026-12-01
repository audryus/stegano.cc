// Package config loads the application configuration.
//
// Values are layered: the embedded config.yaml first, then $CONF_DIR/config.yaml
// on top when that file exists (it may set only some keys), then environment
// variables (see the env tags). A CONF_DIR without a config.yaml is not an
// error: the container image ships only the binary.
package config

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/ilyakaznacheev/cleanenv"
)

//go:embed config.yaml
var defaults []byte

// Version is the release version, injected at build time from .lazyver.yaml:
//
//	go build -ldflags "-X github.com/audryus/steganocc/config.Version=1.2.3"
//
// When set it replaces app.version from the YAML; APP_VERSION still wins.
var Version string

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

	if err := cleanenv.ParseYAML(bytes.NewReader(defaults), &cfg); err != nil {
		return cfg, fmt.Errorf("config: parse embedded defaults: %w", err)
	}

	if dir := os.Getenv("CONF_DIR"); dir != "" {
		path := filepath.Join(dir, "config.yaml")
		f, err := os.Open(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			// nothing to override
		case err != nil:
			return cfg, fmt.Errorf("config: open %s: %w", path, err)
		default:
			defer f.Close()
			if err := cleanenv.ParseYAML(f, &cfg); err != nil {
				return cfg, fmt.Errorf("config: parse %s: %w", path, err)
			}
		}
	}

	if Version != "" {
		cfg.App.Version = Version
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return cfg, fmt.Errorf("config: read env: %w", err)
	}
	return cfg, nil
}
