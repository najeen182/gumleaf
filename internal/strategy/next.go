package strategy

import (
	"fmt"

	"github.com/najeen182/gumleaf/internal/domain"
)

// Next picks the tag that should replace current under policy.
func Next(policy domain.Policy, current string, tags []string) (string, bool, error) {
	switch policy.Strategy {
	case domain.StrategySemver:
		return NextSemver(current, tags, policy.Constraint, policy.AllowTags)
	default:
		return "", false, fmt.Errorf("strategy %q is not implemented", policy.Strategy)
	}
}
