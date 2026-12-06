package app

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestTagsLookedUpOncePerCycle(t *testing.T) {
	infra := &fakeRepo{files: map[string]string{stackFile: stack, "other.yml": stack}}
	apps := &fakeRepo{files: map[string]string{stackFile: stack}}
	u := newUpdater(infra, stackFile, "other.yml")
	u.Source = append(u.Source.(StaticSource), Target{Name: "apps", Repo: apps, Files: []string{stackFile}})
	registry := newRegistry()
	u.Registry = registry

	for range 2 {
		if err := u.RunOnce(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	// nginx appears in three files across two repos, checked in two cycles.
	if registry.calls["nginx"] != 2 {
		t.Errorf("nginx looked up %d times, want 2 (once per cycle)", registry.calls["nginx"])
	}
	if len(infra.commits) != 2 || len(apps.commits) != 1 {
		t.Errorf("commits: infra %d, apps %d", len(infra.commits), len(apps.commits))
	}
}

func TestBrokenRepoDoesNotBlockOthers(t *testing.T) {
	broken := &fakeRepo{syncErr: errors.New("auth failed")}
	healthy := &fakeRepo{files: map[string]string{stackFile: stack}}
	u := newUpdater(broken, stackFile)
	u.Source = append(u.Source.(StaticSource), Target{Name: "apps", Repo: healthy, Files: []string{stackFile}})

	err := u.RunOnce(context.Background())
	if err == nil || !strings.Contains(err.Error(), "deploy: sync: auth failed") {
		t.Errorf("expected sync error for deploy, got %v", err)
	}
	if len(healthy.commits) != 1 {
		t.Error("healthy repository was not updated")
	}
}
