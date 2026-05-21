package config

type Config struct {
	SIP     SIPConfig     `yaml:"sip"`
	Web     WebConfig     `yaml:"web"`
	Mail    MailConfig    `json:"mail" yaml:"mail"`
	Logging LoggingConfig `yaml:"logging"`
}

type StringList []string
