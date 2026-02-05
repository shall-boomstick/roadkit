package cli

import (
	"fmt"
	"os"
	"strings"

	"roadkit/src/models"
	"roadkit/src/services"
)

// runRoadmap dispatches roadmap generate | publish (contracts/cli.md).
func runRoadmap(repoRoot string, cfg *models.Config, args []string) int {
	sub := ""
	if len(args) > 0 {
		sub = strings.ToLower(strings.TrimSpace(args[0]))
	}
	switch sub {
	case "generate":
		return runRoadmapGenerate(repoRoot, cfg, args[1:])
	case "publish":
		return runRoadmapPublish(repoRoot, cfg, args[1:])
	default:
		fmt.Fprintln(os.Stderr, "Usage: roadkit roadmap <generate|publish> [options]")
		fmt.Fprintln(os.Stderr, "  generate  write roadmap to stdout or --out <path>")
		fmt.Fprintln(os.Stderr, "  publish   generate and publish to configured target")
		return ExitConfig
	}
}

func runRoadmapGenerate(repoRoot string, cfg *models.Config, _ []string) int {
	style := roadmapStyle(cfg)
	out, err := services.RenderRoadmap(repoRoot, cfg, style)
	if err != nil {
		fmt.Fprintln(os.Stderr, "roadmap:", err)
		return ExitConfig
	}
	fmt.Print(out)
	return ExitSuccess
}

func runRoadmapPublish(repoRoot string, cfg *models.Config, _ []string) int {
	// T022/T023: generate and publish to target
	if err := services.PublishRoadmap(repoRoot, cfg); err != nil {
		fmt.Fprintln(os.Stderr, "publish:", err)
		return ExitConfig
	}
	if outputJSON {
		fmt.Println(`{"published":true}`)
	} else {
		fmt.Println("roadmap published")
	}
	return ExitSuccess
}

func roadmapStyle(cfg *models.Config) string {
	if cfg == nil {
		return "timeline"
	}
	s := cfg.RoadmapStyle
	if s == "" {
		return "timeline"
	}
	return s
}
