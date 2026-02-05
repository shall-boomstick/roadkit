package models

// Config is the sync configuration (Sync configuration from data-model).
// Stored in .roadkit.yaml or .specify/roadkit.yaml.
type Config struct {
	Repo                   string  `yaml:"repo" json:"repo"`
	PullSource             string  `yaml:"pull_source" json:"pull_source"` // label | project | both
	PullLabel              string  `yaml:"pull_label,omitempty" json:"pull_label,omitempty"`
	PullProject            string  `yaml:"pull_project,omitempty" json:"pull_project,omitempty"`
	RoadmapPublishTarget   string  `yaml:"roadmap_publish_target" json:"roadmap_publish_target"` // wiki | pages | file
	RoadmapFilePath        string  `yaml:"roadmap_file_path,omitempty" json:"roadmap_file_path,omitempty"`
	RoadmapStyle           string  `yaml:"roadmap_style,omitempty" json:"roadmap_style,omitempty"` // timeline | board
	DaemonIntervalSec      int     `yaml:"daemon_interval_sec,omitempty" json:"daemon_interval_sec,omitempty"`
	RateLimitMaxRetries    int     `yaml:"rate_limit_max_retries,omitempty" json:"rate_limit_max_retries,omitempty"`
	Features               []Feature `yaml:"features,omitempty" json:"features,omitempty"`
}

// DefaultRateLimitMaxRetries is used when config does not set rate_limit_max_retries (FR-011).
const DefaultRateLimitMaxRetries = 5
