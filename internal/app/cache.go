package app

import "context"

// tagCache remembers tag lists for one check cycle, so an image used in many
// files or repositories costs one registry request. Failures are remembered
// too, to avoid hitting a registry that is already refusing us. It is not
// safe for concurrent use.
type tagCache struct {
	next    TagLister
	results map[string]tagResult
}

type tagResult struct {
	tags []string
	err  error
}

func newTagCache(next TagLister) *tagCache {
	return &tagCache{next: next, results: map[string]tagResult{}}
}

func (c *tagCache) Tags(ctx context.Context, repository string) ([]string, error) {
	if r, ok := c.results[repository]; ok {
		return r.tags, r.err
	}
	tags, err := c.next.Tags(ctx, repository)
	c.results[repository] = tagResult{tags: tags, err: err}
	return tags, err
}
