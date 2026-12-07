package config

import (
	"fmt"

	"github.com/najeen182/gumleaf/internal/domain"
)

// checkStrategy enforces what each strategy needs beyond valid labels.
func checkStrategy(p domain.Policy) error {
	if p.Strategy != domain.StrategyNewestBuild {
		return nil
	}
	// Without a pattern every tag would be fetched, and a moving tag like
	// develop-latest would always count as the newest build.
	if p.AllowTags == nil {
		return fmt.Errorf("%s needs %s, e.g. ^develop-[0-9a-f]+$", p.Strategy, LabelAllowTags)
	}
	if p.Constraint != "" || p.TagSuffix != "" {
		return fmt.Errorf("%s and %s only apply to %s", LabelConstraint, LabelTagSuffix, domain.StrategySemver)
	}
	return nil
}
