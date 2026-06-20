package player

import "time"

type PublicPlayerDTO struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
	Frags  int    `json:"frags"`
	Deaths int    `json:"deaths"`
	KD     string `json:"kd"`
}

type PlayerDTO struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Frags       int       `json:"frags"`
	Deaths      int       `json:"deaths"`
	LastVisited time.Time `json:"last_visited"`
	Track       bool      `json:"track"`
	AutoKick    bool      `json:"auto_kick"`
}

type RconPlayer struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	IP     string `json:"ip_addr"`
	Frags  int    `json:"frags"`
	Deaths int    `json:"deaths"`
}
