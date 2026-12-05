package config

import (
	"bytes"
	"fmt"
	"log/slog"
	"os"
	"time"

	"go.yaml.in/yaml/v3"
)

// Defaults for values left out of gumleaf.yml. Branch and registry timeout
// defaults live in the packages that use them.
const (
	DefaultConfigFile  = "gumleaf.yml"
	DefaultCloneDir    = "/var/lib/gumleaf/repo"
	DefaultAuthorName  = "gumleaf"
	DefaultAuthorEmail = "gumleaf@localhost"
	DefaultInterval    = 5 * time.Minute
	DefaultLogLevel    = "info"
	// MinInterval keeps gumleaf from hammering registries and the Git host.
	MinInterval = time.Minute
)

// Config is the content of gumleaf.yml.
type Config struct {
	Repository      Repository    `yaml:"repository"`
	Author          Author        `yaml:"author"`
	ComposeFiles    []string      `yaml:"compose_files"`
	Interval        time.Duration `yaml:"interval"`
	RegistryTimeout time.Duration `yaml:"registry_timeout"`
	LogLevel        string        `yaml:"log_level"`
}

// Repository is the Git repository holding the compose files.
type Repository struct {
	URL    string `yaml:"url"`
	Branch string `yaml:"branch"`
	Dir    string `yaml:"dir"`
	Auth   Auth   `yaml:"auth"`
}

// Author is the identity used for commits.
type Author struct {
	Name  string `yaml:"name"`
	Email string `yaml:"email"`
}

// Load reads, defaults and validates a config file.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path) //nolint:gosec // the operator chooses this path with -config
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", path, err)
	}
	cfg.applyDefaults()
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", path, err)
	}
	return cfg, nil
}

// Level returns the configured log level. Call it only on a loaded Config.
func (c Config) Level() slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(c.LogLevel)); err != nil {
		return slog.LevelInfo
	}
	return level
}

func (c *Config) applyDefaults() {
	setDefault(&c.Repository.Dir, DefaultCloneDir)
	setDefault(&c.Author.Name, DefaultAuthorName)
	setDefault(&c.Author.Email, DefaultAuthorEmail)
	setDefault(&c.LogLevel, DefaultLogLevel)
	if c.Interval == 0 {
		c.Interval = DefaultInterval
	}
}

func setDefault(field *string, value string) {
	if *field == "" {
		*field = value
	}
}
