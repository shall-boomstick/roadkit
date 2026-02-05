package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"roadkit/src/lib"
	"roadkit/src/models"
	"roadkit/src/services"
)

var errDaemonConflicts = errors.New("conflicts")

const defaultDaemonIntervalSec = 60

// runDaemon runs push then pull at daemon_interval_sec; graceful shutdown on SIGINT/SIGTERM (FR-004).
// On rate limit or network error, retry is handled by GitHub client; after max retries exit with clear message (FR-011, FR-007).
func runDaemon(repoRoot string, cfg *models.Config) int {
	interval := cfg.DaemonIntervalSec
	if interval <= 0 {
		interval = defaultDaemonIntervalSec
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Fprintln(os.Stderr, "daemon: shutdown requested")
		cancel()
	}()

	cycle := 0
	for {
		cycle++
		if err := runDaemonCycle(ctx, repoRoot, cfg); err != nil {
			fmt.Fprintf(os.Stderr, "daemon: cycle %d failed: %v\n", cycle, err)
			if errors.Is(err, errDaemonConflicts) {
				return ExitConflicts
			}
			return ExitNetwork
		}
		select {
		case <-ctx.Done():
			fmt.Fprintln(os.Stderr, "daemon: stopped")
			return ExitSuccess
		case <-time.After(time.Duration(interval) * time.Second):
		}
	}
}

// runDaemonCycle runs push then pull once; uses same retry/backoff as normal push/pull (FR-011).
func runDaemonCycle(ctx context.Context, repoRoot string, cfg *models.Config) error {
	features, err := lib.DiscoverFeatures(repoRoot, cfg.Features)
	if err != nil {
		return fmt.Errorf("discovery: %w", err)
	}
	client, err := services.NewGitHubClient(ctx, cfg.Repo, cfg.RateLimitMaxRetries)
	if err != nil {
		return fmt.Errorf("github auth: %w", err)
	}
	// Push
	if len(features) > 0 {
		result, err := client.Push(ctx, features, false)
		if err != nil {
			return fmt.Errorf("push: %w", err)
		}
		if len(result.Created) > 0 {
			if err := lib.WriteStateBack(repoRoot, features, result.Created); err != nil {
				return fmt.Errorf("write state: %w", err)
			}
		}
	}
	// Pull
	stateFeatures, _ := lib.ReadQueue(repoRoot)
	local := features
	if len(stateFeatures) > 0 {
		byID := make(map[string]models.Feature)
		for _, f := range local {
			key := f.SpecRef
			if key == "" {
				key = f.Title
			}
			byID[key] = f
		}
		for _, f := range stateFeatures {
			key := f.SpecRef
			if key == "" {
				key = f.Title
			}
			if existing, ok := byID[key]; ok && f.GitHubIssueID != "" {
				existing.GitHubIssueID = f.GitHubIssueID
				byID[key] = existing
			} else if !ok {
				byID[key] = f
			}
		}
		local = nil
		for _, f := range byID {
			local = append(local, f)
		}
	}
	result, err := client.Pull(ctx, cfg, local)
	if err != nil {
		return fmt.Errorf("pull: %w", err)
	}
	if len(result.Conflicts) > 0 {
		return fmt.Errorf("%w: %d conflict(s); run roadkit pull interactively to resolve", errDaemonConflicts, len(result.Conflicts))
	}
	if err := lib.WriteQueue(repoRoot, result.Features); err != nil {
		return fmt.Errorf("write queue: %w", err)
	}
	return nil
}
