package domain

// RequestState is where a merge or pull request stands.
type RequestState string

// Request states, the same across Git hosts.
const (
	RequestOpen   RequestState = "open"
	RequestClosed RequestState = "closed"
	RequestMerged RequestState = "merged"
)

// MergeRequest is a merge request (GitLab) or pull request (GitHub, Gitea,
// Bitbucket) as gumleaf sees it.
type MergeRequest struct {
	ID    int
	URL   string
	Title string
	State RequestState
}

// NewMergeRequest is what gumleaf asks a Git host to open: Source into
// Target.
type NewMergeRequest struct {
	Source string
	Target string
	Title  string
	Body   string
}
