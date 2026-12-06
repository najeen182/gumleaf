package targets

import (
	"slices"
	"strings"
	"testing"

	"github.com/najeen182/gumleaf/internal/config"
)

const deployURL = "https://github.com/you/deploy.git"

func labels(url, file, branch string) map[string]string {
	l := map[string]string{config.LabelGitURL: url, config.LabelGitFile: file}
	if branch != "" {
		l[config.LabelGitBranch] = branch
	}
	return l
}

func TestFromLabelsGroupsByRepoAndBranch(t *testing.T) {
	specs, errs := FromLabels([]map[string]string{
		labels(deployURL, "web/docker-compose.yml", ""),
		labels(deployURL, "api/docker-compose.yml", "main"),
		labels(deployURL, "web/docker-compose.yml", ""), // second container of the same stack
		labels(deployURL, "web/docker-compose.yml", "staging"),
	})
	if len(errs) != 0 {
		t.Fatal(errs)
	}
	if len(specs) != 2 {
		t.Fatalf("got %d specs, want main and staging: %+v", len(specs), specs)
	}
	if want := []string{"web/docker-compose.yml", "api/docker-compose.yml"}; !slices.Equal(specs[0].Files, want) {
		t.Errorf("main files = %v, want %v", specs[0].Files, want)
	}
	if specs[0].Name != "github.com-you-deploy" || specs[1].Name != "github.com-you-deploy-staging" {
		t.Errorf("names = %q, %q", specs[0].Name, specs[1].Name)
	}
}

func TestFromLabelsSkipsBadLabels(t *testing.T) {
	specs, errs := FromLabels([]map[string]string{
		labels(deployURL, "", ""),
		labels(deployURL, "../../etc/passwd", ""),
		labels(deployURL, "/abs/docker-compose.yml", ""),
		labels("", "web/docker-compose.yml", ""),
	})
	if len(specs) != 0 || len(errs) != 4 {
		t.Errorf("got %d specs and %d errors, want 0 and 4", len(specs), len(errs))
	}
}

func TestDiscoveredName(t *testing.T) {
	tests := map[string]string{
		"https://GitHub.com/You/Deploy.git": "github.com-you-deploy",
		"git@gitlab.com:team/apps.git":      "git-gitlab.com-team-apps",
		"/srv/git/deploy.git":               "srv-git-deploy",
		"!!!":                               "",
	}
	for url, want := range tests {
		got := discoveredName(url, "main")
		if want == "" { // only symbols: falls back to a hash
			if !strings.HasPrefix(got, "repo-") || len(got) != hashNameLen {
				t.Errorf("discoveredName(%q) = %q, want a repo-<hash> name", url, got)
			}
			continue
		}
		if got != want {
			t.Errorf("discoveredName(%q) = %q, want %q", url, got, want)
		}
	}
	long := discoveredName("https://example.com/"+strings.Repeat("a", 200), "main")
	if len(long) > maxNameLen {
		t.Errorf("name is %d characters, limit is %d", len(long), maxNameLen)
	}
}
