package port

import appinfo "github.com/lazutotchkin/CocobriMVNOProxy/internal/domain/appinfo"

type AppInfoStore interface {
	Set(key appinfo.Key, value string)
	Get(key appinfo.Key) (string, bool)
	GetAll() map[string]string
}
