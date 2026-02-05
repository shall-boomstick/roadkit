package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"roadkit/src/lib"
	"roadkit/src/models"
)

// Global flags (contracts/cli.md)
var (
	configPath string
	outputJSON bool
	dryRun     bool
)

// Exit codes (contracts/cli.md)
const (
	ExitSuccess   = 0
	ExitConfig    = 1
	ExitAuth      = 2
	ExitNetwork   = 3
	ExitConflicts = 4
)

// Run is the CLI entrypoint; returns exit code.
func Run() int {
	flag.StringVar(&configPath, "config", "", "config file path (default: .roadkit.yaml or .specify/roadkit.yaml)")
	flag.BoolVar(&outputJSON, "output", false, "output JSON")
	flag.BoolVar(&outputJSON, "o", false, "output JSON (short)")
	flag.BoolVar(&dryRun, "dry-run", false, "report what would be done, do not mutate")
	flag.Parse()
	args := flag.Args()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "Usage: roadkit <push|pull|sync|roadmap|daemon|status> [options]")
		return ExitConfig
	}
	sub := strings.ToLower(args[0])
	repoRoot, err := findRepoRoot()
	if err != nil {
		fmt.Fprintln(os.Stderr, "repo root:", err)
		return ExitConfig
	}
	cfg, err := lib.LoadConfig(repoRoot, configPath)
	if err != nil && sub != "status" && sub != "list" {
		fmt.Fprintln(os.Stderr, "config:", err)
		return ExitConfig
	}
	switch sub {
	case "push":
		return runPush(repoRoot, cfg)
	case "pull":
		return runPull(repoRoot, cfg)
	case "sync":
		return runSync(repoRoot, cfg)
	case "roadmap":
		return runRoadmap(repoRoot, cfg, args[1:])
	case "daemon":
		return runDaemon(repoRoot, cfg)
	case "status", "list":
		return runStatus(repoRoot, cfg)
	default:
		fmt.Fprintf(os.Stderr, "unknown subcommand: %q\n", sub)
		return ExitConfig
	}
}

func findRepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir, nil
		}
		if _, err := os.Stat(filepath.Join(dir, ".specify")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("not a git or .specify repo root")
		}
		dir = parent
	}
}

