package registry

import (
	"sync"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

// pullerMaxAge is how long one login is reused. A fresh puller reads the
// docker config again, so a rotated token is picked up without a restart.
const pullerMaxAge = 10 * time.Minute

// pullers hands out a remote.Puller that keeps one login per repository, so
// reading many tags costs one token request instead of one per tag.
type pullers struct {
	keychain authn.Keychain
	now      func() time.Time

	mu      sync.Mutex
	current *remote.Puller
	made    time.Time
}

func (p *pullers) get() (*remote.Puller, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.current != nil && p.now().Sub(p.made) < pullerMaxAge {
		return p.current, nil
	}
	puller, err := remote.NewPuller(remote.WithAuthFromKeychain(p.keychain), remote.WithPlatform(defaultPlatform))
	if err != nil {
		return nil, err
	}
	p.current, p.made = puller, p.now()
	return puller, nil
}
