package config

type DaemonConfig struct {
	Listen    string `yaml:"listen"`
	AppsDir   string `yaml:"apps_dir"`
	DataDir   string `yaml:"data_dir"`
	LogLevel  string `yaml:"log_level"`
	LogFormat string `yaml:"log_format"`
}
