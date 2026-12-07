// Package config builds update policies from compose labels and gumleaf.yml.
package config

import (
	"errors"
	"fmt"
	"regexp"

	"github.com/najeen182/gumleaf/internal/domain"
)

// Policy keys, used as label suffixes and as keys in the project file.
const (
	KeyStrategy   = "strategy"
	KeyConstraint = "constraint"
	KeyAllowTags  = "allow-tags"
	KeyTagSuffix  = "tag-suffix"
)

// Label names read from a compose service.
const (
	LabelPrefix     = "gumleaf."
	LabelStrategy   = LabelPrefix + KeyStrategy
	LabelConstraint = LabelPrefix + KeyConstraint
	LabelAllowTags  = LabelPrefix + KeyAllowTags
	LabelTagSuffix  = LabelPrefix + KeyTagSuffix
)

// Labels that tell discovery which repository and compose file a running
// container was deployed from.
const (
	LabelGitURL    = LabelPrefix + "git.url"
	LabelGitFile   = LabelPrefix + "git.file"
	LabelGitBranch = LabelPrefix + "git.branch"
)

// maxPatternLen keeps user supplied regexes small; RE2 is linear but a huge
// pattern still costs memory on every check.
const maxPatternLen = 256

// suffixPattern is what a tag suffix may look like: "-alpine", "-bookworm".
var suffixPattern = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// ErrNotManaged means the service has no gumleaf labels and should be left alone.
var ErrNotManaged = errors.New("service not managed by gumleaf")

var knownStrategies = map[domain.Strategy]bool{
	domain.StrategySemver:      true,
	domain.StrategyNewestBuild: true,
}

// PolicyFromLabels reads a Policy from a service's labels.
func PolicyFromLabels(labels map[string]string) (domain.Policy, error) {
	raw, ok := labels[LabelStrategy]
	if !ok {
		return domain.Policy{}, ErrNotManaged
	}
	strategy := domain.Strategy(raw)
	if !knownStrategies[strategy] {
		return domain.Policy{}, fmt.Errorf("unknown strategy %q", raw)
	}

	allow, err := compilePattern(labels[LabelAllowTags])
	if err != nil {
		return domain.Policy{}, err
	}
	suffix := labels[LabelTagSuffix]
	if suffix != "" && !suffixPattern.MatchString(suffix) {
		return domain.Policy{}, fmt.Errorf("invalid %s %q", LabelTagSuffix, suffix)
	}
	p := domain.Policy{
		Strategy:   strategy,
		Constraint: labels[LabelConstraint],
		AllowTags:  allow,
		TagSuffix:  suffix,
	}
	if err := checkStrategy(p); err != nil {
		return domain.Policy{}, err
	}
	return p, nil
}

func compilePattern(pattern string) (*regexp.Regexp, error) {
	if pattern == "" {
		return nil, nil
	}
	if len(pattern) > maxPatternLen {
		return nil, fmt.Errorf("%s longer than %d characters", LabelAllowTags, maxPatternLen)
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", LabelAllowTags, err)
	}
	return re, nil
}
