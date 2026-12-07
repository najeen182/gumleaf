package config

import (
	"errors"
	"fmt"
	"strings"
)

// Labels that pick how discovery writes a bump back.
const (
	LabelGitWrite  = LabelPrefix + "git.write"
	LabelAssignees = LabelPrefix + "merge_request.assignees"
	LabelReviewers = LabelPrefix + "merge_request.reviewers"

	WritePush         = "push"
	WriteMergeRequest = "merge-request"
)

// MergeRequestFromLabels reads what a container asks for: nil to push, or
// the people to put on its merge requests. Where to open them comes from
// the matching credentials entry, never from labels.
func MergeRequestFromLabels(labels map[string]string) (*MergeRequest, error) {
	switch write := labels[LabelGitWrite]; write {
	case "", WritePush:
		return nil, nil
	case WriteMergeRequest:
	default:
		return nil, fmt.Errorf("%s %q: use %s or %s", LabelGitWrite, write, WritePush, WriteMergeRequest)
	}
	m := &MergeRequest{Assignees: splitList(labels[LabelAssignees]), Reviewers: splitList(labels[LabelReviewers])}
	return m, errors.Join(checkPeople("assignees", m.Assignees), checkPeople("reviewers", m.Reviewers))
}

// splitList reads "alice, bob" as two names.
func splitList(s string) []string {
	var out []string
	for _, part := range strings.Split(s, ",") {
		if part = strings.TrimSpace(part); part != "" {
			out = append(out, part)
		}
	}
	return out
}
