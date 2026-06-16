package sqlite

import (
	"context"
	"time"

	"github.com/AsTR0I/xashloger-v2/internal/domain/hldslog"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type LogStore struct {
	db *gorm.DB
}

func NewLogStore(db *gorm.DB) *LogStore {
	return &LogStore{
		db: db,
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
		TTL:       time.Now().Add(time.Duration(48) * time.Hour).UTC(),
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
