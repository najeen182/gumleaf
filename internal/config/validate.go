package config

import (
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
)

func (c Config) validate() error {
	var errs []error
	if c.Repository.URL == "" {
		errs = append(errs, errors.New("repository.url is required"))
	}
	if len(c.ComposeFiles) == 0 {
		errs = append(errs, errors.New("compose_files needs at least one file"))
	}
	for _, path := range c.ComposeFiles {
		if !filepath.IsLocal(path) {
			errs = append(errs, fmt.Errorf("compose file %q must be relative to the repository", path))
		}
	}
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
	if err := c.Repository.Auth.validate(); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}
