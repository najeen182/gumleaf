package forge

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const (
	requestTimeout   = 30 * time.Second
	maxResponseBytes = 4 << 20
	// maxErrorSnippet keeps a host's error message short in logs.
	maxErrorSnippet = 200
)

// api sends JSON requests to one host's API.
type api struct {
	base   string
	client *http.Client
	header http.Header
}

// do sends in as JSON (when not nil) and decodes the answer into out (when
// not nil). path must already be escaped.
func (a api) do(ctx context.Context, method, path string, query url.Values, in, out any) error {
	endpoint := strings.TrimSuffix(a.base, "/") + path
	if len(query) > 0 {
		endpoint += "?" + query.Encode()
	}
	var body io.Reader
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return err
	}
	for k, v := range a.header {
		req.Header[k] = v
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := a.client.Do(req)
	if err != nil {
		return fmt.Errorf("%s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	limited := io.LimitReader(resp.Body, maxResponseBytes)
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%s %s: %s: %s", method, path, resp.Status, snippet(limited))
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(limited).Decode(out)
}

// snippet reads the start of an error body, on one line.
func snippet(r io.Reader) string {
	data, _ := io.ReadAll(io.LimitReader(r, maxErrorSnippet))
	return strings.Join(strings.Fields(string(data)), " ")
}

func header(pairs ...string) http.Header {
	h := http.Header{}
	for i := 0; i+1 < len(pairs); i += 2 {
		h.Set(pairs[i], pairs[i+1])
	}
	return h
}
