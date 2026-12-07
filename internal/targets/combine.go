package targets

import (
	"slices"

	"github.com/najeen182/gumleaf/internal/config"
)

// combine merges the merge request settings of two specs for the same
// repository. The first keeps where requests go; people from both are
// kept. The result is a copy, so the config is never changed.
func combine(a, b *config.MergeRequest) *config.MergeRequest {
	if a == nil || b == nil {
		if a == nil {
			a = b
		}
		return a
	}
	m := *a
	m.Assignees = union(a.Assignees, b.Assignees)
	m.Reviewers = union(a.Reviewers, b.Reviewers)
	return &m
}

func union(a, b []string) []string {
	out := slices.Clone(a)
	for _, s := range b {
		if !slices.Contains(out, s) {
			out = append(out, s)
		}
	}
	return out
}
