package forge

import (
	"context"
	"fmt"

	"github.com/najeen182/gumleaf/internal/domain"
)

// provider is a Client that can also set who a request is for.
type provider interface {
	Client
	assign(ctx context.Context, mr domain.MergeRequest, assignees, reviewers []string) error
}

// withPeople assigns people to the requests it opens. Updates leave them
// alone, so changes made by hand stick.
type withPeople struct {
	provider
	assignees, reviewers []string
}

// Open returns the request even when assigning fails, so the caller can
// still say where it is.
func (w withPeople) Open(ctx context.Context, req domain.NewMergeRequest) (domain.MergeRequest, error) {
	mr, err := w.provider.Open(ctx, req)
	if err != nil || len(w.assignees)+len(w.reviewers) == 0 {
		return mr, err
	}
	if err := w.assign(ctx, mr, w.assignees, w.reviewers); err != nil {
		return mr, fmt.Errorf("assign people to %s: %w", mr.URL, err)
	}
	return mr, nil
}
