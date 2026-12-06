package strategy

import (
	"regexp"
	"testing"

	"github.com/najeen182/gumleaf/internal/domain"
)

func TestNextSemver(t *testing.T) {
	tags := []string{"1.26.0", "1.27.0", "1.27.3", "1.28.0", "1.29.0-rc.1", "latest", "v2.0.0"}

	tests := []struct {
		name       string
		current    string
		constraint string
		allow      *regexp.Regexp
		want       string
		wantFound  bool
	}{
		{"newest stable", "1.27.0", "", nil, "v2.0.0", true},
		{"patch only", "1.27.0", "~1.27", nil, "1.27.3", true},
		{"major pinned", "1.27.0", "^1", nil, "1.28.0", true},
		{"already newest", "1.27.3", "~1.27", nil, "", false},
		{"allow filter drops v prefix", "1.27.0", "", regexp.MustCompile(`^\d`), "1.28.0", true},
		{"prerelease when asked", "1.28.0", ">=1.29.0-0, <2", nil, "1.29.0-rc.1", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := domain.Policy{Constraint: tt.constraint, AllowTags: tt.allow}
			got, found, err := NextSemver(tt.current, tags, policy)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want || found != tt.wantFound {
				t.Errorf("got (%q, %v), want (%q, %v)", got, found, tt.want, tt.wantFound)
			}
		})
	}
}

func TestNextSemverSuffix(t *testing.T) {
	tags := []string{"1.27.5", "1.27.4-alpine", "1.27.5-alpine", "1.27.5-perl-alpine", "1.27-alpine", "1.28.0-alpine"}

	tests := []struct {
		name    string
		current string
		want    string
	}{
		{"pinned patch", "1.27.0-alpine", "1.27.5-alpine"},
		{"floating minor tag", "1.27-alpine", "1.27.5-alpine"},
		{"already newest", "1.27.5-alpine", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			policy := domain.Policy{Constraint: "~1.27", TagSuffix: "-alpine"}
			got, _, err := NextSemver(tt.current, tags, policy)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNextSemverErrors(t *testing.T) {
	if _, _, err := NextSemver("latest", nil, domain.Policy{}); err == nil {
		t.Error("expected error for non-semver current tag")
	}
	if _, _, err := NextSemver("1.0.0", nil, domain.Policy{Constraint: "~~1"}); err == nil {
		t.Error("expected error for bad constraint")
	}
	if _, _, err := NextSemver("1.0.0", nil, domain.Policy{TagSuffix: "-alpine"}); err == nil {
		t.Error("expected error for current tag without the suffix")
	}
}
