package sqlite

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/AsTR0I/xashloger-v2/internal/domain/event"
	"github.com/AsTR0I/xashloger-v2/internal/domain/player"
	"gorm.io/gorm"
)

type QueryRepository struct {
	db *gorm.DB
}

func NewQueryRepository(db *gorm.DB) *QueryRepository {
	return &QueryRepository{
		db: db,
	}
}

func (repo *QueryRepository) IsAutokickPlayer(
	ctx context.Context,
	name string,
) (bool, error) {

	var count int64

	err := repo.db.
		WithContext(ctx).
		Model(&Player{}).
		Where("name = ? AND auto_kick = ?", name, true).
		Count(&count).
		Error

	return count > 0, err
}

func (repo *QueryRepository) IsIPBlackListed(
	ctx context.Context,
	ip string,
) (bool, error) {

	var count int64

	err := repo.db.
		WithContext(ctx).
		Model(&IPBlackList{}).
		Where("ip = ?", ip).
		Count(&count).
		Error

	return count > 0, err
}

func (repo *QueryRepository) IsFiltered(
	ctx context.Context,
	filterType string,
	value string,
) (bool, error) {

	if value == "" {
		return false, nil
	}

	var count int64

	err := repo.db.
		WithContext(ctx).
		Model(&FilterList{}).
		Where(
			"type = ? AND LOWER(?) LIKE '%' || LOWER(pattern) || '%'",
			filterType,
			value,
		).
		Count(&count).
		Error

	return count > 0, err
}

