package targets

import (
	"context"
	"errors"
	"strings"

	"github.com/najeen182/gumleaf/internal/config"
)

type stubRepo struct {
	spec   Spec
	closed bool
}

func (r *stubRepo) Sync(context.Context) error      { return nil }
func (r *stubRepo) ReadFile(string) ([]byte, error) { return nil, nil }
func (r *stubRepo) WriteFile(string, []byte) error  { return nil }
func (r *stubRepo) Close() error                    { r.closed = true; return nil }
func (r *stubRepo) CommitAndPush(context.Context, string, ...string) (string, error) {
	return "", nil
}

type stubDocker struct {
	labels []map[string]string
	err    error
}

func (d stubDocker) LabelsWith(context.Context, string) ([]map[string]string, error) {
	return d.labels, d.err
}

func newSource(docker LabelLister, opened *[]*stubRepo) *Source {
	return &Source{
		Docker:      docker,
		Credentials: []config.Credential{{URL: "https://github.com/you/", Auth: config.Auth{TokenEnv: "GIT_TOKEN"}}},
		Open: func(_ context.Context, spec Spec) (Repo, error) {
			if strings.Contains(spec.URL, "unreachable") {
				return nil, errors.New("connection refused")
			}
			r := &stubRepo{spec: spec}
			*opened = append(*opened, r)
			return r, nil
		},
	}
}
