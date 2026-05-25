package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type Language struct {
	Name     string   `yaml:"name"`
	Image    string   `yaml:"image"`
	Filename string   `yaml:"filename"`
	Run      []string `yaml:"run"`
}

type Config struct {
	Languages map[string]Language `yaml:"languages"`
}

type LanguageRegistry map[string]Language

func LoadConfig(path string) (*Config, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg Config

	err = yaml.Unmarshal(data, &cfg)
	if err != nil {
		return nil, err
	}

	return &cfg, nil
}

func BuildRegistry(cfg *Config) LanguageRegistry {
	return cfg.Languages
}