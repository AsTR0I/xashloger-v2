package config

import "fmt"

type WebConfig struct {
	Enabled     bool     `json:"enabled" yaml:"enabled"`
	BindHost    string   `json:"bind_host" yaml:"bind_host"`
	BindPort    int      `json:"bind_port" yaml:"bind_port"`
	AllowedIPv4 []string `json:"allowed_ipv4" yaml:"allowed_ipv4"`
}

func (w *WebConfig) Validate() error {
	if w.Enabled {
		if err := validateIPv4List("web.allowed_ipv4", w.AllowedIPv4); err != nil {
			return err
		}
		if w.BindPort <= 0 || w.BindPort > 65535 {
			return fmt.Errorf("invalid web.bind_port: %d", w.BindPort)
		}
		if w.BindHost == "" {
			return fmt.Errorf("web.bind_host cannot be empty")
		}
	}
	return nil
}
