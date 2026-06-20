package event

import "time"

type EventDTO struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Player    string    `json:"player"`
	PlayerID  string    `json:"player_id,omitempty"`
	SteamID   string    `json:"steam_id,omitempty"`
	Team      string    `json:"team,omitempty"`
	Target    string    `json:"target,omitempty"`
	Weapon    string    `json:"weapon,omitempty"`
	Message   string    `json:"message,omitempty"`
	Raw       string    `json:"raw,omitempty"`
	SourceIP  string    `json:"source_ip,omitempty"`
	TTL       time.Time `json:"ttl"`
	ServerIP  string    `json:"server_ip"`
	CreatedAt time.Time `json:"created_at,omitempty"`
}

type PublicEventDTO struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Player    string    `json:"player"`
	PlayerID  string    `json:"player_id,omitempty"`
	SteamID   string    `json:"steam_id,omitempty"`
	Team      string    `json:"team,omitempty"`
	Target    string    `json:"target,omitempty"`
	Weapon    string    `json:"weapon,omitempty"`
	Message   string    `json:"message,omitempty"`
	ServerIP  string    `json:"server_ip"`
	SourceIP  string    `json:"source_ip"`
	TTL       time.Time `json:"ttl"`
	CreatedAt time.Time `json:"created_at"`
}
