// Package strategy implements the rules that pick the next image tag.
package strategy

import (
	"fmt"
	"regexp"

	"github.com/Masterminds/semver/v3"
)

// NextSemver returns the highest tag that is newer than current, satisfies
// constraint and matches allow. found is false when current is already the newest.
func NextSemver(current string, tags []string, constraint string, allow *regexp.Regexp) (next string, found bool, err error) {
	cur, err := semver.NewVersion(current)
	if err != nil {
		return "", false, fmt.Errorf("current tag %q is not semver: %w", current, err)
	}
	accepts, err := constraintCheck(constraint)
	if err != nil {
		return "", false, err
	}

	best := cur
	for _, tag := range tags {
		if allow != nil && !allow.MatchString(tag) {
			continue
		}
		v, err := semver.NewVersion(tag)
		if err != nil || !accepts(v) || !v.GreaterThan(best) {
			continue
		}
		best, next = v, tag
	}
	return next, next != "", nil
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
