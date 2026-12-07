package forge

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/najeen182/gumleaf/internal/domain"
)

// bitbucketStates asks for pull requests in every state; Bitbucket lists
// only open ones by default.
var bitbucketStates = []string{"OPEN", "MERGED", "DECLINED", "SUPERSEDED"}

// bitbucket talks to Bitbucket Cloud pull requests.
type bitbucket struct {
	api
	workspace, repo string
}

type bitbucketPull struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	State string `json:"state"`
	Links struct {
		HTML struct {
			Href string `json:"href"`
		} `json:"html"`
	} `json:"links"`
}

func newBitbucket(a api, loc location, token string) (*bitbucket, error) {
	workspace, repo, err := loc.owner()
	if err != nil {
		return nil, err
	}
	a.header = header("Authorization", "Bearer "+token)
	return &bitbucket{api: a, workspace: workspace, repo: repo}, nil
}

func (b *bitbucket) pulls() string {
	return "/repositories/" + url.PathEscape(b.workspace) + "/" + url.PathEscape(b.repo) + "/pullrequests"
}

func (b *bitbucket) Find(ctx context.Context, source, target string) (domain.MergeRequest, bool, error) {
	query := url.Values{
		"q":       {fmt.Sprintf("source.branch.name=%q AND destination.branch.name=%q", source, target)},
		"state":   bitbucketStates,
		"sort":    {"-created_on"},
		"pagelen": {"1"},
	}
	var page struct {
		Values []bitbucketPull `json:"values"`
	}
	if err := b.do(ctx, http.MethodGet, b.pulls(), query, nil, &page); err != nil || len(page.Values) == 0 {
		return domain.MergeRequest{}, false, err
	}
	return page.Values[0].request(), true, nil
}

func (b *bitbucket) Open(ctx context.Context, req domain.NewMergeRequest) (domain.MergeRequest, error) {
	in := map[string]any{
		"title": req.Title, "description": req.Body, "close_source_branch": true,
		"source":      map[string]any{"branch": map[string]string{"name": req.Source}},
		"destination": map[string]any{"branch": map[string]string{"name": req.Target}},
	}
	var pull bitbucketPull
	if err := b.do(ctx, http.MethodPost, b.pulls(), nil, in, &pull); err != nil {
		return domain.MergeRequest{}, fmt.Errorf("open pull request: %w", err)
	}
	return pull.request(), nil
}

func (b *bitbucket) Update(ctx context.Context, id int, title, body string) error {
	in := map[string]string{"title": title, "description": body}
	return b.do(ctx, http.MethodPut, b.pulls()+"/"+strconv.Itoa(id), nil, in, nil)
}

func (p bitbucketPull) request() domain.MergeRequest {
	state := domain.RequestClosed
	switch p.State {
	case "OPEN":
		state = domain.RequestOpen
	case "MERGED":
		state = domain.RequestMerged
	}
	return domain.MergeRequest{ID: p.ID, URL: p.Links.HTML.Href, Title: p.Title, State: state}
}
