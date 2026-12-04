package compose

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestParse(t *testing.T) {
	services, err := Parse(readFixture(t, "docker-compose.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if len(services) != 3 {
		t.Fatalf("got %d services, want 3 (build-only skipped)", len(services))
	}
	web, cache := services[0], services[2]
	if web.Name != "web" || web.Image != "nginx:1.27.0" || web.Labels["gumleaf.constraint"] != "~1.27" {
		t.Errorf("web parsed wrong: %+v", web)
	}
	if cache.Labels["gumleaf.strategy"] != "semver" || cache.Labels["gumleaf.allow-tags"] != `^\d+\.\d+\.\d+$` {
		t.Errorf("list-style labels not read: %+v", cache.Labels)
	}
}

func TestParseErrors(t *testing.T) {
	for _, in := range []string{"", "version: '3'", "services: [", "services:\n  a:\n    image: x\n    labels: 3"} {
		if _, err := Parse([]byte(in)); err == nil {
			t.Errorf("expected error for %q", in)
		}
	}
}

func TestSetImage(t *testing.T) {
	data := readFixture(t, "docker-compose.yml")
	services, _ := Parse(data)

	for _, svc := range services {
		out, err := SetImage(data, svc, "example/new:9.9.9")
		if err != nil {
			t.Fatalf("%s: %v", svc.Name, err)
		}
		before, after := strings.Split(string(data), "\n"), strings.Split(string(out), "\n")
		if changed := diffLines(before, after); changed != 1 {
			t.Errorf("%s: %d lines changed, want 1", svc.Name, changed)
		}
	}
}

func TestSetImageRefuses(t *testing.T) {
	data := readFixture(t, "docker-compose.yml")
	services, _ := Parse(data)

	if _, err := SetImage(data, services[0], "nginx:1\n  privileged: true"); err == nil {
		t.Error("expected injection attempt to be refused")
	}
	edited := []byte(strings.Replace(string(data), "nginx:1.27.0", "nginx:1.27.1", 1))
	if _, err := SetImage(edited, services[0], "nginx:1.28.0"); err == nil {
		t.Error("expected error when file changed after parse")
	}
}

func diffLines(a, b []string) int {
	if len(a) != len(b) {
		return -1
	}
	n := 0
	for i := range a {
		if a[i] != b[i] {
			n++
		}
	}
	return n
}
