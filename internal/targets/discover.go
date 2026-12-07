package targets

import (
	"context"
	"fmt"

	"github.com/najeen182/gumleaf/internal/config"
)

// specs merges the listed repositories with those found on running
// containers. Discovered ones need a matching credentials entry. Containers
// that are skipped are a config matter, not a failed check, so they are
// warned about once rather than returned as errors every cycle.
func (s *Source) specs(ctx context.Context) ([]Spec, []error) {
	static := s.withCredentials(s.Static)
	if s.Docker == nil {
		return static, nil
	}
	labels, err := s.Docker.LabelsWith(ctx, config.LabelGitURL)
	if err != nil {
		return static, []error{fmt.Errorf("docker discovery: %w", err)}
	}
	found, skipped := FromLabels(labels)
	for _, err := range skipped {
		s.warnOnce(err.Error())
	}
	allowed := make([]Spec, 0, len(found))
	for _, spec := range found {
		cred, ok := config.CredentialFor(s.Credentials, spec.URL)
		if !ok {
			s.warnOnce(fmt.Sprintf("skipping %s: no matching credentials entry", spec.URL))
			continue
		}
		spec.Auth = cred.Auth
		spec.MergeRequest = cred.MergeRequestFor(spec.MergeRequest)
		if spec.MergeRequest != nil {
			if err := spec.MergeRequest.Validate(spec.URL); err != nil {
				s.warnOnce(fmt.Sprintf("skipping %s: %v", spec.URL, err))
				continue
			}
		}
		allowed = append(allowed, spec)
	}
	return Merge(static, allowed), nil
}

// warnOnce logs msg the first time it is seen while gumleaf runs.
func (s *Source) warnOnce(msg string) {
	if s.warned[msg] {
		return
	}
	if s.warned == nil {
		s.warned = map[string]bool{}
	}
	s.warned[msg] = true
	if s.Log != nil {
		s.Log.Warn(msg)
	}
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
