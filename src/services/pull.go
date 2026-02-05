package services

import (
	"context"
	"fmt"
	"strings"

	"roadkit/src/models"
)

// PullResult holds pulled features and any conflicts (FR-002, FR-008).
type PullResult struct {
	Features []models.Feature
	Conflicts []Conflict
}

// Pull fetches issues from GitHub per pull_source (label only for now; project/both can be extended).
// Maps issues to features by issue number; merges with local; detects conflicts (FR-009).
func (c *GitHubClient) Pull(ctx context.Context, cfg *models.Config, local []models.Feature) (*PullResult, error) {
	label := ""
	if cfg.PullSource == "label" || cfg.PullSource == "both" {
		label = cfg.PullLabel
	}
	issues, err := c.ListIssues(ctx, label)
	if err != nil {
		return nil, fmt.Errorf("list issues: %w", err)
	}
	remoteByNumber := make(map[int]GitHubIssueRef)
	var merged []models.Feature
	localByNum := make(map[int]models.Feature)
	for _, f := range local {
		num, ok := IssueNumberFromID(f.GitHubIssueID)
		if ok {
			localByNum[num] = f
		}
	}
	for _, issue := range issues {
		if issue.Number == nil || issue.Title == nil {
			continue
		}
		num := *issue.Number
		title := *issue.Title
		body := ""
		if issue.Body != nil {
			body = *issue.Body
		}
		state := "open"
		if issue.State != nil {
			state = *issue.State
		}
		remoteByNumber[num] = GitHubIssueRef{Number: num, Title: title, Body: body, State: state}
		f := models.Feature{
			Title:          title,
			Description:    body,
			Status:         state,
			GitHubIssueID:  fmt.Sprintf("%d", num),
		}
		if existing, ok := localByNum[num]; ok {
			f.SpecRef = existing.SpecRef
		}
		merged = append(merged, f)
	}
	// Add local-only features (no GitHub issue yet)
	for _, f := range local {
		num, ok := IssueNumberFromID(f.GitHubIssueID)
		if !ok {
			merged = append(merged, f)
			continue
		}
		if _, seen := remoteByNumber[num]; !seen {
			merged = append(merged, f)
		}
	}
	conflicts := DetectConflicts(local, remoteByNumber)
	return &PullResult{Features: merged, Conflicts: conflicts}, nil
}

// ResolveConflict applies user choice: keep local or keep GitHub (FR-009).
func ResolveConflict(choice string, local *models.Feature, remote GitHubIssueRef) models.Feature {
	choice = strings.TrimSpace(strings.ToLower(choice))
	if choice == "github" || choice == "remote" || choice == "g" {
		return models.Feature{
			Title:         remote.Title,
			Description:   remote.Body,
			Status:        remote.State,
			GitHubIssueID: fmt.Sprintf("%d", remote.Number),
			SpecRef:       local.SpecRef,
		}
	}
	return *local
}
