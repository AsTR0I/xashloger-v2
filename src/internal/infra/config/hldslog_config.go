package config

import "fmt"

type HldsLogConfig struct {
	BindHost    string   `json:"bind_host" yaml:"bind_host"`
	BindPort    int      `json:"bind_port" yaml:"bind_port"`
	AllowedIPv4 []string `json:"allowed_ipv4" yaml:"allowed_ipv4"`
}

func (s *HldsLogConfig) Validate() error {
	if err := validateIPv4List("sip.allowed_ipv4", s.AllowedIPv4); err != nil {
		return err
	}

	if s.BindPort <= 0 || s.BindPort > 65535 {
		return fmt.Errorf("invalid sip.bind_port: %d", s.BindPort)
	}
	if s.BindHost == "" {
		return fmt.Errorf("sip.bind_host cannot be empty")
	}
	return nil
}
