package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/scores/application"
	scoresDomain "github.com/toby-minigames/server/internal/modules/scores/domain"
)

// StartMatchSessionRequest representa el payload de inicio de partida.
type StartMatchSessionRequest struct {
	GameSlug string `json:"game_slug" binding:"required"`
	GameMode string `json:"game_mode"`
}

// StartMatchSessionResponse representa la sesion firmada de partida.
type StartMatchSessionResponse struct {
	SessionID  string    `json:"session_id"`
	MatchToken string    `json:"match_token"`
	GameSlug   string    `json:"game_slug"`
	GameMode   string    `json:"game_mode"`
	IssuedAt   time.Time `json:"issued_at"`
	ExpiresAt  time.Time `json:"expires_at"`
}

// RecordScoreRequest representa el payload de entrada al finalizar una partida.
type RecordScoreRequest struct {
	GameSlug        string         `json:"game_slug" binding:"required"`
	GameMode        string         `json:"game_mode"`
	Score           int            `json:"score"`
	DurationSeconds float64        `json:"duration_seconds"`
	GameData        map[string]any `json:"game_data"`
	MatchToken      string         `json:"match_token"`
	ClientMatchID   string         `json:"client_match_id"`
}

// RecordScoreResponse representa la respuesta unificada tras registrar o simular un puntaje.
type RecordScoreResponse struct {
	Persisted       bool       `json:"persisted"`
	MatchID         *uuid.UUID `json:"match_id,omitempty"`
	GameSlug        string     `json:"game_slug"`
	GameMode        string     `json:"game_mode"`
	Score           int        `json:"score"`
	XPEarned        int        `json:"xp_earned"`
	TobycoinsEarned int        `json:"tobycoins_earned"`
	TotalExp        *int       `json:"total_exp,omitempty"`
	TotalTobycoin   *int       `json:"total_tobycoin,omitempty"`
	HighestScore    *int       `json:"highest_score,omitempty"`
	MatchesPlayed   *int       `json:"matches_played,omitempty"`
}

// MatchHistoryResponse representa una entrada en el historial de partidas del jugador.
type MatchHistoryResponse struct {
	MatchID         uuid.UUID `json:"match_id"`
	GameID          int       `json:"game_id"`
	GameMode        string    `json:"game_mode"`
	ScoreObtained   int       `json:"score_obtained"`
	XPEarned        int       `json:"xp_earned"`
	TobycoinsEarned int       `json:"tobycoins_earned"`
	PlayedAt        time.Time `json:"played_at"`
}

// FromRecordScoreOutput convierte la salida del caso de uso a DTO HTTP.
func FromRecordScoreOutput(out *application.RecordScoreOutput) RecordScoreResponse {
	return RecordScoreResponse{
		Persisted:       out.Persisted,
		MatchID:         out.MatchID,
		GameSlug:        out.GameSlug,
		GameMode:        out.GameMode,
		Score:           out.Score,
		XPEarned:        out.XPEarned,
		TobycoinsEarned: out.TobycoinsEarned,
		TotalExp:        out.TotalExp,
		TotalTobycoin:   out.TotalTobycoin,
		HighestScore:    out.HighestScore,
		MatchesPlayed:   out.MatchesPlayed,
	}
}

// FromDomainMatchHistory convierte una entidad MatchHistory de dominio a DTO HTTP.
func FromDomainMatchHistory(m *scoresDomain.MatchHistory) MatchHistoryResponse {
	return MatchHistoryResponse{
		MatchID:         m.ID,
		GameID:          m.GameID,
		GameMode:        m.GameMode,
		ScoreObtained:   m.ScoreObtained,
		XPEarned:        m.XPEarned,
		TobycoinsEarned: m.TobycoinsEarned,
		PlayedAt:        m.PlayedAt,
	}
}
