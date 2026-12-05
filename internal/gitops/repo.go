// Package gitops keeps a local clone of the deployment repository in sync and
// pushes image bumps back to it.
package gitops

import (
	"context"
	"errors"
	"fmt"
	"os"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/transport"
)

const remoteName = "origin"

// DefaultBranch is used when Options.Branch is empty.
const DefaultBranch = "main"

// Author is the identity gumleaf commits as.
type Author struct {
	Name  string
	Email string
}

// Options describes the repository gumleaf manages.
type Options struct {
	URL    string
	Branch string
	// Dir is the local clone. gumleaf owns it and may discard changes in it.
	Dir    string
	Auth   transport.AuthMethod
	Author Author
}

// Repo is a local clone that gumleaf reads compose files from and commits to.
type Repo struct {
	opts Options
	git  *git.Repository
	root *os.Root
}

// Open opens the clone in opts.Dir, cloning it first if it does not exist.
func Open(ctx context.Context, opts Options) (*Repo, error) {
	if opts.Branch == "" {
		opts.Branch = DefaultBranch
	}
	repo, err := git.PlainOpen(opts.Dir)
	if errors.Is(err, git.ErrRepositoryNotExists) {
		repo, err = git.PlainCloneContext(ctx, opts.Dir, false, &git.CloneOptions{
			URL:           opts.URL,
			Auth:          opts.Auth,
			ReferenceName: plumbing.NewBranchReferenceName(opts.Branch),
			SingleBranch:  true,
		})
	}
	if err != nil {
		return nil, fmt.Errorf("open repository in %s: %w", opts.Dir, err)
	}
	if err := checkRemote(repo, opts.URL); err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(opts.Dir)
	if err != nil {
		return nil, fmt.Errorf("open %s: %w", opts.Dir, err)
	}
	return &Repo{opts: opts, git: repo, root: root}, nil
}

// Close releases the handle on the clone directory.
func (r *Repo) Close() error {
	return r.root.Close()
}

// checkRemote stops gumleaf from pushing to a different repository when the
// clone directory is reused with a changed URL.
func checkRemote(repo *git.Repository, url string) error {
	remote, err := repo.Remote(remoteName)
	if err != nil {
		return fmt.Errorf("read remote %s: %w", remoteName, err)
	}
	urls := remote.Config().URLs
	if len(urls) == 0 || urls[0] != url {
		return fmt.Errorf("clone points at %v, expected %s; remove the directory to re-clone", urls, url)
	}
	return nil
}
