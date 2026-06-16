package state

import "github.com/AsTR0I/xashloger-v2/internal/domain/port"

// AppState is a lightweight container for application use-cases.
// Transport layers depend on it to access business capabilities.
type AppState struct {
	AppInfo  port.AppInfoService
	Counters port.CounterService
}
