package app

import (
	"strings"
	"testing"
)

func TestCommitMessageSingle(t *testing.T) {
	msg := commitMessage("docker-compose.yml", []Bump{{"web", "nginx:1.27.0", "nginx:1.27.3"}})
	want := "bump web to nginx:1.27.3\n\nweb: nginx:1.27.0 -> nginx:1.27.3\n\nfile: docker-compose.yml\n"
	if msg != want {
		t.Errorf("got %q", msg)
	}
}

func TestCommitSubjectDropsRegistry(t *testing.T) {
	to := "registry.example.com:5005/team/cms-backend:2.0.2"
	msg := commitMessage("cms.yml", []Bump{{"backend", "registry.example.com:5005/team/cms-backend:2.0.1", to}})
	subject, body, _ := strings.Cut(msg, "\n\n")
	if subject != "bump backend to cms-backend:2.0.2" || !strings.Contains(body, to) {
		t.Errorf("got %q", msg)
	}
}
