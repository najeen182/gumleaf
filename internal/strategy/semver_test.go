package strategy

import (
	"regexp"
	"testing"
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
			got, found, err := NextSemver(tt.current, tags, tt.constraint, tt.allow)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want || found != tt.wantFound {
				t.Errorf("got (%q, %v), want (%q, %v)", got, found, tt.want, tt.wantFound)
			}
		})
	}
}

func TestNextSemverErrors(t *testing.T) {
	if _, _, err := NextSemver("latest", nil, "", nil); err == nil {
		t.Error("expected error for non-semver current tag")
	}
	if _, _, err := NextSemver("1.0.0", nil, "~~1", nil); err == nil {
		t.Error("expected error for bad constraint")
	}
}
