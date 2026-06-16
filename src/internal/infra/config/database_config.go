package config

type DatabaseConfig struct {
	Path     string `yaml:"path"`
	Dir      string `yaml:"dir"`
	Name     string `yaml:"name"`
	EventTTL int    `yaml:"event-ttl"`
}
