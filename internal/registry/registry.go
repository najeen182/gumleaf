// Package registry talks to container registries to list available tags.
package registry

import (
	"context"
	"fmt"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

// DefaultTimeout bounds a single registry request.
const DefaultTimeout = 30 * time.Second

// Client lists tags using the credentials from the local docker config
// (~/.docker/config.json and credential helpers).
type Client struct {
	timeout  time.Duration
	keychain authn.Keychain
	options  []name.Option
	pullers  *pullers
}

// New returns a Client. A zero timeout falls back to DefaultTimeout.
func New(timeout time.Duration, opts ...name.Option) *Client {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	keychain := authn.DefaultKeychain
	return &Client{
		timeout: timeout, keychain: keychain, options: opts,
		pullers: &pullers{keychain: keychain, now: time.Now},
	}
}

// Tags returns every tag published for repository, e.g. "nginx" or
// "ghcr.io/owner/app".
func (c *Client) Tags(ctx context.Context, repository string) ([]string, error) {
	repo, err := name.NewRepository(repository, c.options...)
	if err != nil {
		return nil, fmt.Errorf("parse repository %q: %w", repository, err)
	}

	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	tags, err := remote.List(repo, remote.WithContext(ctx), remote.WithAuthFromKeychain(c.keychain))
	if err != nil {
		return nil, fmt.Errorf("list tags for %s: %w", repo, err)
	}
	return tags, nil
}
