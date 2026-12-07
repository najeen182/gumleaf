package registry

import (
	"context"
	"errors"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/registry"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/mutate"
	"github.com/google/go-containerregistry/pkg/v1/random"
	"github.com/google/go-containerregistry/pkg/v1/remote"

	"github.com/najeen182/gumleaf/internal/domain"
)

// startRegistry runs an in-memory registry and pushes one image per tag.
func startRegistry(t *testing.T, repo string, tags ...string) string {
	t.Helper()
	srv := httptest.NewServer(registry.New())
	t.Cleanup(srv.Close)
	host := strings.TrimPrefix(srv.URL, "http://")

	img, err := random.Image(64, 1)
	if err != nil {
		t.Fatal(err)
	}
	for _, tag := range tags {
		ref, err := name.NewTag(host+"/"+repo+":"+tag, name.Insecure)
		if err != nil {
			t.Fatal(err)
		}
		if err := remote.Write(ref, img); err != nil {
			t.Fatal(err)
		}
	}
	return host
}

func TestTags(t *testing.T) {
	host := startRegistry(t, "team/web", "1.0.0", "1.1.0", "latest")
	c := New(0, name.Insecure)

	got, err := c.Tags(context.Background(), host+"/team/web")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	slices.Sort(got)
	want := []string{"1.0.0", "1.1.0", "latest"}
	if !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestTagsErrors(t *testing.T) {
	host := startRegistry(t, "team/web", "1.0.0")
	c := New(0, name.Insecure)

	for _, repo := range []string{"Bad Name!", host + "/team/missing"} {
		if _, err := c.Tags(context.Background(), repo); err == nil {
			t.Errorf("expected error for %q", repo)
		}
	}
}

func TestCreated(t *testing.T) {
	built := time.Date(2026, 12, 1, 9, 18, 59, 0, time.UTC)
	srv := httptest.NewServer(registry.New())
	t.Cleanup(srv.Close)
	host := strings.TrimPrefix(srv.URL, "http://")
	img, err := random.Image(64, 1)
	if err != nil {
		t.Fatal(err)
	}
	img, err = mutate.CreatedAt(img, v1.Time{Time: built})
	if err != nil {
		t.Fatal(err)
	}
	ref, _ := name.NewTag(host+"/team/api:develop-abc", name.Insecure)
	if err := remote.Write(ref, img); err != nil {
		t.Fatal(err)
	}

	c := New(0, name.Insecure)
	got, err := c.Created(context.Background(), host+"/team/api", "develop-abc")
	if err != nil || !got.Equal(built) {
		t.Errorf("got %v, %v", got, err)
	}
	if _, err := c.Created(context.Background(), host+"/team/api", "gone"); !errors.Is(err, domain.ErrTagNotFound) {
		t.Errorf("missing tag: got %v", err)
	}
}
