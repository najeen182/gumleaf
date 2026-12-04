package config

import "testing"

func TestParseProject(t *testing.T) {
	overrides, err := ParseProject([]byte(`
services:
  web:
    strategy: semver
    constraint: "~1.28"
`))
	if err != nil {
		t.Fatal(err)
	}
	if overrides["web"][KeyConstraint] != "~1.28" {
		t.Errorf("got %v", overrides)
	}

	if got, err := ParseProject(nil); err != nil || got != nil {
		t.Errorf("empty file: got %v, %v", got, err)
	}
}

func TestParseProjectRejectsUnknownKeys(t *testing.T) {
	for _, body := range []string{
		"services:\n  web:\n    stratgy: semver\n",
		"servics:\n  web: {}\n",
	} {
		if _, err := ParseProject([]byte(body)); err == nil {
			t.Errorf("expected error for %q", body)
		}
	}
}

func TestMergeOverrides(t *testing.T) {
	labels := map[string]string{LabelStrategy: "semver", LabelConstraint: "~1.27", "other": "x"}
	merged := MergeOverrides(labels, map[string]string{KeyConstraint: "~1.28"})

	if merged[LabelConstraint] != "~1.28" || merged["other"] != "x" {
		t.Errorf("got %v", merged)
	}
	if labels[LabelConstraint] != "~1.27" {
		t.Error("input labels were modified")
	}
	if got := MergeOverrides(nil, map[string]string{KeyStrategy: "semver"}); got[LabelStrategy] != "semver" {
		t.Errorf("nil labels: got %v", got)
	}
}
