package gitops

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing/object"
)

const gitDir = ".git"

// ErrNothingToCommit is returned when the files are unchanged.
var ErrNothingToCommit = errors.New("nothing to commit")

// ReadFile reads a file inside the clone. Paths that leave the clone, follow
// a symlink out of it, or point into .git are rejected.
func (r *Repo) ReadFile(path string) ([]byte, error) {
	if err := checkPath(path); err != nil {
		return nil, err
	}
	return r.root.ReadFile(path)
}

// WriteFile replaces a file inside the clone, keeping its permissions.
func (r *Repo) WriteFile(path string, data []byte) error {
	if err := checkPath(path); err != nil {
		return err
	}
	info, err := r.root.Stat(path)
	if err != nil {
		return err
	}
	return r.root.WriteFile(path, data, info.Mode().Perm())
}

// CommitAndPush commits paths with message and pushes the branch. It returns
// the new commit hash.
func (r *Repo) CommitAndPush(ctx context.Context, message string, paths ...string) (string, error) {
	hash, err := r.commit(message, paths...)
	if err != nil {
		return "", err
	}
	branch := "refs/heads/" + r.opts.Branch
	if err := r.push(ctx, branch+":"+branch); err != nil {
		return "", fmt.Errorf("push %s: %w", r.opts.Branch, err)
	}
	return hash, nil
}

// commit stages paths and commits them on the current branch.
func (r *Repo) commit(message string, paths ...string) (string, error) {
	wt, err := r.git.Worktree()
	if err != nil {
		return "", fmt.Errorf("open worktree: %w", err)
	}
	for _, path := range paths {
		if _, err := wt.Add(filepath.ToSlash(path)); err != nil {
			return "", fmt.Errorf("stage %s: %w", path, err)
		}
	}
	status, err := wt.Status()
	if err != nil {
		return "", fmt.Errorf("read status: %w", err)
	}
	if status.IsClean() {
		return "", ErrNothingToCommit
	}

	author := &object.Signature{Name: r.opts.Author.Name, Email: r.opts.Author.Email, When: time.Now()}
	hash, err := wt.Commit(message, &git.CommitOptions{Author: author})
	if err != nil {
		return "", fmt.Errorf("commit: %w", err)
	}
	return hash.String(), nil
}

func (r *Repo) push(ctx context.Context, refspec string) error {
	return r.git.PushContext(ctx, &git.PushOptions{
		RemoteName: remoteName,
		Auth:       r.opts.Auth,
		RefSpecs:   []config.RefSpec{config.RefSpec(refspec)},
	})
}

func checkPath(path string) error {
	if !filepath.IsLocal(path) {
		return fmt.Errorf("path %q is outside the repository", path)
	}
	first, _, _ := strings.Cut(filepath.ToSlash(filepath.Clean(path)), "/")
	if first == gitDir {
		return fmt.Errorf("path %q is inside %s", path, gitDir)
	}
	return nil
}
