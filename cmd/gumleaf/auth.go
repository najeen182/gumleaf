package main

import (
	"github.com/go-git/go-git/v5/plumbing/transport"

	"github.com/najeen182/gumleaf/internal/app"
	"github.com/najeen182/gumleaf/internal/config"
	"github.com/najeen182/gumleaf/internal/forge"
	"github.com/najeen182/gumleaf/internal/gitops"
	"github.com/najeen182/gumleaf/internal/targets"
)

// requestsFor builds the merge request client for a repository. The token
// is read on every cycle, so a rotated token file is picked up.
func requestsFor(spec targets.Spec) (app.MergeRequests, error) {
	m := spec.MergeRequest
	token, err := m.Token(spec.Auth)
	if err != nil {
		return nil, err
	}
	return forge.New(forge.Options{Provider: m.Provider, APIURL: m.APIURL, RepoURL: spec.URL, Token: token,
		Assignees: m.Assignees, Reviewers: m.Reviewers})
}

// gitAuth picks SSH or token auth. With neither configured it returns nil,
// which works for public HTTPS clones and local paths but not for pushing
// to most hosts.
func gitAuth(a config.Auth) (transport.AuthMethod, error) {
	if a.SSHKeyFile != "" {
		return gitops.SSHKeyAuth(a.SSHKeyFile, a.SSHPassphrase())
	}
	token, err := a.Token()
	if err != nil || token == "" {
		return nil, err
	}
	return gitops.TokenAuth(a.Username, token), nil
}
