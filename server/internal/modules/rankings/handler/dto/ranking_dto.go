package dto

import (
	"github.com/google/uuid"
	rankingsDomain "github.com/toby-minigames/server/internal/modules/rankings/domain"
)

// RankingEntryResponse representa una posicion en la tabla de clasificacion.
type RankingEntryResponse struct {
	Rank        int       `json:"rank"`
	PlayerID    uuid.UUID `json:"player_id"`
	Nickname    string    `json:"nickname"`
	DisplayName string    `json:"display_name"`
	AvatarPath  string    `json:"avatar_path"`
	Score       int       `json:"score"`
}

// FromDomainRankingEntries convierte la lista de entradas del dominio a DTOs de respuesta.
func FromDomainRankingEntries(entries []*rankingsDomain.RankingEntry) []RankingEntryResponse {
	items := make([]RankingEntryResponse, len(entries))
	for i, e := range entries {
		items[i] = RankingEntryResponse{
			Rank:        e.Rank,
			PlayerID:    e.PlayerID,
			Nickname:    e.Nickname,
			DisplayName: e.DisplayName,
			AvatarPath:  e.AvatarPath,
			Score:       e.Score,
		}
	}
	return items
}
