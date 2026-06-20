package trackingserver

type TrackingServerDTO struct {
	Name    string `json:"name"`
	Addr    string `json:"addr"`
	Port    int    `json:"port"`
	Enabled bool   `json:"enabled"`
}

type ServerSelectOption struct {
	Text  string `json:"text"`
	Value string `json:"value"`
}

type TrackingServer struct {
	ID       string
	Name     string
	Addr     string
	Port     int
	Password string
	Enabled  bool
}
