package domain

import "context"

// RankingRepository define las consultas de clasificacion global y por minijuego.
type RankingRepository interface {
	GetGlobal(ctx context.Context, period Period, limit int) ([]*RankingEntry, error)
	GetByGame(ctx context.Context, gameID int, period Period, limit int) ([]*RankingEntry, error)
}
