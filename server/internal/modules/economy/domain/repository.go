package domain

import (
	"context"

	"github.com/google/uuid"
)

// ItemRepository define las operaciones de persistencia para los objetos de tienda.
type ItemRepository interface {
	Create(ctx context.Context, item *Item) error
	FindByID(ctx context.Context, id uuid.UUID) (*Item, error)
	ListAll(ctx context.Context, categorySlug string) ([]*Item, error)
}

// InventoryRepository define las operaciones de persistencia para inventarios de jugadores.
type InventoryRepository interface {
	ListByPlayer(ctx context.Context, playerID uuid.UUID) ([]*InventoryItem, error)
	PurchaseItemTransaction(ctx context.Context, playerID, itemID uuid.UUID) (*PurchaseResult, error)
	SetEquipStatus(ctx context.Context, playerID, itemID uuid.UUID, equip bool) (*EquipResult, error)
}
