package application

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	scoresDomain "github.com/toby-minigames/server/internal/modules/scores/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/security"
)

const (
	maxXPPerMatch       = 500
	minPositiveXP       = 5
	maxCoinsPerMatch    = 100
	minPositiveCoins    = 1
	MaxScorePerMatch    = 1_000_000
	MaxGameModeLength   = 100
	MaxGameDataBytes    = 16 * 1024
	MaxClientMatchIDLen = 100
	MaxDurationSeconds  = 60 * 60
	matchTokenTTL       = 2 * time.Hour
	minMatchElapsed     = 1 * time.Second
)

var builtInModeScoreLimits = map[string]map[string]int{
	"trivia": {
		"standard": 3400,
		"blitz":    4264,
	},
	"memory": {
		"easy":     1854,
		"standard": 2920,
		"hard":     4317,
	},
}

// MatchTokenService emite y valida tokens firmados de sesion de partida.
type MatchTokenService interface {
	GenerateMatchToken(subject, gameSlug, gameMode, sessionID string, ttl time.Duration) (string, *security.MatchTokenClaims, error)
	VerifyMatchToken(tokenStr string) (*security.MatchTokenClaims, error)
}

// MatchSessionOutput representa la sesion firmada emitida al iniciar una partida.
type MatchSessionOutput struct {
	SessionID  string
	MatchToken string
	GameSlug   string
	GameMode   string
	IssuedAt   time.Time
	ExpiresAt  time.Time
}

// RecordScoreInput encapsula los parametros de entrada para registrar una partida.
type RecordScoreInput struct {
	PlayerID        uuid.UUID
	SubjectID       string
	IsGuest         bool
	GameSlug        string
	GameMode        string
	Score           int
	DurationSeconds float64
	GameData        map[string]any
	MatchToken      string
	ClientMatchID   string
}

// RecordScoreOutput representa el resultado del registro de partida para jugadores e invitados.
type RecordScoreOutput struct {
	Persisted        bool
	IdempotentReplay bool
	MatchID          *uuid.UUID
	GameSlug         string
	GameMode         string
	Score            int
	XPEarned         int
	TobycoinsEarned  int
	TotalExp         *int
	TotalTobycoin    *int
	HighestScore     *int
	MatchesPlayed    *int
}

// ScoreService orquesta la validacion, calculo de recompensas y registro de puntajes.
type ScoreService struct {
	matchRepo         scoresDomain.MatchHistoryRepository
	gameRepo          gamesDomain.GameRepository
	tokenSvc          MatchTokenService
	requireMatchToken bool
}

// NewScoreService crea una nueva instancia de ScoreService.
func NewScoreService(matchRepo scoresDomain.MatchHistoryRepository, gameRepo gamesDomain.GameRepository) *ScoreService {
	return &ScoreService{
		matchRepo: matchRepo,
		gameRepo:  gameRepo,
	}
}

// WithMatchSessionSecurity habilita validacion de match_token firmado e idempotencia por sesion.
func (s *ScoreService) WithMatchSessionSecurity(tokenSvc MatchTokenService, requireToken bool) *ScoreService {
	s.tokenSvc = tokenSvc
	s.requireMatchToken = requireToken
	return s
}

