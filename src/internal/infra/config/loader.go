package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type LoadInfo struct {
	ConfigPath string
}

func LoadFromDir(overrideDir string) (*Config, *LoadInfo, error) {
	if overrideDir == "" {
		return nil, nil, fmt.Errorf("resources/config not found; create resources/config/general.yaml")
	}

	// Primary config path required by architecture spec.
	overridePath := filepath.Join(overrideDir, "general.yaml")
	data, err := os.ReadFile(overridePath)
	if err != nil {
		// Backward-compatible fallbacks for legacy configs.
		for _, name := range []string{"general.yml", "default.conf", "default.yml", "default.yaml"} {
			path := filepath.Join(overrideDir, name)
			if b, readErr := os.ReadFile(path); readErr == nil {
				overridePath = path
				data = b
				err = nil
				break
			}
		}
	}
	if err != nil {
		return nil, nil, err
	}

	cfg, err := loadFromBytes(data)
	if err != nil {
		return nil, nil, err
	}
	return cfg, &LoadInfo{ConfigPath: overridePath}, nil
}

func (s *StringList) UnmarshalJSON(b []byte) error {
	if len(b) == 0 || string(b) == "null" {
		*s = nil
		return nil
	}
	if len(b) > 0 && b[0] == '"' {
		var v string
		if err := json.Unmarshal(b, &v); err != nil {
			return err
		}
		v = strings.TrimSpace(v)
		if v == "" {
			*s = nil
			return nil
		}
		*s = []string{v}
		return nil
	}
	var arr []string
	if err := json.Unmarshal(b, &arr); err != nil {
		return err
	}
	out := make([]string, 0, len(arr))
	for _, v := range arr {
		v = strings.TrimSpace(v)
		if v != "" {
			out = append(out, v)
		}
	}
	*s = out
	return nil
}

func (s *StringList) UnmarshalYAML(value *yaml.Node) error {
	switch value.Kind {
	case yaml.ScalarNode:
		v := strings.TrimSpace(value.Value)
		if v == "" {
			*s = nil
			return nil
		}
		*s = []string{v}
		return nil
	case yaml.SequenceNode:
		out := make([]string, 0, len(value.Content))
		for _, item := range value.Content {
			v := strings.TrimSpace(item.Value)
			if v != "" {
				out = append(out, v)
			}
		}
		*s = out
		return nil
	default:
		*s = nil
		return nil
	}
}

func Format(cfg *Config) string {
	if cfg == nil {
		return ""
	}
	out, err := yaml.Marshal(cfg)
	if err != nil {
		return ""
	}
	return string(out)
}

func loadFromBytes(data []byte) (*Config, error) {
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	applyDefaults(&cfg)
	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	if cfg.SIP.BindHost == "" {
		cfg.SIP.BindHost = DefaultBindHost
	}
	if cfg.SIP.BindPort == 0 {
		cfg.SIP.BindPort = DefaultBindPort
	}

	if cfg.Logging.LogLevel == "" {
		cfg.Logging.LogLevel = DefaultLogLevel
	}
	if cfg.Logging.LogRetentionDays == 0 {
		cfg.Logging.LogRetentionDays = DefaultLogRetentionDays
	}

	if cfg.SIP.OptionsEnabled == nil {
		val := true
		cfg.SIP.OptionsEnabled = &val
	}

	if cfg.Mail.Host == "" && cfg.Mail.Port == 0 {
		cfg.Mail.Enabled = false
	}

	if cfg.Web.BindHost == "" {
		cfg.Web.BindHost = DefaultWebBindHost
	}
	if cfg.Web.BindPort == 0 {
		cfg.Web.BindPort = DefaultWebBindPort
	}

}
