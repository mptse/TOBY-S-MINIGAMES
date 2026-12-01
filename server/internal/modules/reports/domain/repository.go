package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// ErrReportNotFound indica que el reporte solicitado no existe.
var ErrReportNotFound = errors.New("report not found")

// ReportRepository define las operaciones de persistencia para los reportes de incidencias.
type ReportRepository interface {
	Create(ctx context.Context, report *Report) error
	ListByPlayer(ctx context.Context, playerID uuid.UUID, limit, offset int) ([]*Report, error)
	ListAll(ctx context.Context, status *ReportStatus, limit, offset int) ([]*Report, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Report, error)
	UpdateStatus(ctx context.Context, id uuid.UUID, status ReportStatus) (*Report, error)
}
