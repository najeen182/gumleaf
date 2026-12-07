package config

import (
	"errors"
	"strings"
	"testing"

	"github.com/najeen182/gumleaf/internal/domain"
)

func TestPolicyFromLabels(t *testing.T) {
	p, err := PolicyFromLabels(map[string]string{
		LabelStrategy:   "semver",
		LabelConstraint: "~1.27",
		LabelAllowTags:  `^\d+\.\d+\.\d+$`,
		LabelTagSuffix:  "-alpine",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Strategy != domain.StrategySemver || p.Constraint != "~1.27" || p.TagSuffix != "-alpine" {
		t.Errorf("got %+v", p)
	}
	if !p.AllowTags.MatchString("1.27.3") || p.AllowTags.MatchString("1.27.3-alpine") {
		t.Error("allow-tags pattern not applied")
	}
}

func TestNewestBuildPolicy(t *testing.T) {
	p, err := PolicyFromLabels(map[string]string{LabelStrategy: "newest-build", LabelAllowTags: "^develop-[0-9a-f]+$"})
	if err != nil || p.Strategy != domain.StrategyNewestBuild || !p.AllowTags.MatchString("develop-9455d490") {
		t.Errorf("got %+v, %v", p, err)
	}
}

func TestPolicyFromLabelsErrors(t *testing.T) {
	tests := []struct {
		name   string
		labels map[string]string
		is     error
	}{
		{"no labels", map[string]string{"other": "x"}, ErrNotManaged},
		{"unknown strategy", map[string]string{LabelStrategy: "yolo"}, nil},
		{"bad regex", map[string]string{LabelStrategy: "semver", LabelAllowTags: "("}, nil},
		{"bad suffix", map[string]string{LabelStrategy: "semver", LabelTagSuffix: "-alpine $x"}, nil},
		{"newest-build without allow-tags", map[string]string{LabelStrategy: "newest-build"}, nil},
		{"newest-build with constraint", map[string]string{
			LabelStrategy: "newest-build", LabelAllowTags: "^develop-", LabelConstraint: "~1",
		}, nil},
		{"regex too long", map[string]string{
			LabelStrategy: "semver", LabelAllowTags: strings.Repeat("a", maxPatternLen+1),
		}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := PolicyFromLabels(tt.labels)
			if err == nil {
				t.Fatal("expected error")
			}
			if tt.is != nil && !errors.Is(err, tt.is) {
				t.Errorf("got %v, want %v", err, tt.is)
			}
		})
	}
}
