package forge

import "testing"

func TestLocation(t *testing.T) {
	tests := []struct {
		url, host, path, provider, api string
	}{
		{"https://github.com/acme/deploy.git", "github.com", "acme/deploy", GitHub, "https://api.github.com"},
		{"git@gitlab.com:acme/sub/deploy.git", "gitlab.com", "acme/sub/deploy", GitLab, "https://gitlab.com/api/v4"},
		{"ssh://git@codeberg.org:22/acme/deploy", "codeberg.org", "acme/deploy", Gitea, "https://codeberg.org/api/v1"},
		{"https://bitbucket.org/acme/deploy", "bitbucket.org", "acme/deploy", Bitbucket, "https://api.bitbucket.org/2.0"},
		{"https://gitlab.maximilianmadl.de/listinfo/infrastructure.git", "gitlab.maximilianmadl.de", "listinfo/infrastructure", "", ""},
	}
	for _, tt := range tests {
		loc, err := parseRepoURL(tt.url)
		if err != nil || loc.host != tt.host || loc.path != tt.path || Detect(tt.url) != tt.provider || defaultAPI(tt.provider, loc.host) != tt.api {
			t.Errorf("%s: got %+v %q %v", tt.url, loc, Detect(tt.url), err)
		}
	}
	if got := defaultAPI(GitLab, "gitlab.maximilianmadl.de"); got != "https://gitlab.maximilianmadl.de/api/v4" {
		t.Errorf("self-hosted gitlab api: %s", got)
	}
}

func TestNewRejects(t *testing.T) {
	for _, opts := range []Options{
		{Provider: GitLab, RepoURL: "https://gitlab.example.com/a/b", APIURL: "http://gitlab.example.com/api/v4"},
		{RepoURL: "https://git.example.com/a/b"},
		{Provider: GitHub, RepoURL: "https://github.com/a/b/c"},
		{Provider: GitLab, RepoURL: "not a url"},
	} {
		if _, err := New(opts); err == nil {
			t.Errorf("accepted %+v", opts)
		}
	}
}
