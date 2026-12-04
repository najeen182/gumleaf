package gitops

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
)

func TestCommitAndPush(t *testing.T) {
	ctx := context.Background()
	remote := newRemote(t)
	r := openClone(t, remote)
	must(t, r.Sync(ctx))

	bumped := strings.Replace(composeBody, "1.27.0", "1.27.3", 1)
	must(t, r.WriteFile(composeFile, []byte(bumped)))
	hash, err := r.CommitAndPush(ctx, "bump web to nginx:1.27.3", composeFile)
	must(t, err)

	head := remoteHead(t, remote)
	if head.Hash.String() != hash || head.Message != "bump web to nginx:1.27.3" {
		t.Errorf("remote head is %s %q", head.Hash, head.Message)
	}
	if head.Author.Name != "gumleaf" {
		t.Errorf("author = %q, want gumleaf", head.Author.Name)
	}
}

func TestNothingToCommit(t *testing.T) {
	r := openClone(t, newRemote(t))
	_, err := r.CommitAndPush(context.Background(), "noop", composeFile)
	if !errors.Is(err, ErrNothingToCommit) {
		t.Errorf("got %v, want ErrNothingToCommit", err)
	}
}

func TestSyncDiscardsLocalEdits(t *testing.T) {
	ctx := context.Background()
	r := openClone(t, newRemote(t))
	must(t, r.WriteFile(composeFile, []byte("broken")))
	must(t, r.Sync(ctx))

	data, err := r.ReadFile(composeFile)
	must(t, err)
	if string(data) != composeBody {
		t.Errorf("local edit survived sync: %q", data)
	}
}

func TestPathsStayInsideClone(t *testing.T) {
	r := openClone(t, newRemote(t))
	for _, path := range []string{"../outside.yml", "/etc/passwd", ".git/config", filepath.Join(".git", "HEAD")} {
		if _, err := r.ReadFile(path); err == nil {
			t.Errorf("ReadFile(%q) should fail", path)
		}
		if err := r.WriteFile(path, nil); err == nil {
			t.Errorf("WriteFile(%q) should fail", path)
		}
	}
}

func TestOpenRejectsDifferentRemote(t *testing.T) {
	r := openClone(t, newRemote(t))
	_, err := Open(context.Background(), Options{URL: newRemote(t), Dir: r.opts.Dir})
	if err == nil {
		t.Error("expected error when reusing a clone for another repository")
	}
}
