package forge

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// knownHosts are hosts whose provider and API are known without config.
var knownHosts = map[string]string{
	"github.com":    GitHub,
	"gitlab.com":    GitLab,
	"bitbucket.org": Bitbucket,
	"codeberg.org":  Gitea,
}

// location is where a repository lives: the host and its path, such as
// "listinfo/infrastructure".
type location struct {
	host string
	path string
}

// Detect guesses the provider from a repository URL. It returns "" for a
// host it doesn't know, such as a self-hosted GitLab.
func Detect(repoURL string) string {
	loc, err := parseRepoURL(repoURL)
	if err != nil {
		return ""
	}
	return knownHosts[loc.host]
}

// parseRepoURL reads HTTPS and SSH remotes, including the scp-like
// "git@host:owner/repo.git".
func parseRepoURL(raw string) (location, error) {
	if !strings.Contains(raw, "://") {
		if at, rest, ok := strings.Cut(raw, "@"); ok && at != "" {
			raw = rest
		}
		host, path, ok := strings.Cut(raw, ":")
		if !ok {
			return location{}, fmt.Errorf("can't read repository URL %q", raw)
		}
		return clean(host, path)
	}
	u, err := url.Parse(raw)
	if err != nil {
		return location{}, fmt.Errorf("parse repository URL: %w", err)
	}
	return clean(u.Hostname(), u.Path)
}

func clean(host, path string) (location, error) {
	path = strings.TrimSuffix(strings.Trim(path, "/"), ".git")
	if host == "" || path == "" || strings.Contains(path, "..") {
		return location{}, errors.New("repository URL needs a host and a path")
	}
	return location{host: strings.ToLower(host), path: path}, nil
}

// owner splits "owner/repo", which GitHub, Gitea and Bitbucket need.
func (l location) owner() (owner, repo string, err error) {
	owner, repo, ok := strings.Cut(l.path, "/")
	if !ok || strings.Contains(repo, "/") {
		return "", "", fmt.Errorf("repository path %q should be owner/name", l.path)
	}
	return owner, repo, nil
}

// defaultAPI is each provider's API on the repository's host.
func defaultAPI(provider, host string) string {
	switch {
	case provider == GitHub && host == "github.com":
		return "https://api.github.com"
	case provider == GitHub:
		return "https://" + host + "/api/v3"
	case provider == GitLab:
		return "https://" + host + "/api/v4"
	case provider == Gitea:
		return "https://" + host + "/api/v1"
	case provider == Bitbucket:
		return "https://api.bitbucket.org/2.0"
	}
	return ""
}

// checkAPIURL insists on HTTPS, since every request carries the token.
func checkAPIURL(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return fmt.Errorf("merge request API URL %q must be https://", raw)
	}
	return nil
}
