package services

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"roadkit/src/lib"
	"roadkit/src/models"
)

// RenderRoadmap builds the feature list from local discovery + queue and returns HTML or Markdown (FR-005).
// style is "timeline" or "board"; viewable in browser (SC-004).
func RenderRoadmap(repoRoot string, cfg *models.Config, style string) (string, error) {
	features, err := collectFeatures(repoRoot, cfg)
	if err != nil {
		return "", err
	}
	if style == "board" {
		return renderBoard(features), nil
	}
	return renderTimeline(features), nil
}

func collectFeatures(repoRoot string, cfg *models.Config) ([]models.Feature, error) {
	local, err := lib.DiscoverFeatures(repoRoot, nil)
	if err != nil {
		return nil, fmt.Errorf("discovery: %w", err)
	}
	if cfg != nil && len(cfg.Features) > 0 {
		byKey := make(map[string]models.Feature)
		for _, f := range local {
			key := f.SpecRef
			if key == "" {
				key = f.Title
			}
			byKey[key] = f
		}
		for _, f := range cfg.Features {
			key := f.SpecRef
			if key == "" {
				key = f.Title
			}
			byKey[key] = f
		}
		local = nil
		for _, v := range byKey {
			local = append(local, v)
		}
	}
	queue, _ := lib.ReadQueue(repoRoot)
	if len(queue) > 0 {
		byID := make(map[string]models.Feature)
		for _, f := range local {
			k := f.GitHubIssueID
			if k == "" {
				k = f.Title + ":" + f.SpecRef
			}
			byID[k] = f
		}
		for _, f := range queue {
			k := f.GitHubIssueID
			if k == "" {
				k = f.Title + ":" + f.SpecRef
			}
			byID[k] = f
		}
		local = nil
		for _, v := range byID {
			local = append(local, v)
		}
	}
	sort.Slice(local, func(i, j int) bool {
		return local[i].Title < local[j].Title
	})
	return local, nil
}

func renderTimeline(features []models.Feature) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html><head><meta charset=\"utf-8\"><title>Roadmap</title></head><body>\n")
	b.WriteString("<h1>Roadmap</h1>\n<ul>\n")
	for _, f := range features {
		link := ""
		if f.GitHubIssueID != "" {
			link = fmt.Sprintf(" <a href=\"#%s\">#%s</a>", f.GitHubIssueID, f.GitHubIssueID)
		}
		desc := f.Description
		if desc != "" {
			desc = ": " + escapeHTML(desc)
		}
		b.WriteString(fmt.Sprintf("<li><strong>%s</strong> [%s]%s%s</li>\n", escapeHTML(f.Title), escapeHTML(f.Status), link, escapeHTML(desc)))
	}
	b.WriteString("</ul>\n</body></html>\n")
	return b.String()
}

func renderBoard(features []models.Feature) string {
	byStatus := make(map[string][]models.Feature)
	for _, f := range features {
		s := f.Status
		if s == "" {
			s = "unknown"
		}
		byStatus[s] = append(byStatus[s], f)
	}
	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n<html><head><meta charset=\"utf-8\"><title>Roadmap</title></head><body>\n")
	b.WriteString("<h1>Roadmap (board)</h1>\n")
	order := []string{"draft", "in-progress", "open", "done", "closed"}
	seen := make(map[string]bool)
	for _, s := range order {
		seen[s] = true
		list := byStatus[s]
		if len(list) == 0 {
			continue
		}
		b.WriteString(fmt.Sprintf("<h2>%s</h2>\n<ul>\n", escapeHTML(s)))
		for _, f := range list {
			link := ""
			if f.GitHubIssueID != "" {
				link = fmt.Sprintf(" #%s", f.GitHubIssueID)
			}
			b.WriteString(fmt.Sprintf("<li>%s%s</li>\n", escapeHTML(f.Title), link))
		}
		b.WriteString("</ul>\n")
	}
	for s, list := range byStatus {
		if seen[s] {
			continue
		}
		b.WriteString(fmt.Sprintf("<h2>%s</h2>\n<ul>\n", escapeHTML(s)))
		for _, f := range list {
			b.WriteString(fmt.Sprintf("<li>%s</li>\n", escapeHTML(f.Title)))
		}
		b.WriteString("</ul>\n")
	}
	b.WriteString("</body></html>\n")
	return b.String()
}

func escapeHTML(s string) string {
	s = strings.ReplaceAll(s, "&", "&amp;")
	s = strings.ReplaceAll(s, "<", "&lt;")
	s = strings.ReplaceAll(s, ">", "&gt;")
	s = strings.ReplaceAll(s, "\"", "&quot;")
	return s
}

// PublishRoadmap renders the roadmap and publishes to the configured target (wiki, pages, or file) (FR-005).
func PublishRoadmap(repoRoot string, cfg *models.Config) error {
	if cfg == nil {
		return fmt.Errorf("config required for publish")
	}
	target := cfg.RoadmapPublishTarget
	if target == "" {
		target = "file"
	}
	style := cfg.RoadmapStyle
	if style == "" {
		style = "timeline"
	}
	content, err := RenderRoadmap(repoRoot, cfg, style)
	if err != nil {
		return err
	}
	switch target {
	case "file":
		path := cfg.RoadmapFilePath
		if path == "" {
			path = "docs/ROADMAP.html"
		}
		full := filepath.Join(repoRoot, path)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			return fmt.Errorf("mkdir: %w", err)
		}
		return os.WriteFile(full, []byte(content), 0644)
	case "wiki", "pages":
		return fmt.Errorf("publish target %q not yet implemented; use roadmap_publish_target: file", target)
	default:
		return fmt.Errorf("unknown roadmap_publish_target: %q", target)
	}
}
