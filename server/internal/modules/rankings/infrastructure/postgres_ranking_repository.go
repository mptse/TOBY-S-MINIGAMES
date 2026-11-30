package infrastructure

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/rankings/domain"
	"gorm.io/gorm"
)

type rankingRow struct {
	PlayerID    uuid.UUID
	Nickname    string
	DisplayName string
	AvatarPath  string
	Score       int
}

// PostgresRankingRepository implementa domain.RankingRepository sobre PostgreSQL con GORM.
type PostgresRankingRepository struct {
	db *gorm.DB
}

// NewPostgresRankingRepository crea una nueva instancia del repositorio de rankings.
func NewPostgresRankingRepository(db *gorm.DB) *PostgresRankingRepository {
	return &PostgresRankingRepository{db: db}
}

func periodCutoff(period domain.Period) time.Time {
	now := time.Now().UTC()
	if period == domain.PeriodDaily {
		return now.Add(-24 * time.Hour)
	}
	return now.Add(-7 * 24 * time.Hour)
}

func toRankingEntries(rows []rankingRow) []*domain.RankingEntry {
	entries := make([]*domain.RankingEntry, len(rows))
	for i, r := range rows {
		displayName := r.DisplayName
		if displayName == "" {
			displayName = r.Nickname
		}
		entries[i] = &domain.RankingEntry{
			Rank:        i + 1,
			PlayerID:    r.PlayerID,
			Nickname:    r.Nickname,
			DisplayName: displayName,
			AvatarPath:  r.AvatarPath,
			Score:       r.Score,
		}
	}
	return entries
}

// GetGlobal retorna el ranking global sumando los mejores puntajes por juego de cada jugador.
func (r *PostgresRankingRepository) GetGlobal(ctx context.Context, period domain.Period, limit int) ([]*domain.RankingEntry, error) {
	var rows []rankingRow
	var err error

	if period == domain.PeriodAll {
		err = r.db.WithContext(ctx).Raw(`
			SELECT p.player_id, p.nickname, p.display_name, p.avatar_path, COALESCE(SUM(gp.highest_score), 0) AS score
			FROM game_profiles gp
			JOIN players p ON p.player_id = gp.player_id
			GROUP BY p.player_id, p.nickname, p.display_name, p.avatar_path
			ORDER BY score DESC, p.nickname ASC
			LIMIT ?
		`, limit).Scan(&rows).Error
	} else {
		since := periodCutoff(period)
		err = r.db.WithContext(ctx).Raw(`
			SELECT p.player_id, p.nickname, p.display_name, p.avatar_path, SUM(best.max_score) AS score
			FROM (
				SELECT mh.player_id, mh.game_id, MAX(mh.score_obtained) AS max_score
				FROM match_history mh
				WHERE mh.played_at >= ?
				GROUP BY mh.player_id, mh.game_id
			) best
			JOIN players p ON p.player_id = best.player_id
			GROUP BY p.player_id, p.nickname, p.display_name, p.avatar_path
			ORDER BY score DESC, p.nickname ASC
			LIMIT ?
		`, since, limit).Scan(&rows).Error
	}

	if err != nil {
		return nil, fmt.Errorf("failed to query global rankings: %w", err)
	}

	return toRankingEntries(rows), nil
}

// GetByGame retorna el ranking de un minijuego especifico segun el periodo indicado.
func (r *PostgresRankingRepository) GetByGame(ctx context.Context, gameID int, period domain.Period, limit int) ([]*domain.RankingEntry, error) {
	var rows []rankingRow
	var err error

	if period == domain.PeriodAll {
		err = r.db.WithContext(ctx).Raw(`
			SELECT p.player_id, p.nickname, p.display_name, p.avatar_path, gp.highest_score AS score
			FROM game_profiles gp
			JOIN players p ON p.player_id = gp.player_id
			WHERE gp.game_id = ?
			ORDER BY gp.highest_score DESC, gp.updated_at ASC
			LIMIT ?
		`, gameID, limit).Scan(&rows).Error
	} else {
		since := periodCutoff(period)
		err = r.db.WithContext(ctx).Raw(`
			SELECT p.player_id, p.nickname, p.display_name, p.avatar_path, MAX(mh.score_obtained) AS score
			FROM match_history mh
			JOIN players p ON p.player_id = mh.player_id
			WHERE mh.game_id = ? AND mh.played_at >= ?
			GROUP BY p.player_id, p.nickname, p.display_name, p.avatar_path
			ORDER BY score DESC, p.nickname ASC
			LIMIT ?
		`, gameID, since, limit).Scan(&rows).Error
	}

	if err != nil {
		return nil, fmt.Errorf("failed to query game rankings: %w", err)
	}

	return toRankingEntries(rows), nil
}
