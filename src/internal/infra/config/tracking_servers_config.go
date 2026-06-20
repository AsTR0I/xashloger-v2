package config

import (
	"errors"
	"fmt"
)

type TrackingServersConfig struct {
	Name         string `yaml:"name"`
	Addr         string `yaml:"addr"`
	Port         int    `yaml:"port"`
	RconPassword string `yaml:"rcon-password"`
	Enabled      bool   `yaml:"enabled"`
}

func (ts *TrackingServersConfig) Validate() error {
	if ts.Name == "" {
		return errors.New("tracking server name is required")
	}
	if ts.Addr == "" {
		return errors.New("tracking server address is required")
	}
	if ts.Port < 1 || ts.Port > 65535 {
		return fmt.Errorf("tracking server port must be between 1 and 65535, got %d", ts.Port)
	}
	return nil
}
