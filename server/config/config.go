package config

import (
	"os"

	"github.com/goccy/go-yaml"
)

type Config struct {
	LogLevel string `yaml:"log_level"`
	Database string `yaml:"database"`
	Listen   string `yaml:"listen"`

	Groups []Group `yaml:"groups"`
}

type Group struct {
	GroupName    string   `yaml:"group_namename"`
	DeviceName   []string `yaml:"device_name"`
	StatusReport bool     `yaml:"status_report"`
	FIL          []FIL    `yaml:"fil"`
}

type FIL struct {
	Filename    string `yaml:"filename"`
	PackageName string `yaml:"package_name"`
	UpdateType  string `yaml:"update_type"`
}

func LoadConfig(filePath string) (*Config, error) {
	config := &Config{}
	yamlFile, err := os.ReadFile(filePath)
	if err != nil {
		return nil, err
	}

	err = yaml.Unmarshal(yamlFile, config)
	if err != nil {
		return nil, err
	}

	return config, nil
}
