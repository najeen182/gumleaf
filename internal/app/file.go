package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/najeen182/gumleaf/internal/config"
)

// processFile bumps every managed service in one compose file and pushes a
// single commit for it. Services that could be bumped are committed even if
// another service in the same file failed.
func (u *Updater) processFile(ctx context.Context, path string) error {
	data, err := u.Repo.ReadFile(path)
	if err != nil {
		return err
	}
	overrides, err := u.loadOverrides(path)
	if err != nil {
		return err
	}

	updated, bumps, bumpErr := u.bumpImages(ctx, data, overrides)
	if len(bumps) == 0 {
		u.Log.Debug("up to date", "file", path)
		return bumpErr
	}
	for _, b := range bumps {
		u.Log.Info("newer image", "file", path, "service", b.Service, "from", b.From, "to", b.To, "dry_run", u.DryRun)
	}
	if u.DryRun {
		return bumpErr
	}

	if err := u.Repo.WriteFile(path, updated); err != nil {
		return errors.Join(bumpErr, err)
	}
	hash, err := u.Repo.CommitAndPush(ctx, commitMessage(path, bumps), path)
	if err != nil {
		return errors.Join(bumpErr, err)
	}
	u.Log.Info("pushed", "file", path, "commit", hash)
	return bumpErr
}

// loadOverrides reads the project file next to the compose file, if any.
func (u *Updater) loadOverrides(composePath string) (config.Overrides, error) {
	path := filepath.Join(filepath.Dir(composePath), config.ProjectFile)
	data, err := u.Repo.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", path, err)
	}
	return config.ParseProject(data)
}
