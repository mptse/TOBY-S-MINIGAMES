package domain

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// Period representa el rango temporal de consulta para una tabla de clasificacion.
type Period string

const (
	PeriodAll    Period = "all"
	PeriodDaily  Period = "daily"
	PeriodWeekly Period = "weekly"
)

// ParsePeriod valida y normaliza el periodo solicitado (por defecto "all").
func ParsePeriod(raw string) (Period, error) {
	cleaned := strings.ToLower(strings.TrimSpace(raw))
	if cleaned == "" {
		return PeriodAll, nil
	}

	switch Period(cleaned) {
	case PeriodAll, PeriodDaily, PeriodWeekly:
		return Period(cleaned), nil
	default:
		return "", errors.New("invalid period: must be all, daily, or weekly")
	}
}

// RankingEntry representa una fila ordenada en la tabla de clasificacion.
type RankingEntry struct {
	Rank        int
	PlayerID    uuid.UUID
	Nickname    string
	DisplayName string
	AvatarPath  string
	Score       int
}
