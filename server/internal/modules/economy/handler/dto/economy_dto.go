package dto

import (
	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/economy/domain"
)

// StoreItemResponse representa un item del catalogo de la tienda en respuestas HTTP.
type StoreItemResponse struct {
	ItemID        uuid.UUID      `json:"item_id"`
	GameID        *int           `json:"game_id"`
	ItemName      string         `json:"item_name"`
	DescItem      string         `json:"desc_item"`
	Price         int            `json:"price"`
	Metadata      map[string]any `json:"metadata"`
	CategoriaSlug string         `json:"categoria_slug"`
}

// FromDomainItem convierte una entidad domain.Item en StoreItemResponse.
func FromDomainItem(item *domain.Item) StoreItemResponse {
	meta := item.Metadata
	if meta == nil {
		meta = map[string]any{}
	}
	return StoreItemResponse{
		ItemID:        item.ID,
		GameID:        item.GameID,
		ItemName:      item.Name,
		DescItem:      item.Description,
		Price:         item.Price,
		Metadata:      meta,
		CategoriaSlug: item.CategorySlug,
	}
}

// InventoryItemResponse representa un item del inventario del jugador en respuestas HTTP.
type InventoryItemResponse struct {
	InventoryID   uuid.UUID      `json:"inventory_id"`
	ItemID        uuid.UUID      `json:"item_id"`
	ItemName      string         `json:"item_name"`
	DescItem      string         `json:"desc_item"`
	CategoriaSlug string         `json:"categoria_slug"`
	Metadata      map[string]any `json:"metadata"`
	IsEquiped     bool           `json:"is_equiped"`
}

// FromDomainInventoryItem convierte una entidad domain.InventoryItem en InventoryItemResponse.
func FromDomainInventoryItem(item *domain.InventoryItem) InventoryItemResponse {
	meta := item.Metadata
	if meta == nil {
		meta = map[string]any{}
	}
	return InventoryItemResponse{
		InventoryID:   item.InventoryID,
		ItemID:        item.ItemID,
		ItemName:      item.ItemName,
		DescItem:      item.Description,
		CategoriaSlug: item.CategorySlug,
		Metadata:      meta,
		IsEquiped:     item.IsEquipped,
	}
}

// PurchaseItemRequest representa el cuerpo de POST /api/v1/store/purchase.
type PurchaseItemRequest struct {
	ItemID string `json:"item_id" binding:"required"`
}

// PurchaseItemResponse representa la respuesta de POST /api/v1/store/purchase.
type PurchaseItemResponse struct {
	InventoryID       uuid.UUID `json:"inventory_id"`
	ItemID            uuid.UUID `json:"item_id"`
	ItemName          string    `json:"item_name"`
	RemainingTobycoin int       `json:"remaining_tobycoin"`
}

// FromPurchaseResult convierte domain.PurchaseResult en PurchaseItemResponse.
func FromPurchaseResult(res *domain.PurchaseResult) PurchaseItemResponse {
	return PurchaseItemResponse{
		InventoryID:       res.InventoryID,
		ItemID:            res.ItemID,
		ItemName:          res.ItemName,
		RemainingTobycoin: res.RemainingTobycoin,
	}
}

// EquipItemRequest representa el cuerpo opcional de PATCH /api/v1/users/me/inventory/:item_id/equip.
type EquipItemRequest struct {
	Equip *bool `json:"equip"`
}

// EquipItemResponse representa la respuesta de PATCH /api/v1/users/me/inventory/:item_id/equip.
type EquipItemResponse struct {
	InventoryID uuid.UUID `json:"inventory_id"`
	ItemID      uuid.UUID `json:"item_id"`
	IsEquiped   bool      `json:"is_equiped"`
	AvatarPath  string    `json:"avatar_path,omitempty"`
}

// FromEquipResult convierte domain.EquipResult en EquipItemResponse.
func FromEquipResult(res *domain.EquipResult) EquipItemResponse {
	return EquipItemResponse{
		InventoryID: res.InventoryID,
		ItemID:      res.ItemID,
		IsEquiped:   res.IsEquipped,
		AvatarPath:  res.AvatarPath,
	}
}
