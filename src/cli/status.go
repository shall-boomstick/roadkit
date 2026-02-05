package cli

import (
	"fmt"
	"os"

	"roadkit/src/lib"
	"roadkit/src/models"
)

// runStatus lists local features and GitHub link status (issue id if present); output to stdout (contracts/cli.md).
func runStatus(repoRoot string, cfg *models.Config) int {
	if cfg == nil {
		cfg = &models.Config{}
	}
	features, err := lib.DiscoverFeatures(repoRoot, cfg.Features)
	if err != nil {
		fmt.Fprintln(os.Stderr, "discovery:", err)
		return ExitConfig
	}
	for _, f := range features {
		link := "—"
		if f.GitHubIssueID != "" {
			link = f.GitHubIssueID
		}
		fmt.Printf("%s\t%s\t%s\n", f.Title, f.Status, link)
	}
	return ExitSuccess
}
