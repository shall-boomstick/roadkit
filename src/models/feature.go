package models

// Feature is a unit of work tracked for the product roadmap.
// Represented locally (specs/config) and on GitHub (issue).
type Feature struct {
	Title          string            `yaml:"title" json:"title"`
	Status         string            `yaml:"status" json:"status"`
	Description    string            `yaml:"description,omitempty" json:"description,omitempty"`
	SpecRef        string            `yaml:"spec_ref,omitempty" json:"spec_ref,omitempty"`
	GitHubIssueID  string            `yaml:"github_issue_id,omitempty" json:"github_issue_id,omitempty"`
	Dates          map[string]string `yaml:"dates,omitempty" json:"dates,omitempty"`
}
