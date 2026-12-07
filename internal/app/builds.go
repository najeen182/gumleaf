package app

import (
	"context"
	"time"
)

// BuildDater tells when the image under a tag was built.
type BuildDater interface {
	Created(ctx context.Context, repository, tag string) (time.Time, error)
}

// Registry is what gumleaf asks a container registry.
type Registry interface {
	TagLister
	BuildDater
}

// buildCache keeps build dates for the life of the process. Tags such as
// develop-<sha> are pushed once, so a date is read once per tag rather
// than on every check. Errors are not kept. It is not safe for concurrent
// use.
type buildCache struct {
	next  BuildDater
	dates map[string]time.Time
}

func newBuildCache(next BuildDater) *buildCache {
	return &buildCache{next: next, dates: map[string]time.Time{}}
}

func (c *buildCache) Created(ctx context.Context, repository, tag string) (time.Time, error) {
	key := repository + ":" + tag
	if at, ok := c.dates[key]; ok {
		return at, nil
	}
	at, err := c.next.Created(ctx, repository, tag)
	if err == nil {
		c.dates[key] = at
	}
	return at, err
}
