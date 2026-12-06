package targets

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestDiscoveryNeedsMatchingCredentials(t *testing.T) {
	var opened []*stubRepo
	var logs bytes.Buffer
	s := newSource(stubDocker{labels: []map[string]string{
		labels(deployURL, "web/docker-compose.yml", ""),
		labels("https://github.com/stranger/repo.git", "docker-compose.yml", ""),
	}}, &opened, &logs)

	for range 3 {
		targets, err := s.Targets(context.Background())
		if err != nil {
			t.Fatalf("a skipped container is not an error: %v", err)
		}
		if len(targets) != 1 || targets[0].Name != "github.com-you-deploy" {
			t.Fatalf("got targets %+v", targets)
		}
	}
	if n := strings.Count(logs.String(), "level=WARN"); n != 1 {
		t.Errorf("got %d warnings over 3 cycles, want 1:\n%s", n, logs.String())
	}
	if !strings.Contains(logs.String(), "stranger/repo.git: no matching credentials") {
		t.Errorf("warning does not name the repo:\n%s", logs.String())
	}
	if opened[0].spec.Auth.TokenEnv != "GIT_TOKEN" {
		t.Errorf("credential not applied: %+v", opened[0].spec.Auth)
	}
}

func TestReposOpenedOnceAndClosed(t *testing.T) {
	var opened []*stubRepo
	s := newSource(stubDocker{labels: []map[string]string{labels(deployURL, "a.yml", "")}}, &opened, &bytes.Buffer{})
	for range 3 {
		if _, err := s.Targets(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	if len(opened) != 1 {
		t.Errorf("opened %d times, want 1", len(opened))
	}
	if err := s.Close(); err != nil || !opened[0].closed {
		t.Error("repository not closed")
	}
}

func TestStaticAndDiscoveredMerge(t *testing.T) {
	var opened []*stubRepo
	s := newSource(stubDocker{labels: []map[string]string{labels(deployURL, "api.yml", "")}}, &opened, &bytes.Buffer{})
	s.Static = []Spec{
		{Name: "deploy", URL: deployURL, Branch: "main", Files: []string{"web.yml"}},
		{Name: "down", URL: "https://github.com/you/unreachable.git", Branch: "main", Files: []string{"x.yml"}},
	}

	targets, err := s.Targets(context.Background())
	if len(targets) != 1 || targets[0].Name != "deploy" || len(targets[0].Files) != 2 {
		t.Fatalf("got %+v", targets)
	}
	if err == nil || !strings.Contains(err.Error(), "down: connection refused") {
		t.Errorf("expected error for unreachable repo, got %v", err)
	}
}

func TestDiscoveryFailureKeepsStaticRepos(t *testing.T) {
	var opened []*stubRepo
	s := newSource(stubDocker{err: errors.New("permission denied")}, &opened, &bytes.Buffer{})
	s.Static = []Spec{{Name: "deploy", URL: deployURL, Branch: "main", Files: []string{"web.yml"}}}

	targets, err := s.Targets(context.Background())
	if len(targets) != 1 || err == nil {
		t.Errorf("got %d targets and %v, want 1 and a discovery error", len(targets), err)
	}
}
