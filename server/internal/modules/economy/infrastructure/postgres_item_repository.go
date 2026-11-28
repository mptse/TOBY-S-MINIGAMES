package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/economy/domain"
	"gorm.io/gorm"
)

// PostgresItemRepository implementa domain.ItemRepository utilizando GORM y PostgreSQL.
type PostgresItemRepository struct {
	db *gorm.DB
}

// NewPostgresItemRepository crea una nueva instancia del repositorio de objetos de tienda.
func NewPostgresItemRepository(db *gorm.DB) *PostgresItemRepository {
	return &PostgresItemRepository{db: db}
}

// Create inserta un nuevo item en el catalogo de la tienda.
func (r *PostgresItemRepository) Create(ctx context.Context, item *domain.Item) error {
	model, err := FromDomainItem(item)
	if err != nil {
		return fmt.Errorf("failed to map item to persistence model: %w", err)
	}
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		return fmt.Errorf("failed to create item: %w", err)
	}
	return nil
}

// FindByID busca un item por su UUID en la tabla items.
func (r *PostgresItemRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Item, error) {
	var model ItemModel
	if err := r.db.WithContext(ctx).Where("item_id = ?", id).Take(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: %v", domain.ErrItemNotFound, err)
		}
		return nil, fmt.Errorf("failed to find item by ID: %w", err)
	}
	return model.ToDomain()
}

// ListAll retorna los items de la tienda ordenados por precio ascendente, filtrando opcionalmente por categoria_slug.
func (r *PostgresItemRepository) ListAll(ctx context.Context, categorySlug string) ([]*domain.Item, error) {
	query := r.db.WithContext(ctx).Model(&ItemModel{})
	if slug := strings.TrimSpace(categorySlug); slug != "" {
		query = query.Where("categoria_slug = ?", slug)
	}

	var models []ItemModel
	if err := query.Order("price ASC, item_name ASC").Find(&models).Error; err != nil {
		return nil, fmt.Errorf("failed to list store items: %w", err)
	}

	items := make([]*domain.Item, len(models))
	for i := range models {
		item, err := models[i].ToDomain()
		if err != nil {
			return nil, fmt.Errorf("failed to convert item model to domain: %w", err)
		}
		items[i] = item
	}
	return items, nil
}
