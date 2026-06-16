package config

import (
	"fmt"
	"net"
	"strings"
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

func validateHeaderMap(name string, headers map[string]string) error {
	for k, v := range headers {
		key := strings.TrimSpace(k)
		if key == "" {
			return fmt.Errorf("invalid header name in %s: %q", name, k)
		}
		if strings.ContainsAny(key, "\r\n") {
			return fmt.Errorf("invalid header name in %s (contains newline): %q", name, k)
		}
		if strings.ContainsAny(v, "\r\n") {
			return fmt.Errorf("invalid header value for %s[%q] (contains newline)", name, k)
		}
	}
	return nil
}
