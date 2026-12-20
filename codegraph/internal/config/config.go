package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Dir is the single hidden directory for all CodeGraph state.
const Dir = ".codegraph"

// Paths within Dir
const (
	ConfigFile = "config.yaml"
	StateFile  = "state.yaml"
	LogFile    = "codegraph.log"
	DBFile     = "graph.db"
)

// LegacyConfigFile is the old root-level config location (pre-v0.1.0).
const LegacyConfigFile = ".codegraph.yaml"

type Config struct {
	DBPath     string          `mapstructure:"db_path"`
	Ignore     []string        `mapstructure:"ignore"`
	Languages  []string        `mapstructure:"languages"`
	Security   SecurityConfig  `mapstructure:"security"`
	Embeddings EmbeddingConfig `mapstructure:"embeddings"`
}

type EmbeddingConfig struct {
	Provider  string `mapstructure:"provider"`
	Model     string `mapstructure:"model"`
	BaseURL   string `mapstructure:"base_url"`
	BatchSize int    `mapstructure:"batch_size"`
}

type SecurityConfig struct {
	SensitivePatterns []string `mapstructure:"sensitive_patterns"`
	AuthPatterns      []string `mapstructure:"auth_patterns"`
}

const defaultConfig = `db_path: .codegraph/graph.db

ignore:
  - .git
  - .codegraph
  - node_modules
  - dist
  - build

# Languages to index. Empty ([]) means all supported languages.
languages: []

security:
  sensitive_patterns:
    - db
    - password
    - secret
    - token
    - sensitive
    - private_key
  auth_patterns:
    - auth
    - login
    - session
    - validate
    - permission

embeddings:
  provider: ollama
  model: nomic-embed-text
  base_url: http://localhost:11434
  batch_size: 20
`

// ConfigPath returns the canonical path to the config file.
func ConfigPath() string {
	return filepath.Join(Dir, ConfigFile)
}

// StatePath returns the canonical path to the state file.
func StatePath() string {
	return filepath.Join(Dir, StateFile)
}

// LogPath returns the canonical path to the log file.
func LogPath() string {
	return filepath.Join(Dir, LogFile)
}

// DBPath returns the canonical path to the graph database.
func DBPath() string {
	return filepath.Join(Dir, DBFile)
}

// CreateDefault creates the .codegraph/ directory and config.yaml inside it.
// If the config already exists it is a no-op for that file.
// Returns whether the config was newly created.
func CreateDefault() (created bool, err error) {
	if err = os.MkdirAll(Dir, 0755); err != nil {
		return false, err
	}

	cfgPath := ConfigPath()
	if _, err = os.Stat(cfgPath); err == nil {
		return false, nil // already exists
	}

	err = os.WriteFile(cfgPath, []byte(defaultConfig), 0644)
	return err == nil, err
}

// Load reads the config, preferring .codegraph/config.yaml.
// Falls back to the legacy .codegraph.yaml in the project root for backward compat.
func Load() (*Config, error) {
	v := viper.New()

	// Prefer new canonical location
	newPath := ConfigPath()
	if _, err := os.Stat(newPath); err == nil {
		v.SetConfigFile(newPath)
	} else if _, err := os.Stat(LegacyConfigFile); err == nil {
		// Fall back to legacy root-level config
		v.SetConfigFile(LegacyConfigFile)
	} else {
		// Neither exists — try viper discovery as last resort
		v.SetConfigName(".codegraph")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
	}

	if err := v.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

// MigrateLegacy moves .codegraph.yaml from root into .codegraph/config.yaml.
// Returns true if a migration was performed.
func MigrateLegacy() (bool, error) {
	if _, err := os.Stat(LegacyConfigFile); err != nil {
		return false, nil // nothing to migrate
	}
	if _, err := os.Stat(ConfigPath()); err == nil {
		return false, nil // new location already exists, skip
	}

	data, err := os.ReadFile(LegacyConfigFile)
	if err != nil {
		return false, err
	}

	if err := os.MkdirAll(Dir, 0755); err != nil {
		return false, err
	}

	if err := os.WriteFile(ConfigPath(), data, 0644); err != nil {
		return false, err
	}

	// Remove the old file after successful migration
	_ = os.Remove(LegacyConfigFile)
	return true, nil
}
