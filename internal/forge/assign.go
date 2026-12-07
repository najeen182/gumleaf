package forge

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/najeen182/gumleaf/internal/domain"
)

func (g *gitHub) assign(ctx context.Context, mr domain.MergeRequest, assignees, reviewers []string) error {
	issue := "/repos/" + url.PathEscape(g.owner) + "/" + url.PathEscape(g.repo) + "/issues/" + strconv.Itoa(mr.ID)
	return errors.Join(
		postIfAny(ctx, g.api, issue+"/assignees", "assignees", assignees),
		postIfAny(ctx, g.api, g.pulls()+"/"+strconv.Itoa(mr.ID)+"/requested_reviewers", "reviewers", reviewers))
}

func (g *gitea) assign(ctx context.Context, mr domain.MergeRequest, assignees, reviewers []string) error {
	var errAssign error
	if len(assignees) > 0 {
		issue := "/repos/" + url.PathEscape(g.owner) + "/" + url.PathEscape(g.repo) + "/issues/" + strconv.Itoa(mr.ID)
		errAssign = g.do(ctx, http.MethodPatch, issue, nil, map[string][]string{"assignees": assignees}, nil)
	}
	return errors.Join(errAssign,
		postIfAny(ctx, g.api, g.pulls()+"/"+strconv.Itoa(mr.ID)+"/requested_reviewers", "reviewers", reviewers))
}

// assign on GitLab looks the usernames up first: its API only takes user
// IDs. People it can't find are reported, the rest are still set.
func (g *gitLab) assign(ctx context.Context, mr domain.MergeRequest, assignees, reviewers []string) error {
	assigneeIDs, errA := g.userIDs(ctx, assignees)
	reviewerIDs, errR := g.userIDs(ctx, reviewers)
	in := map[string][]int{"assignee_ids": assigneeIDs, "reviewer_ids": reviewerIDs}
	return errors.Join(errA, errR, g.do(ctx, http.MethodPut, g.mrs()+"/"+strconv.Itoa(mr.ID), nil, in, nil))
}

func (g *gitLab) userIDs(ctx context.Context, names []string) ([]int, error) {
	ids := []int{}
	var missing []string
	for _, name := range names {
		var users []struct {
			ID int `json:"id"`
		}
		if err := g.do(ctx, http.MethodGet, "/users", url.Values{"username": {name}}, nil, &users); err != nil {
			return ids, err
		}
		if len(users) == 0 {
			missing = append(missing, name)
			continue
		}
		ids = append(ids, users[0].ID)
	}
	if len(missing) > 0 {
		return ids, fmt.Errorf("no GitLab user %s", strings.Join(missing, ", "))
	}
	return ids, nil
}

// assign on Bitbucket sets reviewers only; it has no assignees. The title
// goes along because Bitbucket wants one on every update.
func (b *bitbucket) assign(ctx context.Context, mr domain.MergeRequest, _, reviewers []string) error {
	if len(reviewers) == 0 {
		return nil
	}
	people := make([]map[string]string, 0, len(reviewers))
	for _, r := range reviewers {
		key := "account_id"
		if strings.HasPrefix(r, "{") {
			key = "uuid"
		}
		people = append(people, map[string]string{key: r})
	}
	in := map[string]any{"title": mr.Title, "reviewers": people}
	return b.do(ctx, http.MethodPut, b.pulls()+"/"+strconv.Itoa(mr.ID), nil, in, nil)
}

func postIfAny(ctx context.Context, a api, path, key string, people []string) error {
	if len(people) == 0 {
		return nil
	}
	return a.do(ctx, http.MethodPost, path, nil, map[string][]string{key: people}, nil)
}
