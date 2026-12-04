package app

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
)

type commit struct {
	message string
	paths   []string
}

type fakeRepo struct {
	files   map[string]string
	commits []commit
	synced  int
}

func (r *fakeRepo) Sync(context.Context) error { r.synced++; return nil }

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

func (r *fakeRepo) CommitAndPush(_ context.Context, message string, paths ...string) (string, error) {
	r.commits = append(r.commits, commit{message: message, paths: paths})
	return fmt.Sprintf("hash%d", len(r.commits)), nil
}

type fakeRegistry map[string][]string

func (f fakeRegistry) Tags(_ context.Context, repository string) ([]string, error) {
	tags, ok := f[repository]
	if !ok {
		return nil, fmt.Errorf("repository %s not found", repository)
	}
	return tags, nil
}

func newUpdater(repo *fakeRepo, files ...string) *Updater {
	return &Updater{
		Repo: repo,
		Registry: fakeRegistry{
			"nginx": {"1.27.0", "1.27.3", "1.28.0"},
			"redis": {"7.2.4", "7.2.5", "7.4.0-alpine"},
		},
		Files: files,
		Log:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}
