package sqlite

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Event struct {
	ID        string    `gorm:"primaryKey"`
	Timestamp time.Time `gorm:"not null;index"`
	Type      string    `gorm:"index"`
	Player    string    `gorm:"index"`
	PlayerID  string
	SteamID   string
	Team      string
	Target    string `gorm:"index"`
	Weapon    string
	Message   string
	Raw       string
	ServerIP  string    `gorm:"index"`
	SourceIP  string    `gorm:"index"`
	TTL       time.Time `gorm:"not null;index"`
	CreatedAt time.Time `gorm:"index"`
}

func (e *Event) BeforeCreate(tx *gorm.DB) (err error) {
	e.ID = uuid.NewString()
	return
}

type Player struct {
	ID          string    `gorm:"primaryKey"`
	Name        string    `gorm:"uniqueIndex;not null;index"`
	Frags       int       `gorm:"index"`
	Deaths      int       `gorm:"index"`
	LastVisited time.Time `gorm:"index"`
	Track       bool      `gorm:"default:false;index"`
	AutoKick    bool      `gorm:"default:false;index"`
	CreatedAt   time.Time `gorm:"autoCreateTime"`
	UpdatedAt   time.Time `gorm:"autoUpdateTime"`
}

type FilterList struct {
	ID        string    `gorm:"primaryKey"`
	Pattern   string    `gorm:"column:pattern;not null"`
	Type      string    `gorm:"column:type;not null"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (FilterList) TableName() string {
	return "filter_list"
}

func (fl *FilterList) BeforeCreate(tx *gorm.DB) (err error) {
	fl.ID = uuid.NewString()
	return
}

type IPBlackList struct {
	ID        string    `gorm:"primaryKey"`
	IP        string    `gorm:"uniqueIndex;not null"`
	AddedAt   time.Time `gorm:"not null"`
	ExpiresAt *time.Time
}

func (IPBlackList) TableName() string {
	return "ip_black_list"
}

func (ip *IPBlackList) BeforeCreate(tx *gorm.DB) (err error) {
	ip.ID = uuid.NewString()
	if ip.AddedAt.IsZero() {
		ip.AddedAt = time.Now()
	}
	return
}
