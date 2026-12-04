package main

import (
	"context"
	"log/slog"
	"os"

	"github.com/go-git/go-git/v5/plumbing/transport"

	"github.com/najeen182/gumleaf/internal/app"
	"github.com/najeen182/gumleaf/internal/config"
	"github.com/najeen182/gumleaf/internal/gitops"
	"github.com/najeen182/gumleaf/internal/registry"
)

// newUpdater builds the Updater from config. The returned func closes the
// Git clone and must be called when done.
func newUpdater(ctx context.Context, cfg config.Config, dryRun bool) (*app.Updater, func() error, error) {
	auth, err := gitAuth(cfg.Repository.Auth)
	if err != nil {
		return nil, nil, err
	}
	repo, err := gitops.Open(ctx, gitops.Options{
		URL:    cfg.Repository.URL,
		Branch: cfg.Repository.Branch,
		Dir:    cfg.Repository.Dir,
		Auth:   auth,
		Author: gitops.Author{Name: cfg.Author.Name, Email: cfg.Author.Email},
	})
	if err != nil {
		return nil, nil, err
	}

	updater := &app.Updater{
		Repo:     repo,
		Registry: registry.New(cfg.RegistryTimeout),
		Files:    cfg.ComposeFiles,
		Log:      slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.Level()})),
		DryRun:   dryRun,
	}
	return updater, repo.Close, nil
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
