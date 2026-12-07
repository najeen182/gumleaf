package forge

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/najeen182/gumleaf/internal/domain"
)

type call struct {
	method, path, query, auth string
	body                      map[string]any
}

// fakeHost answers every request with reply and records what it was asked.
func fakeHost(t *testing.T, reply string, calls *[]call) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c := call{method: r.Method, path: r.URL.EscapedPath(), query: r.URL.RawQuery,
			auth: r.Header.Get("Authorization") + r.Header.Get("PRIVATE-TOKEN")}
		_ = json.NewDecoder(r.Body).Decode(&c.body)
		*calls = append(*calls, c)
		_, _ = fmt.Fprint(w, reply)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestProviders(t *testing.T) {
	tests := []struct {
		provider, repoURL, reply  string
		findPath, findQuery, auth string
		want                      domain.MergeRequest
	}{
		{GitHub, "https://github.com/acme/deploy.git", `[{"number":7,"html_url":"u","title":"t","state":"closed","merged_at":"2026-12-01"}]`,
			"/repos/acme/deploy/pulls", "head=acme%3Agumleaf%2Fa", "Bearer tok", domain.MergeRequest{ID: 7, URL: "u", Title: "t", State: domain.RequestMerged}},
		{GitLab, "git@gitlab.example.com:group/sub/deploy.git", `[{"iid":3,"web_url":"u","title":"t","state":"opened"}]`,
			"/projects/group%2Fsub%2Fdeploy/merge_requests", "source_branch=gumleaf%2Fa", "tok", domain.MergeRequest{ID: 3, URL: "u", Title: "t", State: domain.RequestOpen}},
		{Gitea, "https://codeberg.org/acme/deploy", `[{"number":1,"head":{"ref":"other"},"base":{"ref":"main"}},{"number":2,"html_url":"u","title":"t","state":"closed","head":{"ref":"gumleaf/a"},"base":{"ref":"main"}}]`,
			"/repos/acme/deploy/pulls", "state=all", "token tok", domain.MergeRequest{ID: 2, URL: "u", Title: "t", State: domain.RequestClosed}},
		{Bitbucket, "https://bitbucket.org/acme/deploy.git", `{"values":[{"id":5,"title":"t","state":"DECLINED","links":{"html":{"href":"u"}}}]}`,
			"/repositories/acme/deploy/pullrequests", "source.branch.name", "Bearer tok", domain.MergeRequest{ID: 5, URL: "u", Title: "t", State: domain.RequestClosed}},
	}
	for _, tt := range tests {
		t.Run(tt.provider, func(t *testing.T) {
			var calls []call
			srv := fakeHost(t, tt.reply, &calls)
			c, err := New(Options{Provider: tt.provider, APIURL: srv.URL, RepoURL: tt.repoURL, Token: "tok", HTTP: srv.Client()})
			if err != nil {
				t.Fatal(err)
			}
			got, found, err := c.Find(context.Background(), "gumleaf/a", "main")
			if err != nil || !found || got != tt.want {
				t.Fatalf("find: got %+v %v %v", got, found, err)
			}
			f := calls[0]
			if f.method != http.MethodGet || f.path != tt.findPath || !strings.Contains(f.query, tt.findQuery) || f.auth != tt.auth {
				t.Errorf("find asked %+v", f)
			}
			if err := c.Update(context.Background(), got.ID, "new title", "body"); err != nil {
				t.Fatal(err)
			}
			if u := calls[1]; !strings.HasSuffix(u.path, fmt.Sprintf("/%d", got.ID)) || u.body["title"] != "new title" {
				t.Errorf("update asked %+v", u)
			}
		})
	}
}

func TestOpenSendsBranches(t *testing.T) {
	var calls []call
	srv := fakeHost(t, `{"iid":9,"web_url":"u","state":"opened"}`, &calls)
	c, _ := New(Options{Provider: GitLab, APIURL: srv.URL, RepoURL: "https://gitlab.example.com/g/deploy", Token: "tok", HTTP: srv.Client()})
	mr, err := c.Open(context.Background(), domain.NewMergeRequest{Source: "gumleaf/a", Target: "main", Title: "t", Body: "b"})
	if err != nil || mr.ID != 9 || mr.State != domain.RequestOpen {
		t.Fatalf("got %+v %v", mr, err)
	}
	b := calls[0].body
	if calls[0].method != http.MethodPost || b["source_branch"] != "gumleaf/a" || b["target_branch"] != "main" || b["remove_source_branch"] != true {
		t.Errorf("open asked %+v", calls[0])
	}
}

func TestErrorsDontLeakToken(t *testing.T) {
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, `{"message":"403 Forbidden"}`, http.StatusForbidden)
	}))
	t.Cleanup(srv.Close)
	c, _ := New(Options{Provider: GitHub, APIURL: srv.URL, RepoURL: "https://github.com/a/b", Token: "secret-token", HTTP: srv.Client()})
	_, _, err := c.Find(context.Background(), "x", "main")
	if err == nil || !strings.Contains(err.Error(), "403") || strings.Contains(err.Error(), "secret-token") {
		t.Errorf("got %v", err)
	}
}
