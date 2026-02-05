package cli

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"

	"roadkit/src/lib"
	"roadkit/src/models"
	"roadkit/src/services"
)

func runPull(repoRoot string, cfg *models.Config) int {
	local, err := lib.DiscoverFeatures(repoRoot, cfg.Features)
	if err != nil {
		fmt.Fprintln(os.Stderr, "discovery:", err)
		return ExitConfig
	}
	// Merge with state file so we have github_issue_id for conflict detection
	stateFeatures, _ := lib.ReadQueue(repoRoot)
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
	ctx := context.Background()
	client, err := services.NewGitHubClient(ctx, cfg.Repo, cfg.RateLimitMaxRetries)
	if err != nil {
		fmt.Fprintln(os.Stderr, "github auth:", err)
		return ExitAuth
	}
	result, err := client.Pull(ctx, cfg, local)
	if err != nil {
		fmt.Fprintln(os.Stderr, "pull:", err)
		return ExitNetwork
	}
	if len(result.Conflicts) > 0 {
		if !isInteractive() {
			if outputJSON {
				fmt.Printf(`{"created":0,"updated":0,"conflicts":%d,"message":"resolve conflicts interactively"}`+"\n", len(result.Conflicts))
			} else {
				fmt.Fprintf(os.Stderr, "%d conflict(s); run interactively to resolve (keep local vs keep GitHub)\n", len(result.Conflicts))
				for _, c := range result.Conflicts {
					fmt.Printf("  %s (local: %q, github: %q)\n", c.FeatureTitle, c.LocalTitle, c.RemoteTitle)
				}
			}
			return ExitConflicts
		}
		resolved := result.Features
		for _, c := range result.Conflicts {
			fmt.Fprintf(os.Stderr, "Conflict: %s\n  local:  %s (%s)\n  github: %s (%s)\n", c.FeatureTitle, c.LocalTitle, c.LocalStatus, c.RemoteTitle, c.RemoteStatus)
			fmt.Fprint(os.Stderr, "Keep (l)ocal or (g)ithub? [l/g]: ")
			reader := bufio.NewReader(os.Stdin)
			line, _ := reader.ReadString('\n')
			choice := strings.TrimSpace(strings.ToLower(line))
			var localF models.Feature
			for _, f := range result.Features {
				if f.GitHubIssueID == c.GitHubIssueID {
					localF = f
					break
				}
			}
			n, _ := services.IssueNumberFromID(c.GitHubIssueID)
			remote := services.GitHubIssueRef{Number: n, Title: c.RemoteTitle, Body: "", State: c.RemoteStatus}
			f := services.ResolveConflict(choice, &localF, remote)
			for i := range resolved {
				if resolved[i].GitHubIssueID == c.GitHubIssueID {
					resolved[i] = f
					break
				}
			}
		}
		result.Features = resolved
	}
	if !dryRun {
		if err := lib.WriteQueue(repoRoot, result.Features); err != nil {
			fmt.Fprintln(os.Stderr, "write queue:", err)
			return ExitConfig
		}
	}
	if outputJSON {
		fmt.Printf(`{"created":0,"updated":%d,"conflicts":0}`+"\n", len(result.Features))
	} else {
		fmt.Printf("pulled=%d conflicts_resolved=%d\n", len(result.Features), len(result.Conflicts))
	}
	return ExitSuccess
}

func isInteractive() bool {
	fi, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}
