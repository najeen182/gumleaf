package forge

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/najeen182/gumleaf/internal/domain"
)

// gitHub talks to GitHub and GitHub Enterprise pull requests.
type gitHub struct {
	api
	owner, repo string
}

type gitHubPull struct {
	Number   int     `json:"number"`
	HTMLURL  string  `json:"html_url"`
	Title    string  `json:"title"`
	State    string  `json:"state"`
	MergedAt *string `json:"merged_at"`
}

func newGitHub(a api, loc location, token string) (*gitHub, error) {
	owner, repo, err := loc.owner()
	if err != nil {
		return nil, err
	}
	a.header = header("Authorization", "Bearer "+token,
		"Accept", "application/vnd.github+json", "X-GitHub-Api-Version", "2022-11-28")
	return &gitHub{api: a, owner: owner, repo: repo}, nil
}

func (g *gitHub) pulls() string {
	return "/repos/" + url.PathEscape(g.owner) + "/" + url.PathEscape(g.repo) + "/pulls"
}

func (g *gitHub) Find(ctx context.Context, source, target string) (domain.MergeRequest, bool, error) {
	query := url.Values{"head": {g.owner + ":" + source}, "base": {target}, "state": {"all"},
		"sort": {"created"}, "direction": {"desc"}, "per_page": {"1"}}
	var pulls []gitHubPull
	if err := g.do(ctx, http.MethodGet, g.pulls(), query, nil, &pulls); err != nil || len(pulls) == 0 {
		return domain.MergeRequest{}, false, err
	}
	return pulls[0].request(), true, nil
}

func (g *gitHub) Open(ctx context.Context, req domain.NewMergeRequest) (domain.MergeRequest, error) {
	in := map[string]string{"title": req.Title, "body": req.Body, "head": req.Source, "base": req.Target}
	var pull gitHubPull
	if err := g.do(ctx, http.MethodPost, g.pulls(), nil, in, &pull); err != nil {
		return domain.MergeRequest{}, fmt.Errorf("open pull request: %w", err)
	}
	return pull.request(), nil
}

func (g *gitHub) Update(ctx context.Context, id int, title, body string) error {
	in := map[string]string{"title": title, "body": body}
	return g.do(ctx, http.MethodPatch, g.pulls()+"/"+strconv.Itoa(id), nil, in, nil)
}

func (p gitHubPull) request() domain.MergeRequest {
	state := domain.RequestOpen
	switch {
	case p.MergedAt != nil:
		state = domain.RequestMerged
	case p.State == "closed":
		state = domain.RequestClosed
	}
	return domain.MergeRequest{ID: p.Number, URL: p.HTMLURL, Title: p.Title, State: state}
}
