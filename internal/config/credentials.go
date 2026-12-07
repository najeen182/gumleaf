package config

import (
	"errors"
	"strings"
)

// Credential gives access to every repository whose URL starts with URL,
// like Argo CD's credential templates. A discovered repository is only used
// when a credential matches, so a container label alone can never point
// gumleaf at a repository you did not allow.
type Credential struct {
	URL  string `yaml:"url"`
	Auth `yaml:",inline"`
	// MergeRequest says where to open merge requests for repositories whose
	// labels ask for them.
	MergeRequest *MergeRequest `yaml:"merge_request"`
	// RequireMergeRequest sends every bump through a merge request, whatever
	// the labels say: anyone who can deploy a stack can set its labels.
	RequireMergeRequest bool `yaml:"require_merge_request"`
}

func (c Credential) validate() error {
	errs := []error{c.Auth.validate()}
	switch {
	case c.MergeRequest != nil:
		errs = append(errs, c.MergeRequest.Validate(c.URL))
	case c.RequireMergeRequest:
		errs = append(errs, MergeRequest{}.Validate(c.URL))
	}
	return errors.Join(errs...)
}

// MergeRequestFor combines what labels asked for (nil for a push) with this
// entry. People named in labels replace the entry's. It returns nil when
// the bump should be pushed.
func (c Credential) MergeRequestFor(fromLabels *MergeRequest) *MergeRequest {
	if fromLabels == nil && !c.RequireMergeRequest {
		return nil
	}
	var m MergeRequest
	if c.MergeRequest != nil {
		m = *c.MergeRequest
	}
	if fromLabels != nil && len(fromLabels.Assignees) > 0 {
		m.Assignees = fromLabels.Assignees
	}
	if fromLabels != nil && len(fromLabels.Reviewers) > 0 {
		m.Reviewers = fromLabels.Reviewers
	}
	return &m
}

// CredentialFor returns the most specific credential whose URL prefixes url.
func CredentialFor(creds []Credential, url string) (Credential, bool) {
	var best Credential
	found := false
	for _, c := range creds {
		if hasURLPrefix(url, c.URL) && (!found || len(c.URL) > len(best.URL)) {
			best, found = c, true
		}
	}
	return best, found
}

// hasURLPrefix matches whole path segments, so "https://host/you" covers
// "https://host/you/deploy.git" but not "https://host/younger/deploy.git".
// The ":" case handles scp-style URLs such as "git@host:you/deploy.git".
func hasURLPrefix(url, prefix string) bool {
	prefix = strings.TrimSuffix(prefix, "/")
	if prefix == "" {
		return false
	}
	return url == prefix || strings.HasPrefix(url, prefix+"/") || strings.HasPrefix(url, prefix+":")
}
