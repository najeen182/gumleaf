package app

import (
	"context"
	"strings"
	"testing"
)

const stackFile = "stacks/web/docker-compose.yml"

const stack = `services:
  web:
    image: nginx:1.27.0
    labels:
      gumleaf.strategy: semver
      gumleaf.constraint: "~1.27"
  cache:
    image: redis:7.2.4
    labels:
      - gumleaf.strategy=semver
      - gumleaf.allow-tags=^\d+\.\d+\.\d+$$
  db:
    image: postgres:16.1
`

func TestRunOnceCommitsBumps(t *testing.T) {
	repo := &fakeRepo{files: map[string]string{stackFile: stack}}
	if err := newUpdater(repo, stackFile).RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}

	got := repo.files[stackFile]
	for _, want := range []string{"image: nginx:1.27.3", "image: redis:7.2.5", "image: postgres:16.1"} {
		if !strings.Contains(got, want) {
			t.Errorf("compose file missing %q:\n%s", want, got)
		}
	}
	if repo.synced != 1 || len(repo.commits) != 1 {
		t.Fatalf("synced %d times, %d commits", repo.synced, len(repo.commits))
	}
	if subject := strings.SplitN(repo.commits[0].message, "\n", 2)[0]; subject != "bump 2 images in "+stackFile {
		t.Errorf("subject = %q", subject)
	}
}

func TestProjectFileOverridesLabels(t *testing.T) {
	repo := &fakeRepo{files: map[string]string{
		stackFile:                 stack,
		"stacks/web/.gumleaf.yml": "services:\n  web:\n    constraint: \"^1\"\n",
	}}
	if err := newUpdater(repo, stackFile).RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(repo.files[stackFile], "image: nginx:1.28.0") {
		t.Errorf("override not applied:\n%s", repo.files[stackFile])
	}
}

func TestDryRunChangesNothing(t *testing.T) {
	repo := &fakeRepo{files: map[string]string{stackFile: stack}}
	u := newUpdater(repo, stackFile)
	u.DryRun = true
	if err := u.RunOnce(context.Background()); err != nil {
		t.Fatal(err)
	}
	if repo.files[stackFile] != stack || len(repo.commits) != 0 {
		t.Error("dry run wrote or committed")
	}
}

func TestBrokenServiceDoesNotBlockOthers(t *testing.T) {
	broken := stack + `  api:
    image: ghcr.io/example/missing:1.0.0
    labels:
      gumleaf.strategy: semver
`
	repo := &fakeRepo{files: map[string]string{stackFile: broken, "other.yml": "nope: ["}}
	err := newUpdater(repo, stackFile, "other.yml").RunOnce(context.Background())
	if err == nil || !strings.Contains(err.Error(), "service api") || !strings.Contains(err.Error(), "other.yml") {
		t.Errorf("expected errors for api and other.yml, got %v", err)
	}
	if len(repo.commits) != 1 || !strings.Contains(repo.files[stackFile], "nginx:1.27.3") {
		t.Error("healthy services were not committed")
	}
}

func TestCommitMessageSingle(t *testing.T) {
	msg := commitMessage("docker-compose.yml", []Bump{{"web", "nginx:1.27.0", "nginx:1.27.3"}})
	want := "bump web to nginx:1.27.3\n\nweb: nginx:1.27.0 -> nginx:1.27.3\n\nfile: docker-compose.yml\n"
	if msg != want {
		t.Errorf("got %q", msg)
	}
}
