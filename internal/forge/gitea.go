package forge

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/najeen182/gumleaf/internal/domain"
)

// giteaPageSize is how many recent pull requests are searched for gumleaf's
// branch; Gitea's list can't filter by branch.
const giteaPageSize = "50"

// gitea talks to Gitea and Forgejo pull requests, including Codeberg.
type gitea struct {
	api
	owner, repo string
}

type giteaPull struct {
	Number  int    `json:"number"`
	HTMLURL string `json:"html_url"`
	Title   string `json:"title"`
	State   string `json:"state"`
	Merged  bool   `json:"merged"`
	Head    struct {
		Ref string `json:"ref"`
	} `json:"head"`
	Base struct {
		Ref string `json:"ref"`
	} `json:"base"`
}

func newGitea(a api, loc location, token string) (*gitea, error) {
	owner, repo, err := loc.owner()
	if err != nil {
		return nil, err
	}
	a.header = header("Authorization", "token "+token)
	return &gitea{api: a, owner: owner, repo: repo}, nil
}

func (g *gitea) pulls() string {
	return "/repos/" + url.PathEscape(g.owner) + "/" + url.PathEscape(g.repo) + "/pulls"
}

func (g *gitea) Find(ctx context.Context, source, target string) (domain.MergeRequest, bool, error) {
	query := url.Values{"state": {"all"}, "sort": {"newest"}, "limit": {giteaPageSize}}
	var pulls []giteaPull
	if err := g.do(ctx, http.MethodGet, g.pulls(), query, nil, &pulls); err != nil {
		return domain.MergeRequest{}, false, err
	}
	for _, p := range pulls {
		if p.Head.Ref == source && p.Base.Ref == target {
			return p.request(), true, nil
		}
	}
	return domain.MergeRequest{}, false, nil
}

func (g *gitea) Open(ctx context.Context, req domain.NewMergeRequest) (domain.MergeRequest, error) {
	in := map[string]string{"title": req.Title, "body": req.Body, "head": req.Source, "base": req.Target}
	var pull giteaPull
	if err := g.do(ctx, http.MethodPost, g.pulls(), nil, in, &pull); err != nil {
		return domain.MergeRequest{}, fmt.Errorf("open pull request: %w", err)
	}
	return pull.request(), nil
}

func (g *gitea) Update(ctx context.Context, id int, title, body string) error {
	in := map[string]string{"title": title, "body": body}
	return g.do(ctx, http.MethodPatch, g.pulls()+"/"+strconv.Itoa(id), nil, in, nil)
}

func (p giteaPull) request() domain.MergeRequest {
	state := domain.RequestOpen
	switch {
	case p.Merged:
		state = domain.RequestMerged
	case p.State == "closed":
		state = domain.RequestClosed
	}
	return domain.MergeRequest{ID: p.Number, URL: p.HTMLURL, Title: p.Title, State: state}
}
