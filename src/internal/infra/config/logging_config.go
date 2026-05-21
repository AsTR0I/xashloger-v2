package config

import "fmt"

type LoggingConfig struct {
	LogLevel         string `json:"log_level" yaml:"log_level"`
	LogRetentionDays int    `json:"log_retention_days" yaml:"log_retention_days"`
}

func (l *LoggingConfig) Validate() error {
	if l.LogLevel == "" {
		l.LogLevel = "info"
	}
	if l.LogRetentionDays <= 0 {
		return fmt.Errorf("logging.log_retention_days must be > 0")
	}
	return nil
}
