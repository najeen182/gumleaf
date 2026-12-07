package targets

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/najeen182/gumleaf/internal/app"
	"github.com/najeen182/gumleaf/internal/config"
)

// Repo is a Git checkout gumleaf can update and close.
type Repo interface {
	app.Repo
	Close() error
}

// Opener clones or opens the repository a Spec describes.
type Opener func(ctx context.Context, spec Spec) (Repo, error)

// RequestsFor makes the merge request client for a Spec in merge request
// mode.
type RequestsFor func(spec Spec) (app.MergeRequests, error)

// LabelLister lists the labels of running containers that carry label.
type LabelLister interface {
	LabelsWith(ctx context.Context, label string) ([]map[string]string, error)
}

// Source works out the repositories to check on each cycle. Repositories are
// opened the first time they are needed and reused after that, so one that
// is down at startup only skips a cycle instead of stopping gumleaf.
type Source struct {
	Static      []Spec
	Docker      LabelLister // nil turns discovery off
	Credentials []config.Credential
	Open        Opener
	Requests    RequestsFor
	Log         *slog.Logger
	repos       map[string]Repo
	warned      map[string]bool
}

// Targets returns every repository that could be opened, plus the errors for
// those that could not.
func (s *Source) Targets(ctx context.Context) ([]app.Target, error) {
	specs, errs := s.specs(ctx)
	targets := make([]app.Target, 0, len(specs))
	for _, spec := range specs {
		repo, err := s.repo(ctx, spec)
		var requests app.MergeRequests
		if err == nil && spec.MergeRequest != nil {
			requests, err = s.Requests(spec)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", spec.Name, err))
			continue
		}
		targets = append(targets, app.Target{Name: spec.Name, Repo: repo, Files: spec.Files, Base: spec.Branch, Requests: requests})
	}
	return targets, errors.Join(errs...)
}

// Close closes every repository opened so far.
func (s *Source) Close() error {
	var errs []error
	for _, r := range s.repos {
		errs = append(errs, r.Close())
	}
	return errors.Join(errs...)
}

func (s *Source) repo(ctx context.Context, spec Spec) (Repo, error) {
	if r, ok := s.repos[spec.key()]; ok {
		return r, nil
	}
	r, err := s.Open(ctx, spec)
	if err != nil {
		return nil, err
	}
	if s.repos == nil {
		s.repos = map[string]Repo{}
	}
	s.repos[spec.key()] = r
	return r, nil
}
