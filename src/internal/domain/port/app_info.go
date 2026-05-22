package port

type AppInfoStore interface {
	Set(key string, value string)
	Get(key string) (string, bool)
	GetAll() map[string]string
}
