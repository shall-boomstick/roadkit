package cli

import (
	"roadkit/src/models"
)

// runSync runs push then pull; same flags and exit codes as push/pull (contracts/cli.md).
func runSync(repoRoot string, cfg *models.Config) int {
	code := runPush(repoRoot, cfg)
	if code != ExitSuccess {
		return code
	}
	return runPull(repoRoot, cfg)
}
