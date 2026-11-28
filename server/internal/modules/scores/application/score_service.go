package application

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	scoresDomain "github.com/toby-minigames/server/internal/modules/scores/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
)

const (
	maxXPPerMatch    = 500
	minPositiveXP    = 5
	maxCoinsPerMatch = 100
	minPositiveCoins = 1
)

// RecordScoreOutput representa el resultado del registro de partida para jugadores e invitados.
type RecordScoreOutput struct {
	Persisted       bool
	MatchID         *uuid.UUID
	GameSlug        string
	GameMode        string
	Score           int
	XPEarned        int
	TobycoinsEarned int
	TotalExp        *int
	TotalTobycoin   *int
	HighestScore    *int
	MatchesPlayed   *int
}

// ScoreService orquesta la validacion, calculo de recompensas y registro de puntajes.
type ScoreService struct {
	matchRepo scoresDomain.MatchHistoryRepository
	gameRepo  gamesDomain.GameRepository
}

// NewScoreService crea una nueva instancia de ScoreService.
func NewScoreService(matchRepo scoresDomain.MatchHistoryRepository, gameRepo gamesDomain.GameRepository) *ScoreService {
	return &ScoreService{
		matchRepo: matchRepo,
		gameRepo:  gameRepo,
	}
}

// CalculateRewards calcula de forma determinista XP y Tobycoins a partir del puntaje obtenido.
func CalculateRewards(score int) (int, int) {
	if score <= 0 {
		return 0, 0
	}

	xp := score / 10
	if xp < minPositiveXP {
		xp = minPositiveXP
	}
	if xp > maxXPPerMatch {
		xp = maxXPPerMatch
	}

	coins := score / 50
	if coins < minPositiveCoins {
		coins = minPositiveCoins
	}
	if coins > maxCoinsPerMatch {
		coins = maxCoinsPerMatch
	}

	return xp, coins
}

// RecordScore valida la partida, calcula recompensas y persiste si es un jugador registrado.
func (s *ScoreService) RecordScore(
	ctx context.Context,
	playerID uuid.UUID,
	isGuest bool,
	gameSlug, gameMode string,
	score int,
	gameData map[string]any,
) (*RecordScoreOutput, error) {
	if score < 0 {
		return nil, appErrors.Validation("score cannot be negative", map[string]string{
			"score": "must be greater than or equal to 0",
		})
	}

	gameSlug = strings.TrimSpace(gameSlug)
	if gameSlug == "" {
		return nil, appErrors.Validation("game_slug is required", nil)
	}

	game, err := s.gameRepo.FindBySlug(ctx, gameSlug)
	if err != nil {
		if errors.Is(err, gamesDomain.ErrGameNotFound) {
			return nil, appErrors.NotFound("game not found")
		}
		return nil, appErrors.Internal("failed to fetch game")
	}
	if !game.IsActive {
		return nil, appErrors.NotFound("game is not active")
	}

	gameMode = strings.TrimSpace(gameMode)
	if gameMode == "" {
		gameMode = "standard"
	}

	xpEarned, coinsEarned := CalculateRewards(score)

	if isGuest {
		return &RecordScoreOutput{
			Persisted:       false,
			GameSlug:        game.Slug,
			GameMode:        gameMode,
			Score:           score,
			XPEarned:        xpEarned,
			TobycoinsEarned: coinsEarned,
		}, nil
	}

	match, err := scoresDomain.NewMatchHistory(playerID, game.ID, gameMode, score, xpEarned, coinsEarned)
	if err != nil {
		return nil, appErrors.Validation(err.Error(), nil)
	}

	recorded, err := s.matchRepo.RecordMatchTransaction(ctx, match, gameData)
	if err != nil {
		return nil, appErrors.Internal("failed to record match score")
	}

	return &RecordScoreOutput{
		Persisted:       true,
		MatchID:         &recorded.MatchID,
		GameSlug:        game.Slug,
		GameMode:        match.GameMode,
		Score:           score,
		XPEarned:        xpEarned,
		TobycoinsEarned: coinsEarned,
		TotalExp:        &recorded.TotalExp,
		TotalTobycoin:   &recorded.TotalTobycoin,
		HighestScore:    &recorded.HighestScore,
		MatchesPlayed:   &recorded.MatchesPlayed,
	}, nil
}

// ListMyMatches retorna el historial de partidas del jugador aplicando filtros opcionales.
func (s *ScoreService) ListMyMatches(ctx context.Context, playerID uuid.UUID, filter scoresDomain.MatchFilter) ([]*scoresDomain.MatchHistory, error) {
	filter.GameSlug = strings.TrimSpace(filter.GameSlug)
	filter.GameMode = strings.TrimSpace(filter.GameMode)

	matches, err := s.matchRepo.ListByPlayer(ctx, playerID, filter)
	if err != nil {
		return nil, appErrors.Internal("failed to list player matches")
	}
	return matches, nil
}
