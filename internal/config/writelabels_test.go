package config

import (
	"slices"
	"testing"
)

func TestMergeRequestFromLabels(t *testing.T) {
	tests := []struct {
		write, reviewers string
		want             []string // nil means push
		ok               bool
	}{
		{"", "", nil, true},
		{"push", "alice", nil, true},
		{"merge-request", "", []string{}, true},
		{"merge-request", " alice, bob ,", []string{"alice", "bob"}, true},
		{"merge-request", "alice;rm", nil, false},
		{"pull", "", nil, false},
	}
	for _, tt := range tests {
		m, err := MergeRequestFromLabels(map[string]string{LabelGitWrite: tt.write, LabelReviewers: tt.reviewers})
		if (err == nil) != tt.ok {
			t.Errorf("%q %q: error %v", tt.write, tt.reviewers, err)
			continue
		}
		if !tt.ok {
			continue
		}
		if (m == nil) != (tt.want == nil) || (m != nil && !slices.Equal(m.Reviewers, tt.want) && len(tt.want) > 0) {
			t.Errorf("%q %q: got %+v", tt.write, tt.reviewers, m)
		}
	}
}

func TestCredentialMergeRequestFor(t *testing.T) {
	cred := Credential{MergeRequest: &MergeRequest{Provider: "gitlab", Reviewers: []string{"lead"}}}
	if cred.MergeRequestFor(nil) != nil {
		t.Error("push turned into a merge request")
	}
	m := cred.MergeRequestFor(&MergeRequest{Assignees: []string{"you"}})
	if m.Provider != "gitlab" || !slices.Equal(m.Assignees, []string{"you"}) || !slices.Equal(m.Reviewers, []string{"lead"}) {
		t.Errorf("got %+v", m)
	}
	cred.RequireMergeRequest = true
	if m := cred.MergeRequestFor(nil); m == nil || m.Provider != "gitlab" {
		t.Errorf("required, got %+v", m)
	}
}

func TestCredentialValidate(t *testing.T) {
	tests := []struct {
		cred Credential
		ok   bool
	}{
		{Credential{URL: "https://github.com/you/", RequireMergeRequest: true}, true},
		{Credential{URL: "https://git.example.com/you/", RequireMergeRequest: true}, false},
		{Credential{URL: "https://git.example.com/you/", RequireMergeRequest: true, MergeRequest: &MergeRequest{Provider: "gitea"}}, true},
		{Credential{URL: "https://bitbucket.org/you/", MergeRequest: &MergeRequest{Assignees: []string{"x"}}}, false},
	}
	for _, tt := range tests {
		if err := tt.cred.validate(); (err == nil) != tt.ok {
			t.Errorf("%+v: got %v", tt.cred, err)
		}
	}
}
