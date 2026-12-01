package application

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	reportsDomain "github.com/toby-minigames/server/internal/modules/reports/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
)

const (
	defaultReportsLimit = 20
	maxReportsLimit     = 100
)

// ReportService orquesta la creacion, consulta y moderacion de reportes.
type ReportService struct {
	reportRepo reportsDomain.ReportRepository
	gameRepo   gamesDomain.GameRepository
}

// NewReportService crea una nueva instancia de ReportService.
func NewReportService(reportRepo reportsDomain.ReportRepository, gameRepo gamesDomain.GameRepository) *ReportService {
	return &ReportService{
		reportRepo: reportRepo,
		gameRepo:   gameRepo,
	}
}

func normalizePagination(limit, offset int) (int, int) {
	if limit <= 0 {
		limit = defaultReportsLimit
	}
	if limit > maxReportsLimit {
		limit = maxReportsLimit
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}

// CreateReport registra un reporte de incidencia opcionalmente asociado a un minijuego por su slug.
func (s *ReportService) CreateReport(ctx context.Context, playerID uuid.UUID, gameSlug *string, description string) (*reportsDomain.Report, error) {
	var gameID *int
	if gameSlug != nil && strings.TrimSpace(*gameSlug) != "" {
		game, err := s.gameRepo.FindBySlug(ctx, strings.TrimSpace(*gameSlug))
		if err != nil {
			if errors.Is(err, gamesDomain.ErrGameNotFound) {
				return nil, appErrors.NotFound("game not found")
			}
			return nil, appErrors.Internal("failed to resolve game")
		}
		gameID = &game.ID
	}

	report, err := reportsDomain.NewReport(playerID, gameID, description)
	if err != nil {
		return nil, appErrors.Validation(err.Error(), nil)
	}

	if err := s.reportRepo.Create(ctx, report); err != nil {
		return nil, appErrors.Internal("failed to create report")
	}
	return report, nil
}

// ListMyReports retorna los reportes enviados por el jugador autenticado.
func (s *ReportService) ListMyReports(ctx context.Context, playerID uuid.UUID, limit, offset int) ([]*reportsDomain.Report, error) {
	limit, offset = normalizePagination(limit, offset)
	reports, err := s.reportRepo.ListByPlayer(ctx, playerID, limit, offset)
	if err != nil {
		return nil, appErrors.Internal("failed to list player reports")
	}
	return reports, nil
}

// ListReports retorna todos los reportes de la plataforma con filtro opcional por estado.
func (s *ReportService) ListReports(ctx context.Context, rawStatus string, limit, offset int) ([]*reportsDomain.Report, error) {
	limit, offset = normalizePagination(limit, offset)

	var statusFilter *reportsDomain.ReportStatus
	if strings.TrimSpace(rawStatus) != "" {
		parsed, err := reportsDomain.ParseReportStatus(rawStatus)
		if err != nil {
			return nil, appErrors.Validation(err.Error(), nil)
		}
		statusFilter = &parsed
	}

	reports, err := s.reportRepo.ListAll(ctx, statusFilter, limit, offset)
	if err != nil {
		return nil, appErrors.Internal("failed to list reports")
	}
	return reports, nil
}

// UpdateReportStatus actualiza el estado de un reporte existente por moderacion/administracion.
func (s *ReportService) UpdateReportStatus(ctx context.Context, reportID uuid.UUID, rawStatus string) (*reportsDomain.Report, error) {
	status, err := reportsDomain.ParseReportStatus(rawStatus)
	if err != nil {
		return nil, appErrors.Validation(err.Error(), nil)
	}

	updated, err := s.reportRepo.UpdateStatus(ctx, reportID, status)
	if err != nil {
		if errors.Is(err, reportsDomain.ErrReportNotFound) {
			return nil, appErrors.NotFound("report not found")
		}
		return nil, appErrors.Internal("failed to update report status")
	}
	return updated, nil
}
