package lib

import (
	"os"
	"path/filepath"
	"regexp"

	"roadkit/src/models"
)

// SpecDirPattern matches specs/NNN-short-name (e.g. 001-github-roadmap-sync).
var SpecDirPattern = regexp.MustCompile(`^(\d{3})-(.+)$`)

// DiscoverFeatures scans repoRoot/specs for NNN-* directories and optional config features.
// Each specs/NNN-name/ with a spec.md is one feature; title/status from spec or directory name.
// Merges with any features listed in config (config wins for github_issue_id).
func DiscoverFeatures(repoRoot string, configFeatures []models.Feature) ([]models.Feature, error) {
	specsDir := filepath.Join(repoRoot, "specs")
	entries, err := os.ReadDir(specsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return configFeatures, nil
		}
		return nil, err
	}
	var fromSpecs []models.Feature
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		if !SpecDirPattern.MatchString(name) {
			continue
		}
		specPath := filepath.Join(specsDir, name, "spec.md")
		if _, err := os.Stat(specPath); err != nil {
			continue
		}
		title := name
		if t := extractTitleFromSpec(specPath); t != "" {
			title = t
		}
		f := models.Feature{
			Title:   title,
			Status:  "draft",
			SpecRef: filepath.Join("specs", name, "spec.md"),
		}
		fromSpecs = append(fromSpecs, f)
	}
	return mergeFeatures(fromSpecs, configFeatures), nil
}

func extractTitleFromSpec(specPath string) string {
	data, err := os.ReadFile(specPath)
	if err != nil {
		return ""
	}
	// Look for "# Feature Specification: Title" or "**Feature Branch**" and use dir name as fallback
	lines := splitLines(string(data))
	for _, line := range lines {
		if len(line) > 0 && line[0] == '#' {
			// First # line is often the title
			return trimMarkdownHeading(line)
		}
	}
	return ""
}

func splitLines(s string) []string {
	var out []string
	for len(s) > 0 {
		i := 0
		for i < len(s) && s[i] != '\n' {
			i++
		}
		out = append(out, s[:i])
		if i < len(s) {
			i++
		}
		s = s[i:]
	}
	return out
}

func trimMarkdownHeading(line string) string {
	for len(line) > 0 && (line[0] == '#' || line[0] == ' ') {
		line = line[1:]
	}
	return line
}

// mergeFeatures merges fromSpecs with config features by title/spec_ref; config provides github_issue_id.
func mergeFeatures(fromSpecs, configFeatures []models.Feature) []models.Feature {
	byKey := make(map[string]models.Feature)
	for _, f := range fromSpecs {
		key := f.SpecRef
		if key == "" {
			key = f.Title
		}
		byKey[key] = f
	}
	for _, f := range configFeatures {
		key := f.SpecRef
		if key == "" {
			key = f.Title
		}
		existing, ok := byKey[key]
		if ok {
			if f.GitHubIssueID != "" {
				existing.GitHubIssueID = f.GitHubIssueID
			}
			if f.Status != "" {
				existing.Status = f.Status
			}
			byKey[key] = existing
		} else {
			byKey[key] = f
		}
	}
	out := make([]models.Feature, 0, len(byKey))
	for _, f := range byKey {
		out = append(out, f)
	}
	return out
}
