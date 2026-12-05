package main

import (
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/najeen182/gumleaf/internal/config"
)

const inlineConfig = "repositories: [{url: https://example.com/deploy.git, compose_files: [a.yml]}]"

func parseFlags(t *testing.T, args ...string) (*flag.FlagSet, string) {
	t.Helper()
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	path := flags.String(configFlag, "missing.yml", "")
	if err := flags.Parse(args); err != nil {
		t.Fatal(err)
	}
	return flags, *path
}

func TestLoadConfigFromEnv(t *testing.T) {
	t.Setenv(config.EnvConfig, inlineConfig)
	flags, path := parseFlags(t)
	cfg, err := loadConfig(flags, path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Repositories[0].Name != "deploy" {
		t.Errorf("got %+v", cfg.Repositories)
	}
}

func TestLoadConfigFromFile(t *testing.T) {
	t.Setenv(config.EnvConfig, "")
	file := filepath.Join(t.TempDir(), "gumleaf.yml")
	if err := os.WriteFile(file, []byte(inlineConfig), 0o600); err != nil {
		t.Fatal(err)
	}
	flags, path := parseFlags(t, "-config", file)
	if _, err := loadConfig(flags, path); err != nil {
		t.Fatal(err)
	}
}

func TestLoadConfigRefusesBoth(t *testing.T) {
	t.Setenv(config.EnvConfig, inlineConfig)
	flags, path := parseFlags(t, "-config", "gumleaf.yml")
	if _, err := loadConfig(flags, path); err == nil {
		t.Error("expected error when both -config and GUMLEAF_CONFIG are set")
	}
}
