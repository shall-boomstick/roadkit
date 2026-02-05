package cli

import (
	"context"
	"fmt"
	"os"

	"roadkit/src/lib"
	"roadkit/src/models"
	"roadkit/src/services"
)

func runPush(repoRoot string, cfg *models.Config) int {
	features, err := lib.DiscoverFeatures(repoRoot, cfg.Features)
	if err != nil {
		fmt.Fprintln(os.Stderr, "discovery:", err)
		return ExitConfig
	}
	if len(features) == 0 {
		fmt.Fprintln(os.Stderr, "no features to push (add specs or config features)")
		return ExitConfig
	}
	ctx := context.Background()
	client, err := services.NewGitHubClient(ctx, cfg.Repo, cfg.RateLimitMaxRetries)
	if err != nil {
		fmt.Fprintln(os.Stderr, "github auth:", err)
		return ExitAuth
	}
	result, err := client.Push(ctx, features, dryRun)
	if err != nil {
		fmt.Fprintln(os.Stderr, "push:", err)
		return ExitNetwork
	}
	if !dryRun && len(result.Created) > 0 {
		if err := lib.WriteStateBack(repoRoot, features, result.Created); err != nil {
			fmt.Fprintln(os.Stderr, "write state:", err)
			return ExitConfig
		}
	}
	if outputJSON {
		fmt.Printf(`{"created":%d,"updated":%d,"conflicts":0}`+"\n", len(result.Created), len(result.Updated))
	} else {
		fmt.Printf("created=%d updated=%d\n", len(result.Created), len(result.Updated))
	}
	return ExitSuccess
}
