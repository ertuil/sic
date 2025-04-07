package config

import (
	"os"

	"github.com/goccy/go-yaml"
)

type Config struct {
	Database  string           `yaml:"database"`
	Listen    string           `yaml:"listen"`
	Groups    map[string]Group `yaml:"groups"`
	MISS_MIN  int              `yaml:"miss_min"`
	ERROR_MIN int              `yaml:"error_min"`
}

type Group struct {
	GroupName  string   `yaml:"group_namename"`
	DeviceName []string `yaml:"device_name"`
	Brief      bool     `yaml:"brief"`
	FIL        []FIL    `yaml:"fil"`
}

type FIL struct {
	Filename    string `yaml:"filename"`
	PackageName string `yaml:"package_name"`
	UpdateType  string `yaml:"update_type"`
}

var Conf *Config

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
	Conf = config
	return config, nil
}
