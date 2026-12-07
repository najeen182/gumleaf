package gitops

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing"
)

// Sync fetches the remote branch and resets the clone to it, dropping any
// local commits or edits. A failed push from an earlier run is thrown away
// here and retried from fresh state on the next check. The branch is fetched
// by name, so a clone made for another branch follows a changed config.
func (r *Repo) Sync(ctx context.Context) error {
	local := plumbing.NewBranchReferenceName(r.opts.Branch)
	remote := plumbing.NewRemoteReferenceName(remoteName, r.opts.Branch)
	err := r.git.FetchContext(ctx, &git.FetchOptions{
		RemoteName: remoteName,
		Auth:       r.opts.Auth,
		RefSpecs:   []config.RefSpec{config.RefSpec("+" + local + ":" + remote)},
		Force:      true,
	})
	if err != nil && !errors.Is(err, git.NoErrAlreadyUpToDate) {
		return fmt.Errorf("fetch %s: %w", r.opts.URL, err)
	}
	return r.reset()
}

// reset points the local branch at the last fetched remote branch and
// discards every local change.
func (r *Repo) reset() error {
	local := plumbing.NewBranchReferenceName(r.opts.Branch)
	remote := plumbing.NewRemoteReferenceName(remoteName, r.opts.Branch)
	ref, err := r.git.Reference(remote, true)
	if err != nil {
		return fmt.Errorf("find remote branch %s: %w", r.opts.Branch, err)
	}
	if err := r.checkout(local, ref.Hash()); err != nil {
		return err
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

// checkout points the local branch at hash and makes it HEAD, so commits
// land on the branch that gets pushed.
func (r *Repo) checkout(branch plumbing.ReferenceName, hash plumbing.Hash) error {
	refs := []*plumbing.Reference{
		plumbing.NewHashReference(branch, hash),
		plumbing.NewSymbolicReference(plumbing.HEAD, branch),
	}
	for _, ref := range refs {
		if err := r.git.Storer.SetReference(ref); err != nil {
			return fmt.Errorf("set %s: %w", ref.Name(), err)
		}
	}
	return nil
}
