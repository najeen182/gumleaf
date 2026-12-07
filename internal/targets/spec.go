// Package targets decides which repositories and compose files to check,
// from the config list and from labels on running containers.
package targets

import (
	"fmt"
	"path/filepath"
	"slices"

	"github.com/najeen182/gumleaf/internal/config"
)

// Spec is a repository and branch with the compose files to watch in it.
type Spec struct {
	Name   string
	URL    string
	Branch string
	Auth   config.Auth
	Files  []string
	// MergeRequest is set when bumps should be proposed, not pushed.
	MergeRequest *config.MergeRequest
}

func (s Spec) key() string { return s.URL + "#" + s.Branch }

// FromConfig converts the repositories listed in gumleaf.yml.
func FromConfig(repos []config.Repository) []Spec {
	specs := make([]Spec, 0, len(repos))
	for _, r := range repos {
		specs = append(specs, Spec{Name: r.Name, URL: r.URL, Branch: branchOr(r.Branch), Auth: r.Auth,
			Files: r.ComposeFiles, MergeRequest: r.MergeRequest})
	}
	return specs
}

// FromLabels builds one Spec per repository and branch named in container
// labels. Containers with missing or unsafe labels are skipped and reported.
func FromLabels(all []map[string]string) ([]Spec, []error) {
	var specs []Spec
	var errs []error
	for _, labels := range all {
		url, file := labels[config.LabelGitURL], labels[config.LabelGitFile]
		if url == "" || !filepath.IsLocal(file) {
			errs = append(errs, fmt.Errorf("container labels need %s and a relative %s, got %q and %q",
				config.LabelGitURL, config.LabelGitFile, url, file))
			continue
		}
		mr, err := config.MergeRequestFromLabels(labels)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", url, err))
			continue
		}
		branch := branchOr(labels[config.LabelGitBranch])
		specs = append(specs, Spec{Name: discoveredName(url, branch), URL: url, Branch: branch, Files: []string{file}, MergeRequest: mr})
	}
	return Merge(specs), errs
}

// Merge combines specs for the same repository and branch. The first spec
// keeps its name and auth; files are added without duplicates. If any of
// them asks for merge requests, the repository gets merge requests.
func Merge(groups ...[]Spec) []Spec {
	var out []Spec
	index := map[string]int{}
	for _, group := range groups {
		for _, s := range group {
			i, ok := index[s.key()]
			if !ok {
				index[s.key()] = len(out)
				out = append(out, Spec{Name: s.Name, URL: s.URL, Branch: s.Branch, Auth: s.Auth,
					Files: slices.Clone(s.Files), MergeRequest: s.MergeRequest})
				continue
			}
			out[i].MergeRequest = combine(out[i].MergeRequest, s.MergeRequest)
			for _, f := range s.Files {
				if !slices.Contains(out[i].Files, f) {
					out[i].Files = append(out[i].Files, f)
				}
			}
		}
	}
	return out
}
