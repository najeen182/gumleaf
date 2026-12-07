package config

import (
	"fmt"
	"testing"
)

func TestMergeRequestConfig(t *testing.T) {
	base := `
repositories:
  - url: %s
    auth: { token_env: GIT_TOKEN }
    compose_files: [web/docker-compose.yml]
    merge_request: %s
`
	tests := []struct {
		url, block string
		ok         bool
	}{
		{"https://github.com/you/deploy.git", "{}", true},
		{"https://gitlab.example.com/team/deploy.git", "{ provider: gitlab }", true},
		{"https://gitlab.example.com/team/deploy.git", "{}", false},
		{"https://git.example.com/you/deploy.git", "{ provider: svn }", false},
		{"https://git.example.com/you/deploy.git", "{ provider: gitea, api_url: http://git.example.com/api/v1 }", false},
		{"https://github.com/you/deploy.git", "{ token_env: A, token_file: /b }", false},
		{"https://github.com/you/deploy.git", "{ assignees: [you], reviewers: [alice, bob-2] }", true},
		{"https://github.com/you/deploy.git", "{ reviewers: [\"alice; rm\"] }", false},
		{"https://bitbucket.org/you/deploy.git", "{ reviewers: [\"557058:c0b1\", \"{d2b5-11}\"] }", true},
		{"https://bitbucket.org/you/deploy.git", "{ assignees: [you] }", false},
	}
	for _, tt := range tests {
		_, err := Parse([]byte(fmt.Sprintf(base, tt.url, tt.block)), "test")
		if (err == nil) != tt.ok {
			t.Errorf("%s %s: got %v", tt.url, tt.block, err)
		}
	}
}

func TestMergeRequestToken(t *testing.T) {
	t.Setenv("REPO_TOKEN", "repo")
	t.Setenv("MR_TOKEN", "mr")
	repo := Auth{TokenEnv: "REPO_TOKEN"}
	if got, _ := (MergeRequest{}).Token(repo); got != "repo" {
		t.Errorf("fallback: got %q", got)
	}
	if got, _ := (MergeRequest{TokenEnv: "MR_TOKEN"}).Token(repo); got != "mr" {
		t.Errorf("own token: got %q", got)
	}
	if _, err := (MergeRequest{}).Token(Auth{SSHKeyFile: "/k"}); err == nil {
		t.Error("ssh repo without a token accepted")
	}
}
