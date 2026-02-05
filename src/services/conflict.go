package services

import (
	"roadkit/src/models"
)

// Conflict represents one feature with differing local and GitHub state (FR-009).
type Conflict struct {
	FeatureTitle  string
	LocalTitle    string
	RemoteTitle   string
	LocalStatus   string
	RemoteStatus  string
	GitHubIssueID string
}

// DetectConflicts compares local features with GitHub issue state.
// Returns list of features where both local and remote have been updated (e.g. different title/body/updated).
func DetectConflicts(local []models.Feature, remoteByNumber map[int]GitHubIssueRef) []Conflict {
	var out []Conflict
	for _, f := range local {
		num, ok := IssueNumberFromID(f.GitHubIssueID)
		if !ok {
			continue
		}
		remote, ok := remoteByNumber[num]
		if !ok {
			continue
		}
		if localChanged(f, remote) && remoteChanged(f, remote) {
			out = append(out, Conflict{
				FeatureTitle:  f.Title,
				LocalTitle:    f.Title,
				RemoteTitle:   remote.Title,
				LocalStatus:   f.Status,
				RemoteStatus:  remote.State,
				GitHubIssueID: f.GitHubIssueID,
			})
		}
	}
	return out
}

// GitHubIssueRef is a minimal view of an issue for conflict detection.
type GitHubIssueRef struct {
	Number int
	Title  string
	Body   string
	State  string
}

func localChanged(f models.Feature, r GitHubIssueRef) bool {
	return f.Title != r.Title || f.Description != r.Body || f.Status != r.State
}

func remoteChanged(f models.Feature, r GitHubIssueRef) bool {
	return r.Title != "" || r.Body != "" || r.State != ""
}
