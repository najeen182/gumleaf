package targets

import (
	"crypto/sha256"
	"fmt"
	"regexp"
	"strings"

	"github.com/najeen182/gumleaf/internal/gitops"
)

const (
	// maxNameLen matches the limit config puts on repository names.
	maxNameLen = 63
	// hashNameLen is "repo-" plus 12 hex characters.
	hashNameLen = 17
)

var unsafeNameChars = regexp.MustCompile(`[^a-z0-9._-]+`)

// discoveredName turns "https://github.com/you/deploy.git" into
// "github.com-you-deploy", so two repos called deploy never share a clone.
func discoveredName(url, branch string) string {
	name := strings.TrimSuffix(strings.ToLower(url), ".git")
	name = strings.TrimPrefix(name[strings.Index(name, "://")+1:], "//")
	if branch != gitops.DefaultBranch {
		name += "-" + branch
	}
	name = unsafeNameChars.ReplaceAllString(name, "-")
	name = strings.Trim(name[:min(len(name), maxNameLen)], "-.")
	if name == "" {
		return fmt.Sprintf("repo-%x", sha256.Sum256([]byte(url)))[:hashNameLen]
	}
	return name
}

func branchOr(branch string) string {
	if branch == "" {
		return gitops.DefaultBranch
	}
	return branch
}
