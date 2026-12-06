// Package strategy implements the rules that pick the next image tag.
package strategy

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Masterminds/semver/v3"

	"github.com/najeen182/gumleaf/internal/domain"
)

var errNoSuffix = errors.New("tag does not end in the suffix")

// NextSemver returns the highest tag that is newer than current and allowed
// by policy. found is false when current is already the newest.
func NextSemver(current string, tags []string, policy domain.Policy) (next string, found bool, err error) {
	cur, err := parseTag(current, policy.TagSuffix)
	if err != nil {
		return "", false, fmt.Errorf("current tag %q is not semver: %w", current, err)
	}
	accepts, err := constraintCheck(policy.Constraint)
	if err != nil {
		return "", false, err
	}

	best := cur
	for _, tag := range tags {
		if policy.AllowTags != nil && !policy.AllowTags.MatchString(tag) {
			continue
		}
		v, err := parseTag(tag, policy.TagSuffix)
		if err != nil || !accepts(v) || !v.GreaterThan(best) {
			continue
		}
		best, next = v, tag
	}
	return next, next != "", nil
}

// parseTag reads tag as a version once suffix is cut off, so with suffix
// "-alpine" the tag "1.27.5-alpine" compares as 1.27.5.
func parseTag(tag, suffix string) (*semver.Version, error) {
	if suffix != "" {
		trimmed, ok := strings.CutSuffix(tag, suffix)
		if !ok {
			return nil, errNoSuffix
		}
		tag = trimmed
	}
	return semver.NewVersion(tag)
}

// constraintCheck turns a semver range into a predicate. Without a range,
// prereleases are skipped so "latest stable" is the default behaviour.
func constraintCheck(constraint string) (func(*semver.Version) bool, error) {
	if constraint == "" {
		return func(v *semver.Version) bool { return v.Prerelease() == "" }, nil
	}
	c, err := semver.NewConstraint(constraint)
	if err != nil {
		return nil, fmt.Errorf("invalid semver constraint %q: %w", constraint, err)
	}
	return c.Check, nil
}
