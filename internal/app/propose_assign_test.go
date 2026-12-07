package app

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"strings"
	"testing"

	"github.com/najeen182/gumleaf/internal/domain"
)

// assignFails opens the request but can't assign people to it.
type assignFails struct{ fakeRequests }

func (f *assignFails) Open(ctx context.Context, req domain.NewMergeRequest) (domain.MergeRequest, error) {
	mr, _ := f.fakeRequests.Open(ctx, req)
	return mr, errors.New("no GitLab user rob")
}

func TestProposeReportsOpenedRequestWhenAssigningFails(t *testing.T) {
	repo := &fakeRepo{files: map[string]string{stackFile: stack}, base: map[string]string{stackFile: stack}}
	var logs bytes.Buffer
	u := newUpdater(repo, stackFile)
	u.Log = slog.New(slog.NewTextHandler(&logs, nil))
	u.Source = StaticSource{{Name: "deploy", Repo: repo, Files: []string{stackFile}, Base: "main", Requests: &assignFails{}}}
	err := u.RunOnce(context.Background())
	if err == nil || !strings.Contains(err.Error(), "rob") {
		t.Errorf("got %v", err)
	}
	if !strings.Contains(logs.String(), "opened merge request") || !strings.Contains(logs.String(), "mr/99") {
		t.Errorf("logs: %s", logs.String())
	}
}
