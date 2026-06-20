package port

import appinfo "github.com/AsTR0I/xashloger-v2/internal/domain/appinfo"

type AppInfoStore interface {
	Set(key appinfo.Key, value string)
	Get(key appinfo.Key) (string, bool)
	GetAll() map[string]string
}
