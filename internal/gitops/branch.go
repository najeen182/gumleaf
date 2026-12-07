package gitops

import (
	"context"
	"errors"
	"fmt"

	"github.com/go-git/go-git/v5/plumbing"
)

// PushBranch commits paths on top of the base branch and force-pushes the
// result to branch, for a merge request. The base branch is never pushed,
// and the clone is reset to it afterwards so the next file starts clean.
func (r *Repo) PushBranch(ctx context.Context, branch, message string, paths ...string) (string, error) {
	target := plumbing.NewBranchReferenceName(branch)
	if err := target.Validate(); err != nil || branch == r.opts.Branch {
		return "", fmt.Errorf("can't push to branch %q", branch)
	}
	hash, err := r.commit(message, paths...)
	if err != nil {
		return "", errors.Join(err, r.reset())
	}
	source := plumbing.NewBranchReferenceName(r.opts.Branch)
	pushErr := r.push(ctx, "+"+source.String()+":"+target.String())
	if pushErr != nil {
		pushErr = fmt.Errorf("push %s: %w", branch, pushErr)
	}
	if err := errors.Join(pushErr, r.reset()); err != nil {
		return "", err
	}
	return hash, nil
}
