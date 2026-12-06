package domain

import (
	"strings"
	"testing"
)

func TestSplitImage(t *testing.T) {
	tests := []struct{ ref, repo, tag string }{
		{"nginx", "nginx", ""},
		{"nginx:1.27.0", "nginx", "1.27.0"},
		{"ghcr.io/owner/app:v2", "ghcr.io/owner/app", "v2"},
		{"localhost:5000/app", "localhost:5000/app", ""},
		{"localhost:5000/app:1.0", "localhost:5000/app", "1.0"},
		{"nginx:1.27@sha256:abc", "nginx", "1.27"},
	}
	for _, tt := range tests {
		repo, tag := SplitImage(tt.ref)
		if repo != tt.repo || tag != tt.tag {
			t.Errorf("SplitImage(%q) = (%q, %q), want (%q, %q)", tt.ref, repo, tag, tt.repo, tt.tag)
		}
	}
}

func TestValidImage(t *testing.T) {
	tests := []struct {
		ref  string
		want bool
	}{
		{"nginx:1.27.0", true},
		{"ghcr.io/owner/app@sha256:abc", true},
		{"nginx:${TAG}", false},
		{"nginx\nmalicious: true", false},
		{`nginx:1" # x`, false},
		{"", false},
		{strings.Repeat("a", maxImageLen+1), false},
	}
	for _, tt := range tests {
		if got := ValidImage(tt.ref); got != tt.want {
			t.Errorf("ValidImage(%q) = %v, want %v", tt.ref, got, tt.want)
		}
	}
}

func TestShortImage(t *testing.T) {
	tests := map[string]string{
		"nginx:1.27.5-alpine": "nginx:1.27.5-alpine",
		"registry.example.com:5005/team/cms/cms-backend:2.0.2": "cms-backend:2.0.2",
		"ghcr.io/you/app":                 "app",
		"localhost:5000/app:1@sha256:abc": "app:1",
	}
	for ref, want := range tests {
		if got := ShortImage(ref); got != want {
			t.Errorf("ShortImage(%q) = %q, want %q", ref, got, want)
		}
	}
}
