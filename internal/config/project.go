package config

import (
	"bytes"
	"errors"
	"fmt"
	"io"

	"go.yaml.in/yaml/v3"
)

// ProjectFile sits next to a compose file and overrides its gumleaf labels.
const ProjectFile = ".gumleaf.yml"

// Overrides maps service name to policy keys, e.g. {"web": {"strategy": "semver"}}.
type Overrides map[string]map[string]string

var overrideKeys = map[string]bool{
	KeyStrategy: true, KeyConstraint: true, KeyAllowTags: true, KeyTagSuffix: true,
}

// ParseProject reads a project file. Unknown keys are errors so typos do not
// silently fall back to label values.
func ParseProject(data []byte) (Overrides, error) {
	var file struct {
		Services Overrides `yaml:"services"`
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&file); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("parse %s: %w", ProjectFile, err)
	}
	for service, keys := range file.Services {
		for key := range keys {
			if !overrideKeys[key] {
				return nil, fmt.Errorf("%s: service %s: unknown key %q", ProjectFile, service, key)
			}
		}
	}
	return file.Services, nil
}

// MergeOverrides returns a copy of labels with each override applied as a
// gumleaf label, so the project file wins over the compose file.
func MergeOverrides(labels, overrides map[string]string) map[string]string {
	merged := make(map[string]string, len(labels)+len(overrides))
	for k, v := range labels {
		merged[k] = v
	}
	for k, v := range overrides {
		merged[LabelPrefix+k] = v
	}
	return merged
}
