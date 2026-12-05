package config

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"go.yaml.in/yaml/v3"
)

// EnvConfig holds the whole config as YAML. It is meant for setups where
// mounting a file is awkward, like Portainer stacks deployed from Git.
const EnvConfig = "GUMLEAF_CONFIG"

// Load reads, defaults and validates a config file.
func Load(path string) (Config, error) {
	data, err := os.ReadFile(path) //nolint:gosec // the operator chooses this path with -config
	if err != nil {
		return Config{}, fmt.Errorf("read config: %w", err)
	}
	return Parse(data, path)
}

// Parse decodes, defaults and validates config YAML. source names where it
// came from in error messages.
func Parse(data []byte, source string) (Config, error) {
	var cfg Config
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", source, err)
	}
	cfg.applyDefaults()
	if err := cfg.validate(); err != nil {
		return Config{}, fmt.Errorf("%s: %w", source, err)
	}
	return cfg, nil
}

func (c *Config) applyDefaults() {
	setDefault(&c.DataDir, DefaultDataDir)
	setDefault(&c.Author.Name, DefaultAuthorName)
	setDefault(&c.Author.Email, DefaultAuthorEmail)
	setDefault(&c.LogLevel, DefaultLogLevel)
	if c.Interval == 0 {
		c.Interval = DefaultInterval
	}
	for i := range c.Repositories {
		setDefault(&c.Repositories[i].Name, nameFromURL(c.Repositories[i].URL))
	}
}

func setDefault(field *string, value string) {
	if *field == "" {
		*field = value
	}
}

// nameFromURL turns "git@host:team/deploy.git" or "https://host/team/deploy"
// into "deploy".
func nameFromURL(url string) string {
	trimmed := strings.TrimSuffix(strings.TrimRight(url, "/"), ".git")
	return strings.ToLower(trimmed[strings.LastIndexAny(trimmed, "/:")+1:])
}
