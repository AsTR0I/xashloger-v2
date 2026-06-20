package sqlite

import (
	"context"
	"time"

	"github.com/AsTR0I/xashloger-v2/internal/domain/hldslog"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LogStore struct {
	db  *gorm.DB
	ttl time.Duration
}

func NewLogStore(db *gorm.DB, ttlDays int) *LogStore {
	return &LogStore{
		db:  db,
		ttl: time.Duration(ttlDays) * 24 * time.Hour,
	}
}

func (s *LogStore) Save(
	ctx context.Context,
	log *hldslog.Log,
) error {

	model := Event{
		ID:        uuid.NewString(),
		Timestamp: log.Timestamp.UTC(),

		Type:     log.Type,
		Player:   log.Player,
		PlayerID: log.PlayerID,
		SteamID:  log.SteamID,
		Team:     log.Team,

		Target: log.Target,
		Weapon: log.Weapon,

		Message:   log.Message,
		Raw:       log.Raw,
		ServerIP:  log.ServerIP,
		SourceIP:  log.SourceIP,
		TTL:       time.Now().Add(s.ttl).UTC(),
		CreatedAt: time.Now().UTC(),
	}

	return s.db.
		WithContext(ctx).
		Create(&model).
		Error
}

func (s *LogStore) IsAutokickPlayer(ctx context.Context, name string) (bool, error) {

	var count int64

	err := s.db.WithContext(ctx).
		Model(&Player{}).
		Where("name = ? AND auto_kick = ?", name, true).
		Count(&count).Error

	return count > 0, err
}
