package application

import (
	"context"
	"errors"

	"github.com/google/uuid"
	economyDomain "github.com/toby-minigames/server/internal/modules/economy/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
)

// EconomyService orquesta las consultas de tienda, compras e inventario del jugador.
type EconomyService struct {
	itemRepo      economyDomain.ItemRepository
	inventoryRepo economyDomain.InventoryRepository
}

// NewEconomyService crea una nueva instancia de EconomyService.
func NewEconomyService(
	itemRepo economyDomain.ItemRepository,
	inventoryRepo economyDomain.InventoryRepository,
) *EconomyService {
	return &EconomyService{
		itemRepo:      itemRepo,
		inventoryRepo: inventoryRepo,
	}
}

// ListStoreItems retorna el catalogo de items de la tienda, opcionalmente filtrado por categoria.
func (s *EconomyService) ListStoreItems(ctx context.Context, categorySlug string) ([]*economyDomain.Item, error) {
	items, err := s.itemRepo.ListAll(ctx, categorySlug)
	if err != nil {
		return nil, appErrors.Internal("failed to list store items")
	}
	return items, nil
}

// ListPlayerInventory retorna todos los items adquiridos por el jugador autenticado.
func (s *EconomyService) ListPlayerInventory(ctx context.Context, playerID uuid.UUID) ([]*economyDomain.InventoryItem, error) {
	items, err := s.inventoryRepo.ListByPlayer(ctx, playerID)
	if err != nil {
		return nil, appErrors.Internal("failed to list player inventory")
	}
	return items, nil
}

// PurchaseItem ejecuta la compra transaccional de un item para el jugador.
func (s *EconomyService) PurchaseItem(ctx context.Context, playerID, itemID uuid.UUID) (*economyDomain.PurchaseResult, error) {
	result, err := s.inventoryRepo.PurchaseItemTransaction(ctx, playerID, itemID)
	if err != nil {
		switch {
		case errors.Is(err, economyDomain.ErrPlayerNotFound):
			return nil, appErrors.NotFound("player not found")
		case errors.Is(err, economyDomain.ErrItemNotFound):
			return nil, appErrors.NotFound("store item not found")
		case errors.Is(err, economyDomain.ErrItemUnavailable):
			return nil, appErrors.ConflictWithCode("ITEM_UNAVAILABLE", "this store item is not available yet")
		case errors.Is(err, economyDomain.ErrItemAlreadyOwned):
			return nil, appErrors.ConflictWithCode(appErrors.CodeItemAlreadyOwned, "player already owns this item")
		case errors.Is(err, economyDomain.ErrInsufficientFunds):
			return nil, appErrors.ConflictWithCode(appErrors.CodeInsufficientFunds, "insufficient tobycoin balance")
		default:
			return nil, appErrors.Internal("failed to complete item purchase")
		}
	}
	return result, nil
}

// EquipItem equipa o desequipa un item del inventario del jugador.
func (s *EconomyService) EquipItem(ctx context.Context, playerID, itemID uuid.UUID, equip bool) (*economyDomain.EquipResult, error) {
	result, err := s.inventoryRepo.SetEquipStatus(ctx, playerID, itemID, equip)
	if err != nil {
		if errors.Is(err, economyDomain.ErrInventoryItemNotFound) {
			return nil, appErrors.NotFound("item not found in player inventory")
		}
		return nil, appErrors.Internal("failed to update item equip status")
	}
	return result, nil
}
