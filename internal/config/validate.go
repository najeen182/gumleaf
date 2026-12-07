package config

import (
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"regexp"
)

// namePattern keeps repository names safe to use as a directory name.
var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,62}$`)

func (c Config) validate() error {
	errs := c.validateSources()
	if c.Interval < MinInterval {
		errs = append(errs, fmt.Errorf("interval %s is below the minimum of %s", c.Interval, MinInterval))
	}
	if c.RegistryTimeout < 0 {
		errs = append(errs, errors.New("registry_timeout cannot be negative"))
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(c.LogLevel)); err != nil {
		errs = append(errs, fmt.Errorf("log_level %q: use debug, info, warn or error", c.LogLevel))
	}
	return errors.Join(errs...)
}

// validateSources checks where repositories come from: the explicit list,
// discovery, and the credentials both can use.
func (c Config) validateSources() []error {
	var errs []error
	if len(c.Repositories) == 0 && c.Discovery == "" {
		errs = append(errs, errors.New("set repositories, or discovery: docker"))
	}
	if c.Discovery != "" && c.Discovery != DiscoveryDocker {
		errs = append(errs, fmt.Errorf("discovery %q: only %q is supported", c.Discovery, DiscoveryDocker))
	}
	seen := map[string]bool{}
	for i, repo := range c.Repositories {
		if err := repo.validate(); err != nil {
			errs = append(errs, fmt.Errorf("repositories[%d]: %w", i, err))
		}
		if seen[repo.Name] {
			errs = append(errs, fmt.Errorf("repositories[%d]: name %q is already used, set name to tell them apart", i, repo.Name))
		}
		seen[repo.Name] = true
	}
	for i, cred := range c.Credentials {
		if cred.URL == "" {
			errs = append(errs, fmt.Errorf("credentials[%d]: url is required", i))
		}
		if err := cred.validate(); err != nil {
			errs = append(errs, fmt.Errorf("credentials[%d]: %w", i, err))
		}
	}
	return errs
}

func (r Repository) validate() error {
	var errs []error
	if r.URL == "" {
		errs = append(errs, errors.New("url is required"))
	}
	if !namePattern.MatchString(r.Name) {
		errs = append(errs, fmt.Errorf("name %q: use lowercase letters, digits, '.', '_' or '-'", r.Name))
	}
	if len(r.ComposeFiles) == 0 {
		errs = append(errs, errors.New("compose_files needs at least one file"))
	}
	for _, path := range r.ComposeFiles {
		if !filepath.IsLocal(path) {
			errs = append(errs, fmt.Errorf("compose file %q must be relative to the repository", path))
		}
	}
	if err := r.Auth.validate(); err != nil {
		errs = append(errs, err)
	}
	if r.MergeRequest != nil {
		errs = append(errs, r.MergeRequest.validate(r.URL))
	}
	return errors.Join(errs...)
}
