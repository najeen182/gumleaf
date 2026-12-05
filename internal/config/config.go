package config

import (
	"log/slog"
	"path/filepath"
	"time"
)

// Defaults for values left out of gumleaf.yml. Branch and registry timeout
// defaults live in the packages that use them.
const (
	DefaultConfigFile  = "gumleaf.yml"
	DefaultDataDir     = "/var/lib/gumleaf"
	DefaultAuthorName  = "gumleaf"
	DefaultAuthorEmail = "gumleaf@localhost"
	DefaultInterval    = 5 * time.Minute
	DefaultLogLevel    = "info"
	// MinInterval keeps gumleaf from hammering registries and Git hosts.
	MinInterval = time.Minute
)

// reposDir holds one clone per repository inside the data directory.
const reposDir = "repos"

// Config is the content of gumleaf.yml.
type Config struct {
	Repositories    []Repository  `yaml:"repositories"`
	DataDir         string        `yaml:"data_dir"`
	Author          Author        `yaml:"author"`
	Interval        time.Duration `yaml:"interval"`
	RegistryTimeout time.Duration `yaml:"registry_timeout"`
	LogLevel        string        `yaml:"log_level"`
}

// Repository is one Git repository holding compose files.
type Repository struct {
	// Name labels the repository in logs and names its clone directory.
	// It defaults to the last part of the URL, "deploy" for .../deploy.git.
	Name         string   `yaml:"name"`
	URL          string   `yaml:"url"`
	Branch       string   `yaml:"branch"`
	Auth         Auth     `yaml:"auth"`
	ComposeFiles []string `yaml:"compose_files"`
}

// Author is the identity used for commits.
type Author struct {
	Name  string `yaml:"name"`
	Email string `yaml:"email"`
}

// CloneDir is where gumleaf keeps its own clone of repo.
func (c Config) CloneDir(repo Repository) string {
	return filepath.Join(c.DataDir, reposDir, repo.Name)
}

// Level returns the configured log level. Call it only on a loaded Config.
func (c Config) Level() slog.Level {
	var level slog.Level
	if err := level.UnmarshalText([]byte(c.LogLevel)); err != nil {
		return slog.LevelInfo
	}
	return level
}
