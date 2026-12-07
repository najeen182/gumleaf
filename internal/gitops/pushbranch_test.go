package gitops

import (
	"context"
	"testing"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

func remoteFile(t *testing.T, url, branch string) string {
	t.Helper()
	repo, err := git.PlainOpen(url)
	must(t, err)
	ref, err := repo.Reference(plumbing.NewBranchReferenceName(branch), true)
	must(t, err)
	commit, err := repo.CommitObject(ref.Hash())
	must(t, err)
	f, err := commit.File(composeFile)
	must(t, err)
	body, err := f.Contents()
	must(t, err)
	return body
}

func TestPushBranchLeavesBaseAlone(t *testing.T) {
	url := newRemote(t)
	r := openClone(t, url)
	ctx := context.Background()
	mainBefore := remoteHead(t, url).Hash

	for _, tag := range []string{"1.27.3", "1.27.5"} {
		must(t, r.Sync(ctx))
		must(t, r.WriteFile(composeFile, []byte("services:\n  web:\n    image: nginx:"+tag+"\n")))
		if _, err := r.PushBranch(ctx, "gumleaf/docker-compose.yml", "bump web", composeFile); err != nil {
			t.Fatal(err)
		}
		if got := remoteFile(t, url, "gumleaf/docker-compose.yml"); got != "services:\n  web:\n    image: nginx:"+tag+"\n" {
			t.Errorf("branch holds %q", got)
		}
		local, err := r.ReadFile(composeFile)
		must(t, err)
		if string(local) != composeBody {
			t.Errorf("clone not reset to base: %q", local)
		}
	}
	if remoteHead(t, url).Hash != mainBefore {
		t.Error("main was pushed")
	}
}

func TestPushBranchRefusesBase(t *testing.T) {
	r := openClone(t, newRemote(t))
	for _, branch := range []string{DefaultBranch, "bad..name", ""} {
		if _, err := r.PushBranch(context.Background(), branch, "m", composeFile); err == nil {
			t.Errorf("pushed to %q", branch)
		}
	}
}
