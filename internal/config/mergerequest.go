package config

import (
	"errors"
	"fmt"
	"net/url"
	"slices"

	"github.com/najeen182/gumleaf/internal/forge"
)

var providers = []string{forge.GitHub, forge.GitLab, forge.Gitea, forge.Bitbucket}

// MergeRequest turns on merge request mode for a repository: bumps go to a
// branch and a merge or pull request instead of straight to the branch.
type MergeRequest struct {
	// Provider is github, gitlab, gitea or bitbucket. It can be left out
	// for github.com, gitlab.com, bitbucket.org and codeberg.org.
	Provider string `yaml:"provider"`
	// APIURL overrides the API address derived from the repository's host.
	APIURL    string `yaml:"api_url"`
	TokenEnv  string `yaml:"token_env"`
	TokenFile string `yaml:"token_file"`
	// Assignees and Reviewers are set when a request is opened: usernames,
	// or account IDs on Bitbucket, which has no assignees.
	Assignees []string `yaml:"assignees"`
	Reviewers []string `yaml:"reviewers"`
}

// Token returns the API token: the request's own, or else the repository's
// HTTPS token.
func (m MergeRequest) Token(repo Auth) (string, error) {
	own := Auth{TokenEnv: m.TokenEnv, TokenFile: m.TokenFile}
	token, err := own.Token()
	if err == nil && token == "" {
		token, err = repo.Token()
	}
	if err == nil && token == "" {
		err = errors.New("merge_request needs a token: set token_env or token_file")
	}
	return token, err
}

// Validate checks the settings for a repository at repoURL.
func (m MergeRequest) Validate(repoURL string) error {
	var errs []error
	switch {
	case m.Provider == "" && forge.Detect(repoURL) == "":
		errs = append(errs, fmt.Errorf("merge_request.provider is needed for this host: use one of %v", providers))
	case m.Provider != "" && !slices.Contains(providers, m.Provider):
		errs = append(errs, fmt.Errorf("merge_request.provider %q: use one of %v", m.Provider, providers))
	}
	if m.APIURL != "" {
		if u, err := url.Parse(m.APIURL); err != nil || u.Scheme != "https" || u.Host == "" {
			errs = append(errs, fmt.Errorf("merge_request.api_url %q must be https://", m.APIURL))
		}
	}
	if m.TokenEnv != "" && m.TokenFile != "" {
		errs = append(errs, errors.New("merge_request: set only one of token_env or token_file"))
	}
	provider := m.Provider
	if provider == "" {
		provider = forge.Detect(repoURL)
	}
	if provider == forge.Bitbucket && len(m.Assignees) > 0 {
		errs = append(errs, errors.New("merge_request.assignees: Bitbucket pull requests have no assignees, use reviewers"))
	}
	errs = append(errs, checkPeople("assignees", m.Assignees), checkPeople("reviewers", m.Reviewers))
	return errors.Join(errs...)
}
