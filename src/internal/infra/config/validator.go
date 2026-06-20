package config

import (
	"fmt"
	"net"
)

func (c *Config) Validate() error {
	if err := c.Web.Validate(); err != nil {
		return fmt.Errorf("web config validation failed: %w", err)
	}
	if err := c.HldsLog.Validate(); err != nil {
		return fmt.Errorf("hlds config validation failed: %w", err)
	}
	if err := c.Logging.Validate(); err != nil {
		return fmt.Errorf("logging config validation failed: %w", err)
	}
	return nil
}

func validateIPv4List(name string, list []string) error {
	for _, ip := range list {
		parsed := net.ParseIP(ip)
		if parsed == nil || parsed.To4() == nil {
			return fmt.Errorf("invalid ipv4 in %s: %q", name, ip)
		}
	}
	return nil
}
