package config

import "fmt"

type MailConfig struct {
	Enabled   bool                `json:"enabled" yaml:"enabled"`
	Host      string              `json:"host" yaml:"host"`
	Port      int                 `json:"port" yaml:"port"`
	Username  string              `json:"username" yaml:"username"`
	Password  string              `json:"password" yaml:"password"`
	From      MailConfigFrom      `json:"from" yaml:"from"`
	To        MailConfigTo        `json:"to" yaml:"to"`
	Exception MailConfigException `json:"exception" yaml:"exception"`
}

type MailConfigFrom struct {
	Address string `json:"address" yaml:"address"`
	Name    string `json:"name" yaml:"name"`
}

type MailConfigTo struct {
	Address string `json:"address" yaml:"address"`
	Name    string `json:"name" yaml:"name"`
}

type MailConfigException struct {
	Enabled bool       `json:"enabled" yaml:"enabled"`
	From    string     `json:"from" yaml:"from"`
	To      StringList `json:"to" yaml:"to"`
	Subject string     `json:"subject" yaml:"subject"`
}

func (m *MailConfig) Validate() error {
	if m.Enabled {
		if m.Host == "" {
			return fmt.Errorf("mail.host cannot be empty")
		}
		if m.Port <= 0 || m.Port > 65535 {
			return fmt.Errorf("invalid mail.port: %d", m.Port)
		}
	}
	return nil
}
