package gitops

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// Sync fetches the remote branch and resets the clone to it, dropping any
// local commits or edits. A failed push from an earlier run is thrown away
// here and retried from fresh state on the next check.
func (r *Repo) Sync(ctx context.Context) error {
	err := r.git.FetchContext(ctx, &git.FetchOptions{
		RemoteName: remoteName,
		Auth:       r.opts.Auth,
		Force:      true,
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return fmt.Errorf("fetch %s: %w", r.opts.URL, err)
	}

	ref, err := r.git.Reference(plumbing.NewRemoteReferenceName(remoteName, r.opts.Branch), true)
	if err != nil {
		return fmt.Errorf("find remote branch %s: %w", r.opts.Branch, err)
	}
	wt, err := r.git.Worktree()
	if err != nil {
		return fmt.Errorf("open worktree: %w", err)
	}
	if err := wt.Reset(&git.ResetOptions{Commit: ref.Hash(), Mode: git.HardReset}); err != nil {
		return fmt.Errorf("reset to %s: %w", ref.Hash(), err)
	}
	if err := wt.Clean(&git.CleanOptions{Dir: true}); err != nil {
		return fmt.Errorf("clean worktree: %w", err)
	}
	return nil
}
