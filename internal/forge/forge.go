// Package forge opens and updates merge requests on Git hosts: GitHub,
// GitLab, Gitea and Forgejo, and Bitbucket Cloud. It only uses their HTTP
// APIs and never touches the repository itself.
package forge

import (
	"context"
	"fmt"
	"net/http"

	"github.com/najeen182/gumleaf/internal/domain"
)

// Providers gumleaf can open merge requests on.
const (
	GitHub    = "github"
	GitLab    = "gitlab"
	Gitea     = "gitea"
	Bitbucket = "bitbucket"
)

// Client finds, opens and updates merge requests in one repository.
type Client interface {
	// Find returns the newest request from source into target, in any state.
	Find(ctx context.Context, source, target string) (domain.MergeRequest, bool, error)
	Open(ctx context.Context, req domain.NewMergeRequest) (domain.MergeRequest, error)
	Update(ctx context.Context, id int, title, body string) error
}

// Options picks the host and repository. APIURL may be left empty for the
// public hosts and for GitLab, Gitea and GitHub Enterprise, where it is
// derived from the repository's host.
type Options struct {
	Provider string
	APIURL   string
	RepoURL  string
	Token    string
	HTTP     *http.Client
}

// New returns a Client for opts.
func New(opts Options) (Client, error) {
	loc, err := parseRepoURL(opts.RepoURL)
	if err != nil {
		return nil, err
	}
	provider := opts.Provider
	if provider == "" {
		provider = Detect(opts.RepoURL)
	}
	base := opts.APIURL
	if base == "" {
		base = defaultAPI(provider, loc.host)
	}
	if err := checkAPIURL(base); err != nil {
		return nil, err
	}
	httpClient := opts.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: requestTimeout}
	}
	a := api{base: base, client: httpClient}
	switch provider {
	case GitHub:
		return newGitHub(a, loc, opts.Token)
	case GitLab:
		return newGitLab(a, loc, opts.Token), nil
	case Gitea:
		return newGitea(a, loc, opts.Token)
	case Bitbucket:
		return newBitbucket(a, loc, opts.Token)
	default:
		return nil, fmt.Errorf("unknown merge request provider %q: use %s, %s, %s or %s", provider, GitHub, GitLab, Gitea, Bitbucket)
	}
}
