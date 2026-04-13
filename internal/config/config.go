package config

import (
	"os"

	"github.com/spf13/viper"
)

type Config struct {
	DBPath    string   `mapstructure:"db_path"`
	Ignore    []string `mapstructure:"ignore"`
	Languages []string `mapstructure:"languages"`
}

const defaultConfig = `db_path: .codegraph/graph.db

ignore:
  - .git
  - .codegraph
  - node_modules
  - dist
  - build

languages:
  - go
  - python
  - javascript
  - typescript
  - java
`

func CreateDefault() error {
	if err := os.MkdirAll(".codegraph", 0755); err != nil {
		return err
	}

	if _, err := os.Stat(".codegraph.yaml"); err == nil {
		return nil
	}

	return os.WriteFile(".codegraph.yaml", []byte(defaultConfig), 0644)
}

func Load() (*Config, error) {
	viper.SetConfigName(".codegraph")
	viper.SetConfigType("yaml")
	viper.AddConfigPath(".")

	if err := viper.ReadInConfig(); err != nil {
		return nil, err
	}

	var cfg Config
	if err := viper.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
