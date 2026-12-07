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

// Repo is a Git checkout that holds compose files.
type Repo interface {
	Sync(ctx context.Context) error
	ReadFile(path string) ([]byte, error)
	WriteFile(path string, data []byte) error
	CommitAndPush(ctx context.Context, message string, paths ...string) (string, error)
	PushBranch(ctx context.Context, branch, message string, paths ...string) (string, error)
}

// Target is one repository and the compose files to watch in it.
type Target struct {
	Name  string
	Repo  Repo
	Files []string
	// Base is the branch bumps are proposed against.
	Base string
	// Requests, when set, turns pushing into opening merge requests.
	Requests MergeRequests
}

// Source returns the repositories to check. It is asked again on every
// cycle, so repositories can come and go while gumleaf runs.
type Source interface {
	Targets(ctx context.Context) ([]Target, error)
}

// StaticSource is a fixed list of targets.
type StaticSource []Target

// Targets returns the list as is.
func (s StaticSource) Targets(context.Context) ([]Target, error) { return s, nil }

// Updater finds newer images for compose services and commits the bumps.
type Updater struct {
	Source   Source
	Registry Registry
	Log      *slog.Logger
	// DryRun logs what would change without writing or pushing.
	DryRun bool

	builds *buildCache
}

// RunOnce checks every repository. A broken repository or file does not stop
// the others; all errors are returned together.
func (u *Updater) RunOnce(ctx context.Context) error {
	targets, err := u.Source.Targets(ctx)
	errs := []error{err}
	tags := newTagCache(u.Registry)
	if u.builds == nil {
		u.builds = newBuildCache(u.Registry)
	}
	for _, target := range targets {
		j := job{repo: target.Repo, tags: tags, builds: u.builds, log: u.Log.With("repo", target.Name), dryRun: u.DryRun,
			base: target.Base, requests: target.Requests}
		if err := j.run(ctx, target.Files); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", target.Name, err))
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
