package targets

import (
	"bytes"
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/najeen182/gumleaf/internal/app"
	"github.com/najeen182/gumleaf/internal/config"
)

func asking(write, reviewers string) map[string]string {
	l := labels(deployURL, "web.yml", "")
	l[config.LabelGitWrite] = write
	l[config.LabelReviewers] = reviewers
	return l
}

// discovered returns the merge request settings each discovered repository
// was opened with, nil for a push.
func discovered(t *testing.T, cred config.Credential, all ...map[string]string) ([]*config.MergeRequest, string) {
	t.Helper()
	var opened []*stubRepo
	var logs bytes.Buffer
	s := newSource(stubDocker{labels: all}, &opened, &logs)
	if cred.URL == "" {
		cred.URL = "https://github.com/you/"
	}
	cred.Auth = config.Auth{TokenEnv: "GIT_TOKEN"}
	s.Credentials = []config.Credential{cred}
	var got []*config.MergeRequest
	s.Requests = func(spec Spec) (app.MergeRequests, error) {
		got = append(got, spec.MergeRequest)
		return nil, nil
	}
	targets, err := s.Targets(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	for range len(targets) - len(got) {
		got = append(got, nil)
	}
	return got, logs.String()
}

func TestLabelsPickMergeRequests(t *testing.T) {
	got, _ := discovered(t, config.Credential{}, asking("push", ""))
	if got[0] != nil {
		t.Errorf("push: got %+v", got[0])
	}
	got, _ = discovered(t, config.Credential{MergeRequest: &config.MergeRequest{Assignees: []string{"lead"}}},
		asking("merge-request", "alice"), asking("", "ignored"), asking("merge-request", "bob"))
	if m := got[0]; m == nil || !slices.Equal(m.Reviewers, []string{"alice", "bob"}) || !slices.Equal(m.Assignees, []string{"lead"}) {
		t.Errorf("merge request: got %+v", m)
	}
}

func TestCredentialsCanRequireMergeRequests(t *testing.T) {
	got, _ := discovered(t, config.Credential{RequireMergeRequest: true}, asking("push", ""))
	if len(got) != 1 || got[0] == nil {
		t.Errorf("label pushed past require_merge_request: %+v", got)
	}
}

func TestBadMergeRequestLabelsSkipTheContainer(t *testing.T) {
	bitbucket := asking("merge-request", "")
	bitbucket[config.LabelGitURL] = "https://bitbucket.org/you/deploy.git"
	bitbucket[config.LabelAssignees] = "you"
	got, logs := discovered(t, config.Credential{}, asking("sometimes", ""))
	if len(got) != 0 || !strings.Contains(logs, "git.write") {
		t.Errorf("got %+v, logs:\n%s", got, logs)
	}
	got, logs = discovered(t, config.Credential{URL: "https://bitbucket.org/you/"}, bitbucket)
	if len(got) != 0 || !strings.Contains(logs, "Bitbucket pull requests have no assignees") {
		t.Errorf("got %+v, logs:\n%s", got, logs)
	}
}
