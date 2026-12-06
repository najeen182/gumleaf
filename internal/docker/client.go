// Package docker reads container labels from the Docker Engine API. It only
// ever lists containers, so it works behind a socket proxy that allows
// nothing else.
package docker

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

// DefaultHost is used when neither the config nor DOCKER_HOST names one.
const DefaultHost = "unix:///var/run/docker.sock"

const (
	containersPath = "/containers/json"
	// unixBaseURL is a placeholder host; requests go to the socket.
	unixBaseURL      = "http://docker"
	requestTimeout   = 15 * time.Second
	maxResponseBytes = 16 << 20
)

// Client talks to one Docker daemon.
type Client struct {
	http    *http.Client
	baseURL string
}

// New accepts unix://, tcp://, http:// and https:// hosts.
func New(host string) (*Client, error) {
	u, err := url.Parse(host)
	if err != nil {
		return nil, fmt.Errorf("parse docker host %q: %w", host, err)
	}
	c := &Client{http: &http.Client{Timeout: requestTimeout}}
	switch u.Scheme {
	case "unix":
		var dialer net.Dialer
		c.http.Transport = &http.Transport{
			DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
				return dialer.DialContext(ctx, "unix", u.Path)
			},
		}
		c.baseURL = unixBaseURL
	case "tcp":
		c.baseURL = "http://" + u.Host
	case "http", "https":
		c.baseURL = u.Scheme + "://" + u.Host
	default:
		return nil, fmt.Errorf("docker host %q: use unix://, tcp://, http:// or https://", host)
	}
	return c, nil
}

// LabelsWith returns the labels of every running container that has label.
func (c *Client) LabelsWith(ctx context.Context, label string) ([]map[string]string, error) {
	filters, err := json.Marshal(map[string][]string{"label": {label}})
	if err != nil {
		return nil, fmt.Errorf("encode filters: %w", err)
	}
	endpoint := c.baseURL + containersPath + "?filters=" + url.QueryEscape(string(filters))
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("list containers: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("list containers: docker answered %s", resp.Status)
	}

	var containers []struct {
		Labels map[string]string `json:"Labels"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxResponseBytes)).Decode(&containers); err != nil {
		return nil, fmt.Errorf("decode container list: %w", err)
	}
	labels := make([]map[string]string, 0, len(containers))
	for _, ct := range containers {
		labels = append(labels, ct.Labels)
	}
	return labels, nil
}
