package services

import (
	"context"
	"fmt"

	"roadkit/src/models"
)

// PushResult holds created/updated issue numbers for write-back (FR-010).
type PushResult struct {
	Created []CreatedIssue
	Updated []int
}

type CreatedIssue struct {
	FeatureTitle string
	IssueNumber  int
}

// Push pushes local features to GitHub: create new issues or update existing by github_issue_id (FR-001, FR-010).
func (c *GitHubClient) Push(ctx context.Context, features []models.Feature, dryRun bool) (*PushResult, error) {
	result := &PushResult{}
	for _, f := range features {
		num, ok := IssueNumberFromID(f.GitHubIssueID)
		body := f.Description
		if body == "" {
			body = "Feature: " + f.Title
		}
		if dryRun {
			if ok {
				result.Updated = append(result.Updated, num)
			} else {
				result.Created = append(result.Created, CreatedIssue{FeatureTitle: f.Title, IssueNumber: 0})
			}
			continue
		}
		if ok {
			if err := c.UpdateIssue(ctx, num, f.Title, body); err != nil {
				return nil, fmt.Errorf("update issue %d: %w", num, err)
			}
			result.Updated = append(result.Updated, num)
		} else {
			n, err := c.CreateIssue(ctx, f.Title, body)
			if err != nil {
				return nil, fmt.Errorf("create issue for %q: %w", f.Title, err)
			}
			result.Created = append(result.Created, CreatedIssue{FeatureTitle: f.Title, IssueNumber: n})
		}
	}
	return result, nil
}
