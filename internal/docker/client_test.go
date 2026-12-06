package docker

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeDaemon answers GET /containers/json like Docker, honouring the label filter.
func fakeDaemon(t *testing.T) http.Handler {
	containers := []map[string]string{
		{"gumleaf.git.url": "https://github.com/you/deploy.git", "gumleaf.git.file": "web/docker-compose.yml"},
		{"com.docker.compose.project": "unrelated"},
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != containersPath {
			http.Error(w, "forbidden", http.StatusForbidden)
			return
		}
		var filters map[string][]string
		if err := json.Unmarshal([]byte(r.URL.Query().Get("filters")), &filters); err != nil {
			t.Errorf("bad filters: %v", err)
		}
		var out []map[string]any
		for _, labels := range containers {
			if _, ok := labels[filters["label"][0]]; ok {
				out = append(out, map[string]any{"Labels": labels})
			}
		}
		_ = json.NewEncoder(w).Encode(out)
	})
}

func TestLabelsWithOverTCP(t *testing.T) {
	srv := httptest.NewServer(fakeDaemon(t))
	defer srv.Close()

	c, err := New("tcp://" + strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	labels, err := c.LabelsWith(context.Background(), "gumleaf.git.url")
	if err != nil {
		t.Fatal(err)
	}
	if len(labels) != 1 || labels[0]["gumleaf.git.file"] != "web/docker-compose.yml" {
		t.Errorf("got %v", labels)
	}
}

func TestLabelsWithOverUnixSocket(t *testing.T) {
	sock := filepath.Join(os.TempDir(), "gumleaf-test.sock") // short path: unix sockets cap at ~100 bytes
	_ = os.Remove(sock)
	ln, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	srv := &httptest.Server{Listener: ln, Config: &http.Server{Handler: fakeDaemon(t)}}
	srv.Start()
	defer srv.Close()

	c, err := New("unix://" + sock)
	if err != nil {
		t.Fatal(err)
	}
	if labels, err := c.LabelsWith(context.Background(), "gumleaf.git.url"); err != nil || len(labels) != 1 {
		t.Errorf("got %v, %v", labels, err)
	}
}

func TestNewRejectsUnknownScheme(t *testing.T) {
	for _, host := range []string{"ssh://host", "npipe:////./pipe/docker", "::bad"} {
		if _, err := New(host); err == nil {
			t.Errorf("expected error for %q", host)
		}
	}
}

func TestDaemonError(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()
	c, _ := New(srv.URL)
	if _, err := c.LabelsWith(context.Background(), "x"); err == nil {
		t.Error("expected error for non-200 answer")
	}
}
