package sqlite

import (
	"fmt"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func Open(path string) (*gorm.DB, error) {
	dsn := fmt.Sprintf(
		"file:%s?_foreign_keys=1&_busy_timeout=300000&_journal_mode=WAL",
		path,
	)

	db, err := gorm.Open(
		sqlite.Open(dsn),
		&gorm.Config{},
	)
	if err != nil {
		return nil, err
	}

	if err := db.AutoMigrate(
		&Event{},
		&Player{},
		&IPBlackList{},
		&FilterList{},
	); err != nil {
		return nil, err
	}

	return db, nil
}
