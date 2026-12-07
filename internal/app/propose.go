package app

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/najeen182/gumleaf/internal/domain"
)

const (
	branchPrefix  = "gumleaf/"
	maxBranchSlug = 100
	requestFooter = "\n---\nOpened by gumleaf. A newer image updates this request. " +
		"Close it to skip this version; gumleaf won't open it again until a newer one appears.\n"
)

var unsafeBranchChars = regexp.MustCompile(`[^a-z0-9._-]+`)

// MergeRequests finds, opens and updates merge requests on a Git host.
type MergeRequests interface {
	Find(ctx context.Context, source, target string) (domain.MergeRequest, bool, error)
	Open(ctx context.Context, req domain.NewMergeRequest) (domain.MergeRequest, error)
	Update(ctx context.Context, id int, title, body string) error
}

// propose puts the bump for one file up for review instead of pushing it:
// one branch and one merge request per file, updated in place as newer
// images appear. A request someone closed is not reopened for the same
// versions.
func (j job) propose(ctx context.Context, path string, data []byte, bumps []Bump) error {
	message := commitMessage(path, bumps)
	title, body, _ := strings.Cut(message, "\n\n")
	branch := branchFor(path)

	existing, found, err := j.requests.Find(ctx, branch, j.base)
	if err != nil {
		return fmt.Errorf("find merge request: %w", err)
	}
	if found && existing.Title == title && existing.State != domain.RequestMerged {
		j.log.Info("merge request already "+string(existing.State), "file", path, "url", existing.URL)
		return nil
	}
	if err := j.repo.WriteFile(path, data); err != nil {
		return err
	}
	hash, err := j.repo.PushBranch(ctx, branch, message, path)
	if err != nil {
		return err
	}
	if found && existing.State == domain.RequestOpen {
		if err := j.requests.Update(ctx, existing.ID, title, body+requestFooter); err != nil {
			return fmt.Errorf("update merge request %s: %w", existing.URL, err)
		}
		j.log.Info("updated merge request", "file", path, "url", existing.URL, "commit", hash)
		return nil
	}
	mr, err := j.requests.Open(ctx, domain.NewMergeRequest{Source: branch, Target: j.base, Title: title, Body: body + requestFooter})
	if err != nil {
		return err
	}
	j.log.Info("opened merge request", "file", path, "url", mr.URL, "commit", hash)
	return nil
}

// branchFor names the branch for a compose file, stable across checks:
// "docker/compose/web.yaml" becomes "gumleaf/docker-compose-web.yaml".
func branchFor(path string) string {
	slug := unsafeBranchChars.ReplaceAllString(strings.ToLower(filepath.ToSlash(path)), "-")
	for strings.Contains(slug, "..") {
		slug = strings.ReplaceAll(slug, "..", ".")
	}
	if len(slug) > maxBranchSlug {
		slug = slug[:maxBranchSlug]
	}
	return branchPrefix + strings.Trim(slug, "-.")
}
