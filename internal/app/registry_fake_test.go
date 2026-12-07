package app

import (
	"context"
	"fmt"
	"time"

	"github.com/najeen182/gumleaf/internal/domain"
)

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
