package registry

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/go-containerregistry/pkg/name"
	v1 "github.com/google/go-containerregistry/pkg/v1"
	"github.com/google/go-containerregistry/pkg/v1/remote"
	"github.com/google/go-containerregistry/pkg/v1/remote/transport"

	"github.com/najeen182/gumleaf/internal/domain"
)

// defaultPlatform is read for multi-platform images. All platforms of one
// build share a build date, so which one hardly matters.
var defaultPlatform = v1.Platform{OS: "linux", Architecture: "amd64"}

// Created returns when the image under tag was built, from its config. A
// missing tag gives domain.ErrTagNotFound.
func (c *Client) Created(ctx context.Context, repository, tag string) (time.Time, error) {
	ref, err := name.NewTag(repository+":"+tag, c.options...)
	if err != nil {
		return time.Time{}, fmt.Errorf("parse %s:%s: %w", repository, tag, err)
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()

	puller, err := c.pullers.get()
	if err != nil {
		return time.Time{}, err
	}
	img, err := remote.Image(ref, remote.WithContext(ctx), remote.Reuse(puller))
	if err != nil {
		var terr *transport.Error
		if errors.As(err, &terr) && terr.StatusCode == http.StatusNotFound {
			return time.Time{}, fmt.Errorf("%s: %w", ref, domain.ErrTagNotFound)
		}
		return time.Time{}, fmt.Errorf("read %s: %w", ref, err)
	}
	cfg, err := img.ConfigFile()
	if err != nil {
		return time.Time{}, fmt.Errorf("read config of %s: %w", ref, err)
	}
	return cfg.Created.Time, nil
}
