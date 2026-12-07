package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/najeen182/gumleaf/internal/compose"
	"github.com/najeen182/gumleaf/internal/config"
	"github.com/najeen182/gumleaf/internal/domain"
	"github.com/najeen182/gumleaf/internal/strategy"
)

// Bump is one image change in a compose file.
type Bump struct {
	Service string
	From    string
	To      string
}

// bumpImages returns data with every managed service moved to its next image.
func (j job) bumpImages(ctx context.Context, data []byte, overrides config.Overrides) ([]byte, []Bump, error) {
	services, err := compose.Parse(data)
	if err != nil {
		return nil, nil, err
	}

	var bumps []Bump
	var errs []error
	for _, svc := range services {
		next, found, err := j.nextImage(ctx, svc, overrides[svc.Name])
		if errors.Is(err, config.ErrNotManaged) {
			continue
		}
		if err == nil && found {
			data, err = compose.SetImage(data, svc, next)
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("service %s: %w", svc.Name, err))
			continue
		}
		if found {
			bumps = append(bumps, Bump{Service: svc.Name, From: svc.Image, To: next})
		}
	}
	return data, bumps, errors.Join(errs...)
}

// nextImage resolves the image svc should move to, if any.
func (j job) nextImage(ctx context.Context, svc compose.Service, override map[string]string) (string, bool, error) {
	policy, err := config.PolicyFromLabels(config.MergeOverrides(svc.Labels, override))
	if err != nil {
		return "", false, err
	}
	if !domain.ValidImage(svc.Image) {
		return "", false, fmt.Errorf("image %q is not a plain reference (variables are not supported)", svc.Image)
	}

	repository, tag := domain.SplitImage(svc.Image)
	tags, err := j.tags.Tags(ctx, repository)
	if err != nil {
		return "", false, err
	}
	var next string
	var found bool
	if policy.Strategy == domain.StrategyNewestBuild {
		next, found, err = j.nextNewestBuild(ctx, repository, tag, tags, policy.AllowTags)
	} else {
		next, found, err = strategy.Next(policy, tag, tags)
	}
	if err != nil || !found {
		return "", false, err
	}
	return domain.JoinImage(repository, next), true, nil
}
