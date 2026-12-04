package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func writeConfig(t *testing.T, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), DefaultConfigFile)
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadAppliesDefaults(t *testing.T) {
	cfg, err := Load(writeConfig(t, `
repository:
  url: https://github.com/example/deploy.git
compose_files: [stacks/web/docker-compose.yml]
`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Interval != DefaultInterval || cfg.Repository.Dir != DefaultCloneDir {
		t.Errorf("defaults not applied: %+v", cfg)
	}
	if cfg.Author.Name != DefaultAuthorName || cfg.LogLevel != DefaultLogLevel {
		t.Errorf("defaults not applied: %+v", cfg)
	}
}

func TestLoadRejects(t *testing.T) {
	base := "repository:\n  url: https://example.com/r.git\ncompose_files: [a.yml]\n"
	tests := map[string]string{
		"missing url":      "compose_files: [a.yml]\n",
		"no compose files": "repository:\n  url: x\n",
		"escaping path":    "repository:\n  url: x\ncompose_files: [../a.yml]\n",
		"absolute path":    "repository:\n  url: x\ncompose_files: [/etc/a.yml]\n",
		"short interval":   base + "interval: 10s\n",
		"bad log level":    base + "log_level: loud\n",
		"typo in key":      base + "intervall: 5m\n",
		"two auth methods": "repository:\n  url: x\n  auth:\n    token_env: A\n    ssh_key_file: k\ncompose_files: [a.yml]\n",
	}
	for name, body := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := Load(writeConfig(t, body)); err == nil {
				t.Error("expected error")
			}
		})
	}
}

func TestTokenSources(t *testing.T) {
	t.Setenv("GUMLEAF_TEST_TOKEN", " secret \n")
	if got, err := (Auth{TokenEnv: "GUMLEAF_TEST_TOKEN"}).Token(); err != nil || got != "secret" {
		t.Errorf("env token = %q, %v", got, err)
	}

	file := writeConfig(t, "from-file\n")
	if got, err := (Auth{TokenFile: file}).Token(); err != nil || got != "from-file" {
		t.Errorf("file token = %q, %v", got, err)
	}

	t.Setenv("GUMLEAF_EMPTY", "")
	if _, err := (Auth{TokenEnv: "GUMLEAF_EMPTY"}).Token(); err == nil {
		t.Error("expected error for empty token variable")
	}
}

func TestDurationsParse(t *testing.T) {
	cfg, err := Load(writeConfig(t, strings.Join([]string{
		"repository: {url: x}", "compose_files: [a.yml]", "interval: 15m", "registry_timeout: 10s",
	}, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Interval != 15*time.Minute || cfg.RegistryTimeout != 10*time.Second {
		t.Errorf("got interval %s, timeout %s", cfg.Interval, cfg.RegistryTimeout)
	}
}
