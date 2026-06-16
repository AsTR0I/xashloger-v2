package config

import "errors"

var (
	ErrConfigNotFound = errors.New("config not found in resources/config; create resources/config/general.yaml")
)

const (
	DefaultBindHost         = "0.0.0.0"
	DefaultBindPort         = 20016
	DefaultLogLevel         = "info"
	DefaultLogRetentionDays = 7
	DefaultCallTimeoutSec   = 30
	DefaultWebBindHost      = "0.0.0.0"
	DefaultWebBindPort      = 8080
	DefaultUserAgentName    = "CocobriMVNOProxy/"
)
