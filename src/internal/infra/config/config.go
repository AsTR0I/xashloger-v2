package config

type Config struct {
	HldsLog         HldsLogConfig           `yaml:"hldslog"`
	TrackingServers []TrackingServersConfig `yaml:"tracking-servers"`
	Web             WebConfig               `yaml:"web"`
	Mail            MailConfig              `json:"mail" yaml:"mail"`
	Logging         LoggingConfig           `yaml:"logging"`
	Database        DatabaseConfig          `yaml:"database"`
}

type StringList []string
