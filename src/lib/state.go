package lib

import (
	"fmt"
	"os"
	"path/filepath"

	"roadkit/src/models"
	"roadkit/src/services"

	"gopkg.in/yaml.v3"
)

// StateFilePath is the optional local state file for github_issue_id after first push (FR-010).
const StateFilePath = ".roadkit.state.yaml"

// stateFile shape for read/write
type stateFile struct {
	Features []models.Feature `yaml:"features,omitempty"`
}

// WriteStateBack writes new github_issue_id for features that were created (FR-010).
// repoRoot is the repository root; features is the list used for push; created is from PushResult.Created.
func WriteStateBack(repoRoot string, features []models.Feature, created []services.CreatedIssue) error {
	if len(created) == 0 {
		return nil
	}
	byTitle := make(map[string]int)
	for _, c := range created {
		byTitle[c.FeatureTitle] = c.IssueNumber
	}
	for i := range features {
		if n, ok := byTitle[features[i].Title]; ok {
			features[i].GitHubIssueID = fmt.Sprintf("%d", n)
		}
	}
	path := filepath.Join(repoRoot, StateFilePath)
	state := stateFile{Features: features}
	data, err := yaml.Marshal(&state)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

func readStateFile(path string, out *stateFile) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return yaml.Unmarshal(data, out)
}
