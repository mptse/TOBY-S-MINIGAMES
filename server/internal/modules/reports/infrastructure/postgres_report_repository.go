package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/reports/domain"
	"gorm.io/gorm"
)

// PostgresReportRepository implementa domain.ReportRepository con GORM y PostgreSQL.
type PostgresReportRepository struct {
	db *gorm.DB
}

// NewPostgresReportRepository crea una nueva instancia del repositorio de reportes.
func NewPostgresReportRepository(db *gorm.DB) *PostgresReportRepository {
	return &PostgresReportRepository{db: db}
}

// Create inserta un nuevo reporte en la tabla reports.
func (r *PostgresReportRepository) Create(ctx context.Context, report *domain.Report) error {
	model := FromDomainReport(report)
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return fmt.Errorf("failed to create report: %w", err)
	}
	return nil
}

// ListByPlayer retorna los reportes enviados por un jugador ordenados por fecha descendente.
func (r *PostgresReportRepository) ListByPlayer(ctx context.Context, playerID uuid.UUID, limit, offset int) ([]*domain.Report, error) {
	var models []ReportModel
	if err := r.db.WithContext(ctx).
		Where("player_id = ?", playerID).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&models).Error; err != nil {
		return nil, fmt.Errorf("failed to list player reports: %w", err)
	}

	items := make([]*domain.Report, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

// ListAll retorna los reportes de la plataforma, filtrados opcionalmente por estado.
func (r *PostgresReportRepository) ListAll(ctx context.Context, status *domain.ReportStatus, limit, offset int) ([]*domain.Report, error) {
	query := r.db.WithContext(ctx).Model(&ReportModel{})
	if status != nil {
		query = query.Where("status = ?", string(*status))
	}

	var models []ReportModel
	if err := query.Order("created_at DESC").Limit(limit).Offset(offset).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("failed to list reports: %w", err)
	}

	items := make([]*domain.Report, len(models))
	for i := range models {
		items[i] = models[i].ToDomain()
	}
	return items, nil
}

// FindByID busca un reporte por su UUID.
func (r *PostgresReportRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Report, error) {
	var model ReportModel
	if err := r.db.WithContext(ctx).Where("report_id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: %v", domain.ErrReportNotFound, err)
		}
		return nil, fmt.Errorf("failed to find report by ID: %w", err)
	}
	return model.ToDomain(), nil
}

// UpdateStatus actualiza el estado de un reporte existente y retorna el registro actualizado.
func (r *PostgresReportRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status domain.ReportStatus) (*domain.Report, error) {
	res := r.db.WithContext(ctx).
		Model(&ReportModel{}).
		Where("report_id = ?", id).
		Update("status", string(status))
	if res.Error != nil {
		return nil, fmt.Errorf("failed to update report status: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return nil, domain.ErrReportNotFound
	}
	return r.FindByID(ctx, id)
}
