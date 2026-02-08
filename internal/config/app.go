package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type AppConfig struct {
	Name    string        `yaml:"name"`
	Build   BuildConfig   `yaml:"build"`
	Runtime RuntimeConfig `yaml:"runtime"`
	Deploy  DeployConfig  `yaml:"deploy"`
	Shared  []string      `yaml:"shared"`
}

func LoadAppConfig(path string) (*AppConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	cfg := &AppConfig{}
	err = yaml.Unmarshal(data, cfg)
	if err != nil {
		return nil, err
	}

	return cfg, nil
}

// ExtractPath describes a path to extract from the container
type ExtractPath struct {
	Source string `yaml:"source"`         // Path in container
	Dest   string `yaml:"dest,omitempty"` // Path in artifact/ (default: basename of source)
	Mode   string `yaml:"mode,omitempty"` // File permissions (e.g., "0755")
}

type BuildConfig struct {
	Driver     string            `yaml:"driver"`
	Dockerfile string            `yaml:"dockerfile"`
	Target     string            `yaml:"target,omitempty"` // Docker build target stage
	Script     string            `yaml:"script,omitempty"` // For script driver (v0.2)
	Extract    []ExtractPath     `yaml:"extract"`          // Paths to extract via docker cp
	Timeout    string            `yaml:"timeout,omitempty"`
	BuildArgs  map[string]string `yaml:"build_args,omitempty"`
}

type RuntimeConfig struct {
	Entrypoint   string            `yaml:"entrypoint"`
	Args         []string          `yaml:"args"`
	WorkingDir   string            `yaml:"working_dir"`
	Env          map[string]string `yaml:"env"`
	EnvFile      string            `yaml:"env_file"`
	User         string            `yaml:"user"`
	Group        string            `yaml:"group"`
	Capabilities []string          `yaml:"capabilities"`
}

type DeployConfig struct {
	Verify       VerifyConfig `yaml:"verify"`
	KeepReleases int          `yaml:"keep_releases"`
}

type VerifyConfig struct {
	Type    string `yaml:"type"`
	Timeout string `yaml:"timeout"`
}