func (repo *QueryRepository) ListPlayers(
	ctx context.Context,
	limit int,
	offset int,
	searchFilter string,
	period string,
) ([]player.PublicPlayerDTO, int64, error) {

	type rankedPlayer struct {
		ID     string
		Name   string
		Frags  int
		Deaths int
		Rank   int
	}

	baseQuery := repo.db.WithContext(ctx).Model(&Player{})

	if period != "" {
		now := time.Now()
		loc := now.Location()

		switch period {
		case "today":
			startOfDay := time.Date(
				now.Year(),
				now.Month(),
				now.Day(),
				0, 0, 0, 0,
				loc,
			)

			baseQuery = baseQuery.Where(
				"created_at >= ?",
				startOfDay,
			)

		case "yesterday":
			startOfYesterday := time.Date(
				now.Year(),
				now.Month(),
				now.Day()-1,
				0, 0, 0, 0,
				loc,
			)

			endOfYesterday := time.Date(
				now.Year(),
				now.Month(),
				now.Day()-1,
				23, 59, 59, 999999999,
				loc,
			)

			baseQuery = baseQuery.Where(
				"created_at >= ? AND created_at <= ?",
				startOfYesterday,
				endOfYesterday,
			)

		case "week":
			baseQuery = baseQuery.Where(
				"created_at >= ?",
				now.AddDate(0, 0, -7),
			)
		}
	}

	ranked := baseQuery.Select(`
		id,
		name,
		frags,
		deaths,
		ROW_NUMBER() OVER (
			ORDER BY frags DESC, deaths ASC
		) AS rank
	`)

	query := repo.db.Table("(?) AS ranked", ranked)

	if searchFilter != "" {
		query = query.Where(
			"LOWER(name) LIKE ?",
			"%"+strings.ToLower(searchFilter)+"%",
		)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var players []rankedPlayer

	if err := query.
		Limit(limit).
		Offset(offset).
		Scan(&players).
		Error; err != nil {
		return nil, 0, err
	}

	result := make([]player.PublicPlayerDTO, 0, len(players))

	for _, p := range players {
		kd := 0.0

		if p.Deaths > 0 {
			kd = float64(p.Frags) / float64(p.Deaths)
		} else {
			kd = float64(p.Frags)
		}

		result = append(result, player.PublicPlayerDTO{
			Number: p.Rank,
			Name:   p.Name,
			Frags:  p.Frags,
			Deaths: p.Deaths,
			KD:     fmt.Sprintf("%.2f", kd),
		})
	}

	return result, total, nil
}

func (repo *QueryRepository) GetPlayer(
	ctx context.Context,
	name string,
) (*player.PlayerDTO, error) {

	var row Player

	err := repo.db.
		WithContext(ctx).
		Where("name = ?", name).
		First(&row).
		Error

	if err != nil {
		return nil, err
	}

	return &player.PlayerDTO{
		Name:        row.Name,
		Frags:       row.Frags,
		Deaths:      row.Deaths,
		LastVisited: row.LastVisited,
		Track:       row.Track,
		AutoKick:    row.AutoKick,
	}, nil
}

func (repo *QueryRepository) ListEvents(
	ctx context.Context,
	limit int,
	offset int,
	searchFilter string,
	serverFilter string,
	typeFilter string,
) ([]event.PublicEventDTO, int64, error) {
	log.Printf("DEBUG: typeFilter=%q, serverFilter=%q, searchFilter=%q", typeFilter, serverFilter, searchFilter)
	type EventWithNumber struct {
		ID        string    `gorm:"column:id"`
		Number    int64     `gorm:"column:number"`
		Timestamp time.Time `gorm:"column:timestamp"`
		Type      string    `gorm:"column:type"`
		Player    string    `gorm:"column:player"`
		PlayerID  string    `gorm:"column:player_id"`
		SteamID   string    `gorm:"column:steam_id"`
		Team      string    `gorm:"column:team"`
		Target    string    `gorm:"column:target"`
		Weapon    string    `gorm:"column:weapon"`
		Message   string    `gorm:"column:message"`
		ServerIP  string    `gorm:"column:server_ip"`
		SourceIP  string    `gorm:"column:source_ip"`
		TTL       time.Time `gorm:"column:ttl"`
	}

	baseQuery := repo.db.Debug().Model(&Event{})

	if typeFilter != "" {
		baseQuery = baseQuery.Where("type = ?", typeFilter)
	}

	if serverFilter != "" {
		baseQuery = baseQuery.Where("server_ip = ?", strings.ToLower(strings.TrimSpace(serverFilter)))
	}

	if searchFilter != "" {
		like := "%" + searchFilter + "%"
		baseQuery = baseQuery.Where(
			"LOWER(player) LIKE LOWER(?) OR LOWER(target) LIKE LOWER(?) OR LOWER(message) LIKE LOWER(?) OR source_ip LIKE ?",
			like, like, like, like,
		)
	}

	var total int64
	if err := baseQuery.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	subQuery := baseQuery.Select(`
		id,
		timestamp,
		type,
		player,
		player_id,
		steam_id,
		team,
		target,
		weapon,
		message,
		server_ip,
		source_ip,
		ttl,
		ROW_NUMBER() OVER (ORDER BY timestamp DESC) as number
	`)

	var events []EventWithNumber
	if err := repo.db.
		Table("(?) as t", subQuery).
		Where("number > ? AND number <= ?", offset, offset+limit).
		Find(&events).
		Error; err != nil {
		return nil, 0, err
	}

	result := make([]event.PublicEventDTO, 0, len(events))
	for _, e := range events {
		result = append(result, event.PublicEventDTO{
			ID:        strconv.FormatInt(e.Number, 10),
			Timestamp: e.Timestamp,
			Type:      e.Type,
			Player:    e.Player,
			PlayerID:  e.PlayerID,
			SteamID:   e.SteamID,
			Team:      e.Team,
			Target:    e.Target,
			Weapon:    e.Weapon,
			Message:   e.Message,
			ServerIP:  e.ServerIP,
			SourceIP:  e.SourceIP,
			TTL:       e.TTL,
		})
	}

	return result, total, nil
}
func (r *QueryRepository) DeleteOlderThan(
	ctx context.Context,
	before time.Time,
) (int64, error) {

	result := r.db.
		WithContext(ctx).
		Exec(
			"DELETE FROM events WHERE created_at < ?",
			before,
		)

	if result.Error != nil {
		return 0, result.Error
	}

	return result.RowsAffected, nil
}
