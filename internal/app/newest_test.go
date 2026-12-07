package app

import (
	"context"
	"strings"
	"testing"
)

const buildFile = "stacks/api/docker-compose.yml"

func buildStack(tag string) string {
	return `services:
  api:
    image: api:` + tag + `
    labels:
      gumleaf.strategy: newest-build
      gumleaf.allow-tags: ^develop-[a-z]+$$
`
}

func TestNewestBuild(t *testing.T) {
	tests := []struct {
		name    string
		current string
		want    string
	}{
		// develop-latest is left out by the pattern, feature-ddd too.
		{"moves to the last build", "develop-aaa", "develop-bbb"},
		{"stays on the newest", "develop-bbb", "develop-bbb"},
		{"never goes back", "develop-latest", "develop-latest"},
		{"current tag deleted", "develop-gone", "develop-bbb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{files: map[string]string{buildFile: buildStack(tt.current)}}
			if err := newUpdater(repo, buildFile).RunOnce(context.Background()); err != nil {
				t.Fatal(err)
			}
			if got := repo.files[buildFile]; !strings.Contains(got, "image: api:"+tt.want+"\n") {
				t.Errorf("want api:%s, got:\n%s", tt.want, got)
			}
		})
	}
}

func TestBuildDatesReadOncePerTag(t *testing.T) {
	repo := &fakeRepo{files: map[string]string{buildFile: buildStack("develop-bbb")}}
	u := newUpdater(repo, buildFile)
	for range 3 {
		if err := u.RunOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	reg := u.Registry.(*fakeRegistry)
	if got := reg.calls["api:develop-aaa"]; got != 1 {
		t.Errorf("develop-aaa read %d times, want 1", got)
	}
	if reg.calls["api:feature-ddd"] != 0 {
		t.Error("tag outside allow-tags was read")
	}
}

// Services sharing an image through an anchor move together, even when
// only one of them carries the labels.
func TestSharedAnchorBumpedOnce(t *testing.T) {
	stack := `x-app: &x-app
  image: api:develop-aaa
services:
  queue:
    <<: *x-app
  php:
    <<: *x-app
    labels:
      - gumleaf.strategy=newest-build
      - gumleaf.allow-tags=^develop-[a-z]+$$
`
	repo := &fakeRepo{files: map[string]string{buildFile: stack}}
	if err := newUpdater(repo, buildFile).RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	got := repo.files[buildFile]
	if strings.Count(got, "api:develop-bbb") != 1 || len(repo.commits) != 1 {
		t.Fatalf("anchor not bumped once:\n%s", got)
	}
	msg := repo.commits[0].message
	if !strings.Contains(msg, "queue: api:develop-aaa -> api:develop-bbb") || !strings.Contains(msg, "php: api:develop-aaa -> api:develop-bbb") {
		t.Errorf("commit message misses a service:\n%s", msg)
	}
}
