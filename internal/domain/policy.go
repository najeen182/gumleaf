// Package domain holds the core types gumleaf reasons about. It does no I/O.
package domain

import "regexp"

// Strategy decides how the next tag for an image is chosen.
type Strategy string

// Strategies gumleaf knows.
const (
	// StrategySemver picks the highest semver tag allowed by the constraint.
	StrategySemver Strategy = "semver"
	// StrategyNewestBuild picks the matching tag whose image was built last,
	// for tags without a version such as "develop-9455d490".
	StrategyNewestBuild Strategy = "newest-build"
)

// Policy is the update rule for a single service image.
type Policy struct {
	Strategy Strategy
	// Constraint is a semver range such as "~1.27" or ">=2, <3". Empty means any.
	Constraint string
	// AllowTags, when set, must match a tag before it is considered.
	AllowTags *regexp.Regexp
	// TagSuffix, when set, is a variant such as "-alpine". Only tags ending in
	// it are considered, and it is ignored when comparing versions.
	TagSuffix string
}
