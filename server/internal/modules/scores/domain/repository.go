package domain

import (
	"context"

	"github.com/google/uuid"
)

// MatchFilter define los criterios opcionales para consultar el historial de partidas.
type MatchFilter struct {
	GameSlug string
	GameMode string
	Limit    int
	Offset   int
}

// RecordedMatchResult resume los totales actualizados tras persistir una partida.
type RecordedMatchResult struct {
	MatchID          uuid.UUID
	ScoreObtained    int
	XPEarned         int
	TobycoinsEarned  int
	TotalExp         int
	TotalTobycoin    int
	HighestScore     int
	MatchesPlayed    int
	IdempotentReplay bool
}

// MatchHistoryRepository define las operaciones de persistencia para el historial de partidas.
type MatchHistoryRepository interface {
	Create(ctx context.Context, match *MatchHistory) error
	ListByPlayer(ctx context.Context, playerID uuid.UUID, filter MatchFilter) ([]*MatchHistory, error)
	RecordMatchTransaction(ctx context.Context, match *MatchHistory, gameData map[string]any) (*RecordedMatchResult, error)
}
