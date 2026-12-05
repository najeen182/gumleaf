package gitops

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

const (
	composeFile = "docker-compose.yml"
	composeBody = "services:\n  web:\n    image: nginx:1.27.0\n"
)

// newRemote creates a bare repository on main holding one compose file and
// returns its path, which go-git accepts as a URL.
func newRemote(t *testing.T) string {
	t.Helper()
	seedDir, remoteDir := t.TempDir(), t.TempDir()

	seed, err := git.PlainInitWithOptions(seedDir, &git.PlainInitOptions{
		InitOptions: git.InitOptions{DefaultBranch: plumbing.NewBranchReferenceName(DefaultBranch)},
	})
	must(t, err)
	must(t, os.WriteFile(filepath.Join(seedDir, composeFile), []byte(composeBody), 0o644))
	wt, err := seed.Worktree()
	must(t, err)
	_, err = wt.Add(composeFile)
	must(t, err)
	_, err = wt.Commit("initial", &git.CommitOptions{
		Author: &object.Signature{Name: "dev", Email: "dev@example.com", When: time.Now()},
	})
	must(t, err)

	_, err = git.PlainClone(remoteDir, true, &git.CloneOptions{URL: seedDir})
	must(t, err)
	return remoteDir
}

func openClone(t *testing.T, url string) *Repo {
	t.Helper()
	r, err := Open(context.Background(), Options{
		URL:    url,
		Dir:    filepath.Join(t.TempDir(), "clone"),
		Author: Author{Name: "gumleaf", Email: "gumleaf@example.com"},
	})
	must(t, err)
	t.Cleanup(func() { must(t, r.Close()) })
	return r
}

func remoteHead(t *testing.T, url string) *object.Commit {
	t.Helper()
	repo, err := git.PlainOpen(url)
	must(t, err)
	ref, err := repo.Reference(plumbing.NewBranchReferenceName(DefaultBranch), true)
	must(t, err)
	commit, err := repo.CommitObject(ref.Hash())
	must(t, err)
	return commit
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
