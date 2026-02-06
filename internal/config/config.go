package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Config struct {
	Port                int      `yaml:"port"`
	Backends            []string `yaml:"backends"`
	HealthCheckPath     string   `yaml:"health_check_path"`
	HealthCheckInterval int      `yaml:"health_check_interval_seconds"`
}

func Load(path string) (*Config, error) {
	f, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config
	err = yaml.Unmarshal(f, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}
