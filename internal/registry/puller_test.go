package registry

import (
	"testing"
	"time"

	"github.com/google/go-containerregistry/pkg/authn"
)

func TestPullerIsRenewed(t *testing.T) {
	now := time.Date(2026, 12, 7, 9, 0, 0, 0, time.UTC)
	p := &pullers{keychain: authn.DefaultKeychain, now: func() time.Time { return now }}
	first, err := p.get()
	if err != nil {
		t.Fatal(err)
	}
	now = now.Add(pullerMaxAge - time.Second)
	if again, _ := p.get(); again != first {
		t.Error("puller renewed too early")
	}
	now = now.Add(time.Second)
	if fresh, _ := p.get(); fresh == first {
		t.Error("puller not renewed after max age")
	}
}
