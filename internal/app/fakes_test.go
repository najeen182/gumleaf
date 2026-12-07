package app

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"
)

type commit struct {
	message string
	paths   []string
	// branch is set for a push to a merge request branch.
	branch string
	body   string
}

type fakeRepo struct {
	files   map[string]string
	base    map[string]string // file contents on the base branch
	commits []commit
	synced  int
	syncErr error
}

func (r *fakeRepo) Sync(context.Context) error { r.synced++; return r.syncErr }

func (r *fakeRepo) ReadFile(path string) ([]byte, error) {
	data, ok := r.files[path]
	if !ok {
		return nil, &fs.PathError{Op: "read", Path: path, Err: fs.ErrNotExist}
	}
	return []byte(data), nil
}

func (r *fakeRepo) WriteFile(path string, data []byte) error {
	r.files[path] = string(data)
	return nil
}

// PushBranch records the commit with the file as written, then puts the
// file back, as the real clone resets to the base branch.
func (r *fakeRepo) PushBranch(_ context.Context, branch, message string, paths ...string) (string, error) {
	r.commits = append(r.commits, commit{message: message, paths: paths, branch: branch, body: r.files[paths[0]]})
	r.files[paths[0]] = r.base[paths[0]]
	return fmt.Sprintf("hash%d", len(r.commits)), nil
}

func (r *fakeRepo) CommitAndPush(_ context.Context, message string, paths ...string) (string, error) {
	r.commits = append(r.commits, commit{message: message, paths: paths})
	return fmt.Sprintf("hash%d", len(r.commits)), nil
}

func day(n int) time.Time { return time.Date(2026, 12, n, 9, 0, 0, 0, time.UTC) }

// newUpdater wires one repository holding files.
func newUpdater(repo *fakeRepo, files ...string) *Updater {
	return &Updater{
		Source:   StaticSource{{Name: "deploy", Repo: repo, Files: files}},
		Registry: newRegistry(),
		Log:      slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}
