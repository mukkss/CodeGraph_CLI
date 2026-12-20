package evalutil

import (
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type TestCommit struct {
	Sha          string `yaml:"sha"`
	Description  string `yaml:"description"`
	ChangedFiles int    `yaml:"changed_files"`
}

type SearchQuery struct {
	Query    string `yaml:"query"`
	Expected string `yaml:"expected"`
}

type RepoConfig struct {
	Name          string        `yaml:"name"`
	Url           string        `yaml:"url"`
	Commit        string        `yaml:"commit"`
	Language      string        `yaml:"language"`
	SizeCategory  string        `yaml:"size_category"`
	TestCommits   []TestCommit  `yaml:"test_commits"`
	EntryPoints   []string      `yaml:"entry_points"`
	SearchQueries []SearchQuery `yaml:"search_queries"`
}

// LoadConfig loads a single repository configuration from a YAML file.
func LoadConfig(path string) (*RepoConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config RepoConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// LoadAllConfigs loads all YAML configurations from the specified directory.
func LoadAllConfigs(configsDir string) ([]*RepoConfig, error) {
	files, err := os.ReadDir(configsDir)
	if err != nil {
		return nil, err
	}

	var configs []*RepoConfig
	for _, file := range files {
		if !file.IsDir() && (filepath.Ext(file.Name()) == ".yaml" || filepath.Ext(file.Name()) == ".yml") {
			config, err := LoadConfig(filepath.Join(configsDir, file.Name()))
			if err != nil {
				return nil, err
			}
			configs = append(configs, config)
		}
	}

	return configs, nil
}