// StartMatchSession emite un token firmado de corta duracion para iniciar una partida en un juego activo.
func (s *ScoreService) StartMatchSession(ctx context.Context, subjectID, gameSlug, gameMode string) (*MatchSessionOutput, error) {
	if s.tokenSvc == nil {
		return nil, appErrors.Internal("match session signing is not configured")
	}
	if strings.TrimSpace(subjectID) == "" {
		return nil, appErrors.Unauthorized("missing player subject")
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
	if len(gameMode) > MaxGameModeLength {
		return nil, appErrors.Validation("game_mode exceeds maximum length of 100 characters", nil)
	}
	if err := validateBuiltInGameMode(game.Slug, gameMode); err != nil {
		return nil, err
	}

	sessionID := uuid.NewString()
	token, claims, err := s.tokenSvc.GenerateMatchToken(subjectID, game.Slug, gameMode, sessionID, matchTokenTTL)
	if err != nil {
		return nil, appErrors.Internal("failed to generate match session token")
	}

	return &MatchSessionOutput{
		SessionID:  sessionID,
		MatchToken: token,
		GameSlug:   game.Slug,
		GameMode:   gameMode,
		IssuedAt:   claims.IssuedAt.Time,
		ExpiresAt:  claims.ExpiresAt.Time,
	}, nil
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
	subjectID := playerID.String()
	if playerID == uuid.Nil {
		subjectID = ""
	}
	return s.RecordScoreWithInput(ctx, RecordScoreInput{
		PlayerID:  playerID,
		SubjectID: subjectID,
		IsGuest:   isGuest,
		GameSlug:  gameSlug,
		GameMode:  gameMode,
		Score:     score,
		GameData:  gameData,
	})
}

// RecordScoreWithInput valida limites, match_token e idempotencia antes de persistir el resultado.
func (s *ScoreService) RecordScoreWithInput(ctx context.Context, input RecordScoreInput) (*RecordScoreOutput, error) {
	if input.Score < 0 || input.Score > MaxScorePerMatch {
		return nil, appErrors.Validation("score out of allowed range", map[string]any{
			"min": 0,
			"max": MaxScorePerMatch,
		})
	}
	if input.DurationSeconds < 0 || input.DurationSeconds > MaxDurationSeconds {
		return nil, appErrors.Validation("duration_seconds out of allowed range", map[string]any{
			"min": 0,
			"max": MaxDurationSeconds,
		})
	}

	gameSlug := strings.TrimSpace(input.GameSlug)
	if gameSlug == "" {
		return nil, appErrors.Validation("game_slug is required", nil)
	}

	gameMode := strings.TrimSpace(input.GameMode)
	if gameMode == "" {
		gameMode = "standard"
	}
	if len(gameMode) > MaxGameModeLength {
		return nil, appErrors.Validation("game_mode exceeds maximum length of 100 characters", nil)
	}
	if err := validateGameDataSize(input.GameData); err != nil {
		return nil, err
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
	if err := validateBuiltInGameMode(game.Slug, gameMode); err != nil {
		return nil, err
	}
	if maxScore, knownMode := builtInModeScoreLimits[game.Slug][gameMode]; knownMode && input.Score > maxScore {
		return nil, appErrors.Validation("score exceeds the allowed maximum for this game mode", map[string]any{
			"max": maxScore,
		})
	}

	clientMatchID := strings.TrimSpace(input.ClientMatchID)
	if len(clientMatchID) > MaxClientMatchIDLen {
		return nil, appErrors.Validation("client_match_id exceeds maximum length of 100 characters", nil)
	}

	matchToken := strings.TrimSpace(input.MatchToken)
	if s.requireMatchToken && matchToken == "" {
		return nil, appErrors.Validation("match_token is required", nil)
	}
	if matchToken != "" {
		if s.tokenSvc == nil {
			return nil, appErrors.Internal("match token verification is not configured")
		}
		claims, err := s.tokenSvc.VerifyMatchToken(matchToken)
		if err != nil {
			return nil, appErrors.Unauthorized("invalid or expired match_token")
		}
		if claims.Subject != input.SubjectID || claims.GameSlug != game.Slug || claims.GameMode != gameMode {
			return nil, appErrors.Forbidden("match_token does not match player or game")
		}
		if claims.IssuedAt != nil {
			elapsed := time.Since(claims.IssuedAt.Time)
			if input.Score > 0 && elapsed < minMatchElapsed {
				return nil, appErrors.Validation("match duration too short for submitted score", nil)
			}
			if input.DurationSeconds > elapsed.Seconds()+2 {
				return nil, appErrors.Validation("reported duration is inconsistent with session time", nil)
			}
		}
		clientMatchID = claims.SessionID
	}

	xpEarned, coinsEarned := CalculateRewards(input.Score)

	if input.IsGuest {
		return &RecordScoreOutput{
			Persisted:       false,
			GameSlug:        game.Slug,
			GameMode:        gameMode,
			Score:           input.Score,
			XPEarned:        xpEarned,
			TobycoinsEarned: coinsEarned,
		}, nil
	}

	match, err := scoresDomain.NewMatchHistory(input.PlayerID, game.ID, gameMode, input.Score, xpEarned, coinsEarned)
	if err != nil {
		return nil, appErrors.Validation(err.Error(), nil)
	}
	if clientMatchID != "" {
		match.ClientMatchID = &clientMatchID
	}

	recorded, err := s.matchRepo.RecordMatchTransaction(ctx, match, input.GameData)
	if err != nil {
		return nil, appErrors.Internal("failed to record match score")
	}

	return &RecordScoreOutput{
		Persisted:        true,
		IdempotentReplay: recorded.IdempotentReplay,
		MatchID:          &recorded.MatchID,
		GameSlug:         game.Slug,
		GameMode:         match.GameMode,
		Score:            recorded.ScoreObtained,
		XPEarned:         recorded.XPEarned,
		TobycoinsEarned:  recorded.TobycoinsEarned,
		TotalExp:         &recorded.TotalExp,
		TotalTobycoin:    &recorded.TotalTobycoin,
		HighestScore:     &recorded.HighestScore,
		MatchesPlayed:    &recorded.MatchesPlayed,
	}, nil
}

func validateBuiltInGameMode(gameSlug, gameMode string) error {
	if _, builtIn := builtInModeScoreLimits[gameSlug]; !builtIn {
		return nil
	}
	if _, supported := builtInModeScoreLimits[gameSlug][gameMode]; !supported {
		return appErrors.Validation("unsupported game_mode for this game", nil)
	}
	return nil
}

func validateGameDataSize(gameData map[string]any) error {
	if len(gameData) == 0 {
		return nil
	}
	raw, err := json.Marshal(gameData)
	if err != nil {
		return appErrors.Validation("invalid game_data payload", err.Error())
	}
	if len(raw) > MaxGameDataBytes {
		return appErrors.Validation("game_data exceeds maximum size of 16KB", nil)
	}
	return nil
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
