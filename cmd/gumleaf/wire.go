package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/go-git/go-git/v5/plumbing/transport"

	"github.com/najeen182/gumleaf/internal/app"
	"github.com/najeen182/gumleaf/internal/config"
	"github.com/najeen182/gumleaf/internal/docker"
	"github.com/najeen182/gumleaf/internal/gitops"
	"github.com/najeen182/gumleaf/internal/registry"
	"github.com/najeen182/gumleaf/internal/targets"
)

// cloneDirPerm keeps clones, which may contain private config, owner-only.
const cloneDirPerm = 0o700

const envDockerHost = "DOCKER_HOST"

// newUpdater wires gumleaf from config. Repositories are opened lazily on
// the first check; the returned func closes them and must be called.
func newUpdater(cfg config.Config, dryRun bool) (*app.Updater, func() error, error) {
	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.Level()}))
	source := &targets.Source{
		Static:      targets.FromConfig(cfg.Repositories),
		Credentials: cfg.Credentials,
		Open:        opener(cfg),
		Log:         log,
	}
	if cfg.Discovery == config.DiscoveryDocker {
		client, err := docker.New(dockerHost(cfg.DockerHost))
		if err != nil {
			return nil, nil, err
		}
		source.Docker = client
	}

	updater := &app.Updater{
		Source:   source,
		Registry: registry.New(cfg.RegistryTimeout),
		Log:      log,
		DryRun:   dryRun,
	}
	return updater, source.Close, nil
}

func opener(cfg config.Config) targets.Opener {
	return func(ctx context.Context, spec targets.Spec) (targets.Repo, error) {
		auth, err := gitAuth(spec.Auth)
		if err != nil {
			return nil, err
		}
		dir := cfg.CloneDir(spec.Name)
		if err := os.MkdirAll(filepath.Dir(dir), cloneDirPerm); err != nil {
			return nil, fmt.Errorf("create %s: %w", filepath.Dir(dir), err)
		}
		return gitops.Open(ctx, gitops.Options{
			URL:    spec.URL,
			Branch: spec.Branch,
			Dir:    dir,
			Auth:   auth,
			Author: gitops.Author{Name: cfg.Author.Name, Email: cfg.Author.Email},
		})
	}
}

// dockerHost picks the config value, then DOCKER_HOST, then the local socket.
func dockerHost(configured string) string {
	for _, host := range []string{configured, os.Getenv(envDockerHost)} {
		if host != "" {
			return host
		}
	}
	return docker.DefaultHost
}

// gitAuth picks SSH or token auth. With neither configured it returns nil,
// which works for public HTTPS clones and local paths but not for pushing
// to most hosts.
func gitAuth(a config.Auth) (transport.AuthMethod, error) {
	if a.SSHKeyFile != "" {
		return gitops.SSHKeyAuth(a.SSHKeyFile, a.SSHPassphrase())
	}
	token, err := a.Token()
	if err != nil || token == "" {
		return nil, err
	}
	return gitops.TokenAuth(token), nil
}
