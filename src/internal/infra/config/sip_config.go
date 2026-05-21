package config

import "fmt"

type SIPConfig struct {
	BindHost       string   `json:"bind_host" yaml:"bind_host"`
	BindPort       int      `json:"bind_port" yaml:"bind_port"`
	UserAgentName  string   `json:"user_agent_name" yaml:"user_agent"`
	AllowedIPv4    []string `json:"allowed_ipv4" yaml:"allowed_ipv4"`
	OptionsEnabled *bool    `json:"options_enabled" yaml:"options_enabled"`
}

func (s *SIPConfig) Validate() error {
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
