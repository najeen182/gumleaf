package app

import (
	"context"
	"strings"
	"testing"

	"github.com/najeen182/gumleaf/internal/domain"
)

type fakeRequests struct {
	existing *domain.MergeRequest
	opened   []domain.NewMergeRequest
	updated  []int
}

func (f *fakeRequests) Find(_ context.Context, source, target string) (domain.MergeRequest, bool, error) {
	if f.existing == nil || source != "gumleaf/stacks-web-docker-compose.yml" || target != "main" {
		return domain.MergeRequest{}, false, nil
	}
	return *f.existing, true, nil
}

func (f *fakeRequests) Open(_ context.Context, req domain.NewMergeRequest) (domain.MergeRequest, error) {
	f.opened = append(f.opened, req)
	return domain.MergeRequest{ID: 99, URL: "https://git.example.com/mr/99", State: domain.RequestOpen}, nil
}

func (f *fakeRequests) Update(_ context.Context, id int, _, _ string) error {
	f.updated = append(f.updated, id)
	return nil
}

func TestPropose(t *testing.T) {
	const current = "bump 2 services in " + stackFile
	tests := []struct {
		name     string
		existing *domain.MergeRequest
		pushed   bool
		opened   bool
		updated  bool
	}{
		{"opens one", nil, true, true, false},
		{"leaves an open one for the same versions", &domain.MergeRequest{ID: 1, Title: current, State: domain.RequestOpen}, false, false, false},
		{"updates an open one for older versions", &domain.MergeRequest{ID: 1, Title: "bump web to nginx:1.27.1", State: domain.RequestOpen}, true, false, true},
		{"respects one closed for the same versions", &domain.MergeRequest{ID: 1, Title: current, State: domain.RequestClosed}, false, false, false},
		{"opens again for newer versions after a close", &domain.MergeRequest{ID: 1, Title: "bump web to nginx:1.27.1", State: domain.RequestClosed}, true, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repo := &fakeRepo{files: map[string]string{stackFile: stack}, base: map[string]string{stackFile: stack}}
			reqs := &fakeRequests{existing: tt.existing}
			u := newUpdater(repo, stackFile)
			u.Source = StaticSource{{Name: "deploy", Repo: repo, Files: []string{stackFile}, Base: "main", Requests: reqs}}
			if err := u.RunOnce(context.Background()); err != nil {
				t.Fatal(err)
			}
			if pushed := len(repo.commits) == 1; pushed != tt.pushed || len(reqs.opened) == 1 != tt.opened || len(reqs.updated) == 1 != tt.updated {
				t.Fatalf("pushed %v, opened %v, updated %v", repo.commits, reqs.opened, reqs.updated)
			}
			if repo.files[stackFile] != stack {
				t.Error("base branch file changed")
			}
			if tt.pushed {
				c := repo.commits[0]
				if c.branch != "gumleaf/stacks-web-docker-compose.yml" || !contains(c.body, "image: nginx:1.27.3") {
					t.Errorf("pushed %+v", c)
				}
			}
			if tt.opened {
				r := reqs.opened[0]
				if r.Target != "main" || r.Title != current || !contains(r.Body, "web: nginx:1.27.0 -> nginx:1.27.3") {
					t.Errorf("opened %+v", r)
				}
			}
		})
	}
}

func TestBranchFor(t *testing.T) {
	for path, want := range map[string]string{
		"docker/compose/preview/user-admin.yaml": "gumleaf/docker-compose-preview-user-admin.yaml",
		"Stacks/My App/compose.yml":              "gumleaf/stacks-my-app-compose.yml",
		"a/..b/c.yml":                            "gumleaf/a-.b-c.yml",
	} {
		if got := branchFor(path); got != want {
			t.Errorf("%s: got %s", path, got)
		}
	}
}

func contains(s, sub string) bool { return strings.Contains(s, sub) }
