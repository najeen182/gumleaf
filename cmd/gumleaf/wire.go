package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/go-git/go-git/v5/plumbing/transport"

	"github.com/najeen182/gumleaf/internal/app"
	"github.com/najeen182/gumleaf/internal/config"
	"github.com/najeen182/gumleaf/internal/gitops"
	"github.com/najeen182/gumleaf/internal/registry"
)

// cloneDirPerm keeps clones, which may contain private config, owner-only.
const cloneDirPerm = 0o700

// newUpdater opens every configured repository. The returned func closes
// them all and must be called when done.
func newUpdater(ctx context.Context, cfg config.Config, dryRun bool) (*app.Updater, func() error, error) {
	var repos []*gitops.Repo
	closeAll := func() error {
		var errs []error
		for _, r := range repos {
			errs = append(errs, r.Close())
		}
		return errors.Join(errs...)
	}

	targets := make([]app.Target, 0, len(cfg.Repositories))
	for _, rc := range cfg.Repositories {
		repo, err := openRepo(ctx, cfg, rc)
		if err != nil {
			return nil, nil, errors.Join(fmt.Errorf("repository %s: %w", rc.Name, err), closeAll())
		}
		repos = append(repos, repo)
		targets = append(targets, app.Target{Name: rc.Name, Repo: repo, Files: rc.ComposeFiles})
	}

	updater := &app.Updater{
		Targets:  targets,
		Registry: registry.New(cfg.RegistryTimeout),
		Log:      slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.Level()})),
		DryRun:   dryRun,
	}
	return updater, closeAll, nil
}

func openRepo(ctx context.Context, cfg config.Config, rc config.Repository) (*gitops.Repo, error) {
	auth, err := gitAuth(rc.Auth)
	if err != nil {
		return nil, err
	}
	dir := cfg.CloneDir(rc)
	if err := os.MkdirAll(filepath.Dir(dir), cloneDirPerm); err != nil {
		return nil, fmt.Errorf("create %s: %w", filepath.Dir(dir), err)
	}
	return gitops.Open(ctx, gitops.Options{
		URL:    rc.URL,
		Branch: rc.Branch,
		Dir:    dir,
		Auth:   auth,
		Author: gitops.Author{Name: cfg.Author.Name, Email: cfg.Author.Email},
	})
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
