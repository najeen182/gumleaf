// Command gumleaf watches compose files in a Git repository and pushes a
// commit whenever a newer image is published.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/najeen182/gumleaf/internal/config"
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

const usage = `usage: gumleaf <command> [flags]

commands:
  run      watch compose files and push image bumps
  version  print the version

run flags:
  -config path  config file (default gumleaf.yml, or set GUMLEAF_CONFIG)
  -once         check once and exit
  -dry-run      log what would change, do not commit
`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "gumleaf:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Fprint(os.Stderr, usage)
		return errors.New("missing command")
	}
	switch args[0] {
	case "run":
		return runCommand(args[1:])
	case "version":
		fmt.Println(version)
		return nil
	case "help", "-h", "--help":
		fmt.Print(usage)
		return nil
	default:
		return fmt.Errorf("unknown command %q, see gumleaf help", args[0])
	}
}

func runCommand(args []string) error {
	flags := flag.NewFlagSet("run", flag.ContinueOnError)
	configPath := flags.String(configFlag, config.DefaultConfigFile, "config file")
	once := flags.Bool("once", false, "check once and exit")
	dryRun := flags.Bool("dry-run", false, "log what would change, do not commit")
	if err := flags.Parse(args); err != nil {
		return err
	}

	cfg, err := loadConfig(flags, *configPath)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	updater, closeRepo, err := newUpdater(cfg, *dryRun)
	if err != nil {
		return err
	}
	defer func() {
		if err := closeRepo(); err != nil {
			updater.Log.Warn("close repository", "err", err)
		}
	}()

	if *once {
		return updater.RunOnce(ctx)
	}
	updater.Log.Info("gumleaf started", "version", version, "interval", cfg.Interval, "repositories", len(cfg.Repositories), "discovery", cfg.Discovery)
	return updater.Run(ctx, cfg.Interval)
}
