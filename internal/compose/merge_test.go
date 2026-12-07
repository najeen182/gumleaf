package compose

import (
	"strings"
	"testing"
)

const anchored = `x-app: &x-app
  image: registry.example.com/team/api:develop-aaaa1111
  labels:
    - gumleaf.strategy=newest-build
x-extra: &x-extra
  environment: {A: "1"}
services:
  php:
    !!merge <<: *x-app
  queue:
    <<: [*x-extra, *x-app]
    labels:
      - other=x
  web:
    <<: *x-app
    image: registry.example.com/team/web:develop-aaaa1111
`

func TestParseFollowsMergeKeys(t *testing.T) {
	services, err := Parse([]byte(anchored))
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Service{}
	for _, s := range services {
		got[s.Name] = s
	}
	php, queue, web := got["php"], got["queue"], got["web"]
	if php.Image != "registry.example.com/team/api:develop-aaaa1111" || php.Labels["gumleaf.strategy"] != "newest-build" {
		t.Errorf("php: %+v", php)
	}
	// queue's own labels replace the anchor's, as in Compose.
	if queue.Image != php.Image || queue.Labels["gumleaf.strategy"] != "" || queue.Labels["other"] != "x" {
		t.Errorf("queue: %+v", queue)
	}
	if !php.SharesImage(queue) || php.SharesImage(web) || !strings.HasSuffix(web.Image, "/web:develop-aaaa1111") {
		t.Errorf("sharing wrong: web %+v", web)
	}

	out, err := SetImage([]byte(anchored), php, "registry.example.com/team/api:develop-bbbb2222")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(string(out), "develop-bbbb2222") != 1 || !strings.Contains(string(out), "web:develop-aaaa1111") {
		t.Errorf("anchor not patched once:\n%s", out)
	}
}
