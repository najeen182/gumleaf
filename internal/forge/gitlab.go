package forge

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/najeen182/gumleaf/internal/domain"
)

// gitLab talks to GitLab merge requests, on gitlab.com or self-hosted.
// Projects are addressed by their full path, so subgroups work.
type gitLab struct {
	api
	project string
}

type gitLabMR struct {
	IID    int    `json:"iid"`
	WebURL string `json:"web_url"`
	Title  string `json:"title"`
	State  string `json:"state"`
}

func newGitLab(a api, loc location, token string) *gitLab {
	a.header = header("PRIVATE-TOKEN", token)
	return &gitLab{api: a, project: url.PathEscape(loc.path)}
}

func (g *gitLab) mrs() string { return "/projects/" + g.project + "/merge_requests" }

func (g *gitLab) Find(ctx context.Context, source, target string) (domain.MergeRequest, bool, error) {
	query := url.Values{"source_branch": {source}, "target_branch": {target},
		"order_by": {"created_at"}, "sort": {"desc"}, "per_page": {"1"}}
	var mrs []gitLabMR
	if err := g.do(ctx, http.MethodGet, g.mrs(), query, nil, &mrs); err != nil || len(mrs) == 0 {
		return domain.MergeRequest{}, false, err
	}
	return mrs[0].request(), true, nil
}

func (g *gitLab) Open(ctx context.Context, req domain.NewMergeRequest) (domain.MergeRequest, error) {
	in := map[string]any{"source_branch": req.Source, "target_branch": req.Target,
		"title": req.Title, "description": req.Body, "remove_source_branch": true}
	var mr gitLabMR
	if err := g.do(ctx, http.MethodPost, g.mrs(), nil, in, &mr); err != nil {
		return domain.MergeRequest{}, fmt.Errorf("open merge request: %w", err)
	}
	return mr.request(), nil
}

func (g *gitLab) Update(ctx context.Context, id int, title, body string) error {
	in := map[string]string{"title": title, "description": body}
	return g.do(ctx, http.MethodPut, g.mrs()+"/"+strconv.Itoa(id), nil, in, nil)
}

func (m gitLabMR) request() domain.MergeRequest {
	state := domain.RequestClosed
	switch m.State {
	case "opened":
		state = domain.RequestOpen
	case "merged":
		state = domain.RequestMerged
	}
	return domain.MergeRequest{ID: m.IID, URL: m.WebURL, Title: m.Title, State: state}
}
