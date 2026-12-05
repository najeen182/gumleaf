package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/najeen182/gumleaf/internal/config"
)

const configFlag = "config"

// loadConfig reads GUMLEAF_CONFIG when it is set, otherwise the -config file.
// Setting both is refused so it is never unclear which one is in use.
func loadConfig(flags *flag.FlagSet, path string) (config.Config, error) {
	inline := os.Getenv(config.EnvConfig)
	if inline == "" {
		return config.Load(path)
	}
	if flagGiven(flags, configFlag) {
		return config.Config{}, fmt.Errorf("both -%s and %s are set, use one", configFlag, config.EnvConfig)
	}
	return config.Parse([]byte(inline), config.EnvConfig)
}

func flagGiven(flags *flag.FlagSet, name string) bool {
	given := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == name {
			given = true
		}
	})
	return given
}
