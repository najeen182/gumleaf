// Package compose reads services from a compose file and rewrites image tags
// without touching the rest of the file.
package compose

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

const (
	keyServices = "services"
	keyImage    = "image"
	keyLabels   = "labels"
)

// Service is a compose service that runs a prebuilt image.
type Service struct {
	Name   string
	Image  string
	Labels map[string]string
	at     *yaml.Node // the image scalar, used to patch it in place
}

// Parse returns every service with an image. Build-only services are skipped.
func Parse(data []byte) ([]Service, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("parse compose file: %w", err)
	}
	if len(doc.Content) == 0 {
		return nil, errors.New("compose file is empty")
	}
	services := lookup(doc.Content[0], keyServices)
	if services == nil || services.Kind != yaml.MappingNode {
		return nil, errors.New("compose file has no services")
	}

	var out []Service
	for i := 0; i+1 < len(services.Content); i += 2 {
		name, body := services.Content[i].Value, services.Content[i+1]
		image := lookup(body, keyImage)
		if image == nil || image.Kind != yaml.ScalarNode {
			continue
		}
		labels, err := readLabels(lookup(body, keyLabels))
		if err != nil {
			return nil, fmt.Errorf("service %s: %w", name, err)
		}
		out = append(out, Service{Name: name, Image: image.Value, Labels: labels, at: image})
	}
	return out, nil
}

// lookup returns the value for key in a mapping node, or nil.
func lookup(n *yaml.Node, key string) *yaml.Node {
	if n == nil || n.Kind != yaml.MappingNode {
		return nil
	}
	for i := 0; i+1 < len(n.Content); i += 2 {
		if n.Content[i].Value == key {
			return n.Content[i+1]
		}
	}
	return nil
}

// readLabels accepts both compose label forms: a map, or a list of "k=v".
// Compose needs "$$" for a literal "$", so it is unescaped here.
func readLabels(n *yaml.Node) (map[string]string, error) {
	labels := map[string]string{}
	if n == nil {
		return labels, nil
	}
	switch n.Kind {
	case yaml.MappingNode:
		for i := 0; i+1 < len(n.Content); i += 2 {
			labels[n.Content[i].Value] = unescape(n.Content[i+1].Value)
		}
	case yaml.SequenceNode:
		for _, item := range n.Content {
			key, value, _ := strings.Cut(item.Value, "=")
			labels[key] = unescape(value)
		}
	default:
		return nil, errors.New("labels must be a map or a list")
	}
	return labels, nil
}

func unescape(value string) string {
	return strings.ReplaceAll(value, "$$", "$")
}
