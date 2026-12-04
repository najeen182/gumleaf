// Package app runs the check, decide and commit cycle.
package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
)

// TagLister lists the tags published for an image repository.
type TagLister interface {
	Tags(ctx context.Context, repository string) ([]string, error)
}

// Repo is the Git checkout that holds the compose files.
type Repo interface {
	Sync(ctx context.Context) error
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte) error
	CommitAndPush(ctx context.Context, message string, paths ...string) (string, error)
}

// Updater finds newer images for compose services and commits the bumps.
type Updater struct {
	Repo     Repo
	Registry TagLister
	Files    []string
	Log      *slog.Logger
	// DryRun logs what would change without writing or pushing.
	DryRun bool
}

// RunOnce syncs the repository and checks every compose file. A broken file
// does not stop the others; all errors are returned together.
func (u *Updater) RunOnce(ctx context.Context) error {
	if err := u.Repo.Sync(ctx); err != nil {
		return fmt.Errorf("sync repository: %w", err)
	}
	var errs []error
	for _, path := range u.Files {
		if err := u.processFile(ctx, path); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", path, err))
		}
	}
	return errors.Join(errs...)
}

// Run checks immediately and then every interval until ctx is cancelled.
func (u *Updater) Run(ctx context.Context, interval time.Duration) error {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := u.RunOnce(ctx); err != nil && ctx.Err() == nil {
			u.Log.Error("check failed", "err", err)
		}
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
	}
}
