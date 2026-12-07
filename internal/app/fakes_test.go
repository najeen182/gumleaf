package app

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/najeen182/gumleaf/internal/domain"
)

type commit struct {
	message string
	paths   []string
}

type fakeRepo struct {
	files   map[string]string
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

func (r *fakeRepo) CommitAndPush(_ context.Context, message string, paths ...string) (string, error) {
	r.commits = append(r.commits, commit{message: message, paths: paths})
	return fmt.Sprintf("hash%d", len(r.commits)), nil
}

// fakeRegistry serves fixed tags and build dates, and counts lookups per
// repository.
type fakeRegistry struct {
	tags   map[string][]string
	builds map[string]time.Time
	calls  map[string]int
}

func newRegistry() *fakeRegistry {
	return &fakeRegistry{
		tags: map[string][]string{
			"nginx": {"1.27.0", "1.27.3", "1.28.0"},
			"redis": {"7.2.4", "7.2.5", "7.4.0-alpine"},
			"api":   {"develop-aaa", "develop-ccc", "develop-bbb", "develop-latest", "feature-ddd"},
		},
		builds: map[string]time.Time{
			"api:develop-aaa":    day(1),
			"api:develop-bbb":    day(3),
			"api:develop-ccc":    day(2),
			"api:develop-latest": day(3),
			"api:feature-ddd":    day(9),
		},
		calls: map[string]int{},
	}
}

func (f *fakeRegistry) Tags(_ context.Context, repository string) ([]string, error) {
	f.calls[repository]++
	tags, ok := f.tags[repository]
	if !ok {
		return nil, fmt.Errorf("repository %s not found", repository)
	}
	return tags, nil
}

func (f *fakeRegistry) Created(_ context.Context, repository, tag string) (time.Time, error) {
	f.calls[repository+":"+tag]++
	at, ok := f.builds[repository+":"+tag]
	if !ok {
		return time.Time{}, domain.ErrTagNotFound
	}
	return at, nil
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
