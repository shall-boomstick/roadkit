package lib

import (
	"os"
	"path/filepath"

	"roadkit/src/models"

	"gopkg.in/yaml.v3"
)

// WriteQueue writes the development queue (pulled features) so the team can use for planning (FR-002).
// Uses .roadkit.state.yaml to store features with github_issue_id; discovery merges with specs.
func WriteQueue(repoRoot string, features []models.Feature) error {
	path := filepath.Join(repoRoot, StateFilePath)
	state := stateFile{Features: features}
	data, err := yaml.Marshal(&state)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0600)
}

// ReadQueue reads the current queue from state file if present.
func ReadQueue(repoRoot string) ([]models.Feature, error) {
	path := filepath.Join(repoRoot, StateFilePath)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	var state stateFile
	if err := yaml.Unmarshal(data, &state); err != nil {
		return nil, err
	}
	return state.Features, nil
}
