package app

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/najeen182/gumleaf/internal/domain"
	"github.com/najeen182/gumleaf/internal/strategy"
)

// maxBuildCandidates caps how many tags one service may make gumleaf read,
// so a loose allow-tags pattern can't hammer a registry.
const maxBuildCandidates = 500

// nextNewestBuild picks the tag matching allow whose image was built last,
// if it was built after the current one. A current tag that is gone from
// the registry counts as older than everything.
func (j job) nextNewestBuild(ctx context.Context, repository, current string, tags []string, allow *regexp.Regexp) (string, bool, error) {
	var candidates []string
	for _, tag := range tags {
		if tag != current && allow.MatchString(tag) {
			candidates = append(candidates, tag)
		}
	}
	if len(candidates) > maxBuildCandidates {
		return "", false, fmt.Errorf("allow-tags matches %d tags, more than %d; narrow it", len(candidates), maxBuildCandidates)
	}

	since, err := j.builds.Created(ctx, repository, current)
	if err != nil && !errors.Is(err, domain.ErrTagNotFound) {
		return "", false, err
	}
	dates := make(map[string]time.Time, len(candidates))
	for _, tag := range candidates {
		at, err := j.builds.Created(ctx, repository, tag)
		if err != nil {
			return "", false, err
		}
		dates[tag] = at
	}
	next, found := strategy.NextNewest(since, dates)
	return next, found, nil
}
