package gitops

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

const otherBranch = "release"

// TestSyncFollowsChangedBranch reopens a clone made for main with another
// branch, as happens when the config changes, and pushes to the new branch.
func TestSyncFollowsChangedBranch(t *testing.T) {
	ctx := context.Background()
	remote := newRemote(t)
	addBranch(t, remote, otherBranch)
	dir := filepath.Join(t.TempDir(), "clone")

	first, err := Open(ctx, Options{URL: remote, Dir: dir})
	must(t, err)
	must(t, first.Sync(ctx))
	must(t, first.Close())

	r, err := Open(ctx, Options{URL: remote, Dir: dir, Branch: otherBranch,
		Author: Author{Name: "gumleaf", Email: "gumleaf@example.com"}})
	must(t, err)
	defer func() { must(t, r.Close()) }()
	must(t, r.Sync(ctx))

	bumped := strings.Replace(composeBody, "1.27.0", "1.27.3", 1)
	must(t, r.WriteFile(composeFile, []byte(bumped)))
	hash, err := r.CommitAndPush(ctx, "bump web", composeFile)
	must(t, err)

	if got := branchHead(t, remote, otherBranch); got != hash {
		t.Errorf("%s is at %s, want %s", otherBranch, got, hash)
	}
	if remoteHead(t, remote).Hash.String() == hash {
		t.Error("commit was pushed to main")
	}
}

func addBranch(t *testing.T, remote, name string) {
	t.Helper()
	repo, err := git.PlainOpen(remote)
	must(t, err)
	head, err := repo.Reference(plumbing.NewBranchReferenceName(DefaultBranch), true)
	must(t, err)
	must(t, repo.Storer.SetReference(plumbing.NewHashReference(plumbing.NewBranchReferenceName(name), head.Hash())))
}

func branchHead(t *testing.T, remote, name string) string {
	t.Helper()
	repo, err := git.PlainOpen(remote)
	must(t, err)
	ref, err := repo.Reference(plumbing.NewBranchReferenceName(name), true)
	must(t, err)
	return ref.Hash().String()
}
