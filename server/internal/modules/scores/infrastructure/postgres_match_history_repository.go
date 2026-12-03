package infrastructure

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/scores/domain"
	"github.com/toby-minigames/server/internal/shared/database"
	"gorm.io/gorm"
)

// PostgresMatchHistoryRepository implementa domain.MatchHistoryRepository utilizando GORM y PostgreSQL.
type PostgresMatchHistoryRepository struct {
	db *gorm.DB
}

// NewPostgresMatchHistoryRepository crea una nueva instancia del repositorio de historial de partidas.
func NewPostgresMatchHistoryRepository(db *gorm.DB) *PostgresMatchHistoryRepository {
	return &PostgresMatchHistoryRepository{db: db}
}

// Create inserta un nuevo registro de partida en match_history.
func (r *PostgresMatchHistoryRepository) Create(ctx context.Context, match *domain.MatchHistory) error {
	model := FromDomainMatchHistory(match)
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return fmt.Errorf("failed to create match history: %w", err)
	}
	return nil
}

// ListByPlayer consulta el historial de partidas de un jugador con filtros opcionales por juego y modo.
func (r *PostgresMatchHistoryRepository) ListByPlayer(ctx context.Context, playerID uuid.UUID, filter domain.MatchFilter) ([]*domain.MatchHistory, error) {
	limit := filter.Limit
	if limit <= 0 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	offset := filter.Offset
	if offset < 0 {
		offset = 0
	}

	query := r.db.WithContext(ctx).
		Model(&MatchHistoryModel{}).
		Where("match_history.player_id = ?", playerID)

	if filter.GameSlug != "" {
		query = query.Joins("JOIN games g ON g.game_id = match_history.game_id").
			Where("g.name_slug = ?", filter.GameSlug)
	}
	if filter.GameMode != "" {
		query = query.Where("match_history.game_mode = ?", filter.GameMode)
	}

	var models []MatchHistoryModel
	if err := query.Order("match_history.played_at DESC").Limit(limit).Offset(offset).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("failed to list match history: %w", err)
	}

	matches := make([]*domain.MatchHistory, len(models))
	for i := range models {
		matches[i] = models[i].ToDomain()
	}
	return matches, nil
}

// RecordMatchTransaction ejecuta en una sola transaccion la insercion de partida, upsert de subperfil y suma de recompensas.
func (r *PostgresMatchHistoryRepository) RecordMatchTransaction(
	ctx context.Context,
	match *domain.MatchHistory,
	gameData map[string]any,
) (*domain.RecordedMatchResult, error) {
	jsonData, err := database.MapToJSONB(gameData)
	if err != nil {
		return nil, fmt.Errorf("failed to serialize game_data: %w", err)
	}
	hasGameData := len(gameData) > 0

	var result domain.RecordedMatchResult
	result.MatchID = match.ID
	result.ScoreObtained = match.ScoreObtained
	result.XPEarned = match.XPEarned
	result.TobycoinsEarned = match.TobycoinsEarned

	err = r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if match.ClientMatchID != nil && *match.ClientMatchID != "" {
			var insertedID *uuid.UUID
			res := tx.Raw(`
				INSERT INTO match_history (match_id, player_id, game_id, game_mode, score_obtained, xp_earned, tobycoins_earned, client_match_id, played_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
				ON CONFLICT (player_id, client_match_id) WHERE client_match_id IS NOT NULL DO NOTHING
				RETURNING match_id
			`, match.ID, match.PlayerID, match.GameID, match.GameMode, match.ScoreObtained, match.XPEarned, match.TobycoinsEarned, *match.ClientMatchID, match.PlayedAt).Scan(&insertedID)
			if res.Error != nil {
				return fmt.Errorf("failed to insert match history: %w", res.Error)
			}
			if res.RowsAffected == 0 || insertedID == nil {
				return r.loadExistingIdempotentResult(tx, match.PlayerID, match.GameID, *match.ClientMatchID, &result)
			}
		} else {
			if err := tx.Create(FromDomainMatchHistory(match)).Error; err != nil {
				return fmt.Errorf("failed to insert match history: %w", err)
			}
		}

		var profileStats struct {
			HighestScore  int
			MatchesPlayed int
		}
		err := tx.Raw(`
			INSERT INTO game_profiles (profile_id, player_id, game_id, highest_score, matches_played, game_data, updated_at)
			VALUES (?, ?, ?, ?, 1, ?::jsonb, NOW())
			ON CONFLICT (player_id, game_id) DO UPDATE SET
				matches_played = game_profiles.matches_played + 1,
				highest_score = GREATEST(game_profiles.highest_score, EXCLUDED.highest_score),
				game_data = CASE
					WHEN ?::boolean THEN game_profiles.game_data || EXCLUDED.game_data
					ELSE game_profiles.game_data
				END,
				updated_at = NOW()
			RETURNING highest_score, matches_played
		`, uuid.New(), match.PlayerID, match.GameID, match.ScoreObtained, string(jsonData), hasGameData).Scan(&profileStats).Error
		if err != nil {
			return fmt.Errorf("failed to upsert game profile: %w", err)
		}

		var playerStats struct {
			Exp      int
			Tobycoin int
		}
		res := tx.Raw(`
			UPDATE players
			SET exp = exp + ?, tobycoin = tobycoin + ?
			WHERE player_id = ?
			RETURNING exp, tobycoin
		`, match.XPEarned, match.TobycoinsEarned, match.PlayerID).Scan(&playerStats)
		if res.Error != nil {
			return fmt.Errorf("failed to update player rewards: %w", res.Error)
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("player not found during reward update")
		}

		result.HighestScore = profileStats.HighestScore
		result.MatchesPlayed = profileStats.MatchesPlayed
		result.TotalExp = playerStats.Exp
		result.TotalTobycoin = playerStats.Tobycoin
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (r *PostgresMatchHistoryRepository) loadExistingIdempotentResult(
	tx *gorm.DB,
	playerID uuid.UUID,
	gameID int,
	clientMatchID string,
	result *domain.RecordedMatchResult,
) error {
	var existing MatchHistoryModel
	if err := tx.Where("player_id = ? AND client_match_id = ?", playerID, clientMatchID).Take(&existing).Error; err != nil {
		return fmt.Errorf("failed to load existing match for idempotency: %w", err)
	}

	var profileStats struct {
		HighestScore  int
		MatchesPlayed int
	}
	if err := tx.Raw(`
		SELECT highest_score, matches_played
		FROM game_profiles
		WHERE player_id = ? AND game_id = ?
	`, playerID, gameID).Scan(&profileStats).Error; err != nil {
		return fmt.Errorf("failed to load game profile for idempotency: %w", err)
	}

	var playerStats struct {
		Exp      int
		Tobycoin int
	}
	if err := tx.Raw(`
		SELECT exp, tobycoin
		FROM players
		WHERE player_id = ?
	`, playerID).Scan(&playerStats).Error; err != nil {
		return fmt.Errorf("failed to load player stats for idempotency: %w", err)
	}

	result.MatchID = existing.MatchID
	result.ScoreObtained = existing.ScoreObtained
	result.XPEarned = existing.XPEarned
	result.TobycoinsEarned = existing.TobycoinsEarned
	result.HighestScore = profileStats.HighestScore
	result.MatchesPlayed = profileStats.MatchesPlayed
	result.TotalExp = playerStats.Exp
	result.TotalTobycoin = playerStats.Tobycoin
	result.IdempotentReplay = true
	return nil
}
