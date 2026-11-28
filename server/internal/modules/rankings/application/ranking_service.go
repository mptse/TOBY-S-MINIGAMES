package application

import (
	"context"
	"errors"
	"strings"

	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	rankingsDomain "github.com/toby-minigames/server/internal/modules/rankings/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
)

const (
	defaultRankingLimit = 10
	maxRankingLimit     = 100
)

// RankingService orquesta la validacion y consulta de tablas de clasificacion.
type RankingService struct {
	rankingRepo rankingsDomain.RankingRepository
	gameRepo    gamesDomain.GameRepository
}

// NewRankingService crea una nueva instancia de RankingService.
func NewRankingService(rankingRepo rankingsDomain.RankingRepository, gameRepo gamesDomain.GameRepository) *RankingService {
	return &RankingService{
		rankingRepo: rankingRepo,
		gameRepo:    gameRepo,
	}
}

func normalizeLimit(limit int) int {
	if limit <= 0 {
		return defaultRankingLimit
	}
	if limit > maxRankingLimit {
		return maxRankingLimit
	}
	return limit
}

// GetGlobal retorna el ranking global para el periodo y limite solicitados.
func (s *RankingService) GetGlobal(ctx context.Context, rawPeriod string, limit int) (rankingsDomain.Period, []*rankingsDomain.RankingEntry, error) {
	period, err := rankingsDomain.ParsePeriod(rawPeriod)
	if err != nil {
		return "", nil, appErrors.Validation(err.Error(), nil)
	}

	entries, err := s.rankingRepo.GetGlobal(ctx, period, normalizeLimit(limit))
	if err != nil {
		return "", nil, appErrors.Internal("failed to fetch global rankings")
	}

	return period, entries, nil
}

// GetByGame retorna el ranking de un minijuego identificado por su slug.
func (s *RankingService) GetByGame(ctx context.Context, gameSlug, rawPeriod string, limit int) (rankingsDomain.Period, []*rankingsDomain.RankingEntry, error) {
	period, err := rankingsDomain.ParsePeriod(rawPeriod)
	if err != nil {
		return "", nil, appErrors.Validation(err.Error(), nil)
	}

	game, err := s.gameRepo.FindBySlug(ctx, strings.TrimSpace(gameSlug))
	if err != nil {
		if errors.Is(err, gamesDomain.ErrGameNotFound) {
			return "", nil, appErrors.NotFound("game not found")
		}
		return "", nil, appErrors.Internal("failed to resolve game")
	}

	entries, err := s.rankingRepo.GetByGame(ctx, game.ID, period, normalizeLimit(limit))
	if err != nil {
		return "", nil, appErrors.Internal("failed to fetch game rankings")
	}

	return period, entries, nil
}
