package forge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"github.com/najeen182/gumleaf/internal/domain"
)

// routedHost answers each path with its reply, "{}" otherwise, and records
// the method, path and body of every call after the first (the open).
func routedHost(t *testing.T, replies map[string]string, calls *[]string) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body any
		_ = json.NewDecoder(r.Body).Decode(&body)
		data, _ := json.Marshal(body)
		*calls = append(*calls, r.Method+" "+r.URL.EscapedPath()+"?"+r.URL.RawQuery+" "+string(data))
		reply, ok := replies[r.URL.Path+"?"+r.URL.RawQuery]
		if !ok {
			reply = "{}"
		}
		_, _ = fmt.Fprint(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestOpenAssigns(t *testing.T) {
	tests := []struct {
		provider, repoURL, opened string
		replies                   map[string]string
		want                      []string
		err                       string
	}{
		{GitHub, "https://github.com/acme/deploy", `{"number":7,"html_url":"u"}`, nil, []string{
			`POST /repos/acme/deploy/issues/7/assignees? {"assignees":["ann"]}`,
			`POST /repos/acme/deploy/pulls/7/requested_reviewers? {"reviewers":["rob"]}`}, ""},
		{Gitea, "https://codeberg.org/acme/deploy", `{"number":7,"html_url":"u"}`, nil, []string{
			`PATCH /repos/acme/deploy/issues/7? {"assignees":["ann"]}`,
			`POST /repos/acme/deploy/pulls/7/requested_reviewers? {"reviewers":["rob"]}`}, ""},
		{GitLab, "https://gitlab.example.com/acme/deploy", `{"iid":7,"web_url":"u"}`,
			map[string]string{"/users?username=ann": `[{"id":11}]`, "/users?username=rob": `[]`}, []string{
				`GET /users?username=ann null`, `GET /users?username=rob null`,
				`PUT /projects/acme%2Fdeploy/merge_requests/7? {"assignee_ids":[11],"reviewer_ids":[]}`}, "no GitLab user rob"},
		{Bitbucket, "https://bitbucket.org/acme/deploy", `{"id":7,"title":"t","links":{"html":{"href":"u"}}}`, nil, []string{
			`PUT /repositories/acme/deploy/pullrequests/7? {"reviewers":[{"account_id":"rob"}],"title":"t"}`}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.provider, func(t *testing.T) {
			var calls []string
			replies := map[string]string{"/repos/acme/deploy/pulls?": tt.opened, "/projects/acme/deploy/merge_requests?": tt.opened,
				"/repositories/acme/deploy/pullrequests?": tt.opened}
			for k, v := range tt.replies {
				replies[k] = v
			}
			srv := routedHost(t, replies, &calls)
			assignees := []string{"ann"}
			if tt.provider == Bitbucket {
				assignees = nil
			}
			c, _ := New(Options{Provider: tt.provider, APIURL: srv.URL, RepoURL: tt.repoURL, Token: "tok", HTTP: srv.Client(),
				Assignees: assignees, Reviewers: []string{"rob"}})
			mr, err := c.Open(context.Background(), domain.NewMergeRequest{Source: "gumleaf/a", Target: "main", Title: "t"})
			if mr.ID != 7 || mr.URL != "u" {
				t.Fatalf("got %+v", mr)
			}
			if (tt.err == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), tt.err)) {
				t.Errorf("error %v, want %q", err, tt.err)
			}
			if !reflect.DeepEqual(calls[1:], tt.want) {
				t.Errorf("assigned with\n%s", strings.Join(calls[1:], "\n"))
			}
		})
	}
}

func TestOpenWithoutPeopleAssignsNothing(t *testing.T) {
	var calls []string
	srv := routedHost(t, map[string]string{"/repos/acme/deploy/pulls?": `{"number":7}`}, &calls)
	c, _ := New(Options{Provider: GitHub, APIURL: srv.URL, RepoURL: "https://github.com/acme/deploy", Token: "tok", HTTP: srv.Client()})
	if _, err := c.Open(context.Background(), domain.NewMergeRequest{Title: "t"}); err != nil || len(calls) != 1 {
		t.Errorf("got %v, calls %v", err, calls)
	}
}
