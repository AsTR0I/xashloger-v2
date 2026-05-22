package state

import "github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/port"

type AppState struct {
	Counters port.CounterStore
	AppInfo  port.AppInfoStore
}
