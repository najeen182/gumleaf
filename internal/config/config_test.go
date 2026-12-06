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
repositories:
  - url: https://github.com/example/Deploy.git
    compose_files: [stacks/web/docker-compose.yml]
  - url: git@gitlab.com:example/apps.git
    compose_files: [api/docker-compose.yml]
`))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Interval != DefaultInterval || cfg.Author.Name != DefaultAuthorName || cfg.LogLevel != DefaultLogLevel {
		t.Errorf("defaults not applied: %+v", cfg)
	}
	if got := cfg.Repositories[0].Name + "," + cfg.Repositories[1].Name; got != "deploy,apps" {
		t.Errorf("names = %s, want deploy,apps", got)
	}
	if got := cfg.CloneDir(cfg.Repositories[1].Name); got != filepath.Join(DefaultDataDir, "repos", "apps") {
		t.Errorf("clone dir = %s", got)
	}
}

func TestLoadRejects(t *testing.T) {
	repo := func(extra string) string {
		return "repositories:\n  - url: https://example.com/r.git\n    compose_files: [a.yml]\n" + extra
	}
	tests := map[string]string{
		"no repositories":  "interval: 5m\n",
		"missing url":      "repositories:\n  - name: x\n    compose_files: [a.yml]\n",
		"no compose files": "repositories:\n  - url: https://example.com/r.git\n",
		"escaping path":    "repositories:\n  - url: x\n    compose_files: [../a.yml]\n",
		"absolute path":    "repositories:\n  - url: x\n    compose_files: [/etc/a.yml]\n",
		"bad name":         repo("    name: ../etc\n"),
		"duplicate name":   repo("  - url: https://other.com/r.git\n    compose_files: [b.yml]\n"),
		"short interval":   repo("interval: 10s\n"),
		"bad log level":    repo("log_level: loud\n"),
		"typo in key":      repo("intervall: 5m\n"),
		"two auth methods": repo("    auth: {token_env: A, ssh_key_file: k}\n"),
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
		"repositories: [{url: x, compose_files: [a.yml]}]", "interval: 15m", "registry_timeout: 10s",
	}, "\n")))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Interval != 15*time.Minute || cfg.RegistryTimeout != 10*time.Second {
		t.Errorf("got interval %s, timeout %s", cfg.Interval, cfg.RegistryTimeout)
	}
}
