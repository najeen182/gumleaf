package targets

import (
	"context"
	"fmt"

	"github.com/najeen182/gumleaf/internal/config"
)

// specs merges the listed repositories with those found on running
// containers. Discovered ones need a matching credentials entry.
func (s *Source) specs(ctx context.Context) ([]Spec, []error) {
	static := s.withCredentials(s.Static)
	if s.Docker == nil {
		return static, nil
	}
	labels, err := s.Docker.LabelsWith(ctx, config.LabelGitURL)
	if err != nil {
		return static, []error{fmt.Errorf("docker discovery: %w", err)}
	}
	found, errs := FromLabels(labels)
	allowed := make([]Spec, 0, len(found))
	for _, spec := range found {
		cred, ok := config.CredentialFor(s.Credentials, spec.URL)
		if !ok {
			errs = append(errs, fmt.Errorf("discovered %s has no matching credentials entry, skipped", spec.URL))
			continue
		}
		spec.Auth = cred.Auth
		allowed = append(allowed, spec)
	}
	return Merge(static, allowed), errs
}

// withCredentials fills in auth for listed repositories that have none.
func (s *Source) withCredentials(specs []Spec) []Spec {
	out := make([]Spec, len(specs))
	for i, spec := range specs {
		if spec.Auth == (config.Auth{}) {
			if cred, ok := config.CredentialFor(s.Credentials, spec.URL); ok {
				spec.Auth = cred.Auth
			}
		}
		out[i] = spec
	}
	return out
}
