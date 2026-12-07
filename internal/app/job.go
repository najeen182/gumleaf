package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"path/filepath"

	"github.com/najeen182/gumleaf/internal/config"
)

// job is one check of one repository.
type job struct {
	repo   Repo
	tags   TagLister
	builds BuildDater
	log    *slog.Logger
	dryRun bool
	// base and requests are set in merge request mode.
	base     string
	requests MergeRequests
}

// run syncs the repository and processes each compose file in it.
func (j job) run(ctx context.Context, files []string) error {
	if err := j.repo.Sync(ctx); err != nil {
		return fmt.Errorf("sync: %w", err)
	}
	var errs []error
	for _, path := range files {
		if err := j.processFile(ctx, path); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", path, err))
		}
	}
	return errors.Join(errs...)
}

// processFile bumps every managed service in one compose file and pushes a
// single commit for it. Services that could be bumped are committed even if
// another service in the same file failed.
func (j job) processFile(ctx context.Context, path string) error {
	data, err := j.repo.ReadFile(path)
	if err != nil {
		return err
	}
	overrides, err := j.loadOverrides(path)
	if err != nil {
		return err
	}

	updated, bumps, bumpErr := j.bumpImages(ctx, data, overrides)
	if len(bumps) == 0 {
		j.log.Debug("up to date", "file", path)
		return bumpErr
	}
	for _, b := range bumps {
		j.log.Info("newer image", "file", path, "service", b.Service, "from", b.From, "to", b.To, "dry_run", j.dryRun)
	}
	if j.dryRun {
		return bumpErr
	}
	if j.requests != nil {
		return errors.Join(bumpErr, j.propose(ctx, path, updated, bumps))
	}

	if err := j.repo.WriteFile(path, updated); err != nil {
		return errors.Join(bumpErr, err)
	}
	hash, err := j.repo.CommitAndPush(ctx, commitMessage(path, bumps), path)
	if err != nil {
		return errors.Join(bumpErr, err)
	}
	j.log.Info("pushed", "file", path, "commit", hash)
	return bumpErr
}

// loadOverrides reads the project file next to the compose file, if any.
func (j job) loadOverrides(composePath string) (config.Overrides, error) {
	path := filepath.Join(filepath.Dir(composePath), config.ProjectFile)
	data, err := j.repo.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return config.ParseProject(data)
}
