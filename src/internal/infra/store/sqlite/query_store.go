package sqlite

import (
	"context"
	"fmt"
	"strings"
	"time"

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
