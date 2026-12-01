package dto

import (
	"time"

	"github.com/google/uuid"
	reportsDomain "github.com/toby-minigames/server/internal/modules/reports/domain"
)

// CreateReportRequest representa el payload para enviar un reporte de incidencia.
type CreateReportRequest struct {
	GameSlug    *string `json:"game_slug"`
	Description string  `json:"description" binding:"required"`
}

// UpdateReportStatusRequest representa el payload administrativo para cambiar el estado de un reporte.
type UpdateReportStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// ReportResponse representa un reporte serializado para respuestas JSON.
type ReportResponse struct {
	ReportID    uuid.UUID `json:"report_id"`
	PlayerID    uuid.UUID `json:"player_id"`
	GameID      *int      `json:"game_id"`
	Description string    `json:"description"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

// FromDomainReport convierte una entidad Report en su DTO de respuesta.
func FromDomainReport(r *reportsDomain.Report) ReportResponse {
	return ReportResponse{
		ReportID:    r.ID,
		PlayerID:    r.PlayerID,
		GameID:      r.GameID,
		Description: r.Description,
		Status:      string(r.Status),
		CreatedAt:   r.CreatedAt,
	}
}

// FromDomainReportList convierte una lista de reportes a DTOs de respuesta.
func FromDomainReportList(reports []*reportsDomain.Report) []ReportResponse {
	items := make([]ReportResponse, len(reports))
	for i, r := range reports {
		items[i] = FromDomainReport(r)
	}
	return items
}
