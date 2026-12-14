package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/economy/domain"
	"github.com/toby-minigames/server/internal/shared/database"
	"gorm.io/datatypes"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// PostgresInventoryRepository implementa domain.InventoryRepository utilizando transacciones PostgreSQL.
type PostgresInventoryRepository struct {
	db *gorm.DB
}

// NewPostgresInventoryRepository crea una nueva instancia del repositorio de inventario.
func NewPostgresInventoryRepository(db *gorm.DB) *PostgresInventoryRepository {
	return &PostgresInventoryRepository{db: db}
}

type inventoryJoinedRow struct {
	InventoryID   uuid.UUID      `gorm:"column:inventory_id"`
	ItemID        uuid.UUID      `gorm:"column:item_id"`
	ItemName      string         `gorm:"column:item_name"`
	DescItem      string         `gorm:"column:desc_item"`
	CategoriaSlug string         `gorm:"column:categoria_slug"`
	Metadata      datatypes.JSON `gorm:"column:metadata"`
	IsEquiped     bool           `gorm:"column:is_equiped"`
}

// ListByPlayer retorna el inventario del jugador unido con los metadatos de cada item.
func (r *PostgresInventoryRepository) ListByPlayer(ctx context.Context, playerID uuid.UUID) ([]*domain.InventoryItem, error) {
	var rows []inventoryJoinedRow
	err := r.db.WithContext(ctx).
		Table("inventories inv").
		Select("inv.inventory_id, inv.item_id, i.item_name, i.desc_item, i.categoria_slug, i.metadata, inv.is_equiped").
		Joins("JOIN items i ON i.item_id = inv.item_id").
		Where("inv.player_id = ?", playerID).
		Order("i.categoria_slug ASC, i.item_name ASC").
		Scan(&rows).Error
	if err != nil {
		return nil, fmt.Errorf("failed to list player inventory: %w", err)
	}

	items := make([]*domain.InventoryItem, len(rows))
	for i := range rows {
		meta, err := database.JSONBToMap(rows[i].Metadata)
		if err != nil {
			return nil, fmt.Errorf("failed to parse inventory item metadata: %w", err)
		}
		items[i] = &domain.InventoryItem{
			InventoryID:  rows[i].InventoryID,
			ItemID:       rows[i].ItemID,
			ItemName:     rows[i].ItemName,
			Description:  rows[i].DescItem,
			CategorySlug: rows[i].CategoriaSlug,
			Metadata:     meta,
			IsEquipped:   rows[i].IsEquiped,
		}
	}
	return items, nil
}

// PurchaseItemTransaction ejecuta una compra atomica bloqueando la fila del jugador con FOR UPDATE.
func (r *PostgresInventoryRepository) PurchaseItemTransaction(ctx context.Context, playerID, itemID uuid.UUID) (*domain.PurchaseResult, error) {
	var result domain.PurchaseResult

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var player struct {
			PlayerID uuid.UUID `gorm:"column:player_id"`
			Tobycoin int       `gorm:"column:tobycoin"`
		}
		if err := tx.Table("players").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("player_id, tobycoin").
			Where("player_id = ?", playerID).
			Take(&player).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrPlayerNotFound
			}
			return fmt.Errorf("failed to lock player row: %w", err)
		}

		var item ItemModel
		if err := tx.Where("item_id = ?", itemID).Take(&item).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrItemNotFound
			}
			return fmt.Errorf("failed to load item: %w", err)
		}
		metadata, err := database.JSONBToMap(item.Metadata)
		if err != nil {
			return fmt.Errorf("failed to parse store item metadata: %w", err)
		}
		if available, defined := metadata["available"].(bool); defined && !available {
			return domain.ErrItemUnavailable
		}

		var ownedCount int64
		if err := tx.Model(&InventoryModel{}).
			Where("player_id = ? AND item_id = ?", playerID, itemID).
			Count(&ownedCount).Error; err != nil {
			return fmt.Errorf("failed to check existing inventory: %w", err)
		}
		if ownedCount > 0 {
			return domain.ErrItemAlreadyOwned
		}

		if player.Tobycoin < item.Price {
			return domain.ErrInsufficientFunds
		}

		if err := tx.Table("players").
			Where("player_id = ?", playerID).
			UpdateColumn("tobycoin", gorm.Expr("tobycoin - ?", item.Price)).Error; err != nil {
			return fmt.Errorf("failed to deduct player tobycoin: %w", err)
		}

		entry := &InventoryModel{
			InventoryID: uuid.New(),
			PlayerID:    playerID,
			ItemID:      itemID,
			IsEquiped:   false,
		}
		if err := tx.Create(entry).Error; err != nil {
			return fmt.Errorf("failed to insert inventory entry: %w", err)
		}

		result = domain.PurchaseResult{
			InventoryID:       entry.InventoryID,
			ItemID:            item.ItemID,
			ItemName:          item.ItemName,
			RemainingTobycoin: player.Tobycoin - item.Price,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// SetEquipStatus equipa o desequipa un item del inventario y sincroniza avatar_path si aplica.
func (r *PostgresInventoryRepository) SetEquipStatus(ctx context.Context, playerID, itemID uuid.UUID, equip bool) (*domain.EquipResult, error) {
	var result domain.EquipResult

	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var lockedPlayer struct {
			PlayerID   uuid.UUID `gorm:"column:player_id"`
			AvatarPath string    `gorm:"column:avatar_path"`
		}
		if err := tx.Table("players").
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("player_id, avatar_path").
			Where("player_id = ?", playerID).
			Take(&lockedPlayer).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrPlayerNotFound
			}
			return fmt.Errorf("failed to lock player row: %w", err)
		}

		var row struct {
			InventoryID   uuid.UUID      `gorm:"column:inventory_id"`
			ItemID        uuid.UUID      `gorm:"column:item_id"`
			CategoriaSlug string         `gorm:"column:categoria_slug"`
			Metadata      datatypes.JSON `gorm:"column:metadata"`
		}
		err := tx.Table("inventories inv").
			Select("inv.inventory_id, inv.item_id, i.categoria_slug, i.metadata").
			Joins("JOIN items i ON i.item_id = inv.item_id").
			Where("inv.player_id = ? AND inv.item_id = ?", playerID, itemID).
			Take(&row).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return domain.ErrInventoryItemNotFound
			}
			return fmt.Errorf("failed to load inventory item: %w", err)
		}

		if equip {
			if err := tx.Exec(`
				UPDATE inventories
				SET is_equiped = FALSE
				WHERE player_id = ?
				  AND item_id <> ?
				  AND item_id IN (SELECT item_id FROM items WHERE categoria_slug = ?)
			`, playerID, itemID, row.CategoriaSlug).Error; err != nil {
				return fmt.Errorf("failed to unequip other items in category: %w", err)
			}
		}

		var avatarPath string
		if row.CategoriaSlug == "avatar" {
			meta, err := database.JSONBToMap(row.Metadata)
			if err != nil {
				return fmt.Errorf("failed to parse avatar metadata: %w", err)
			}
			rawPath, _ := meta["asset_path"].(string)
			if equip && rawPath != "" {
				avatarPath = rawPath
				if err := tx.Table("players").
					Where("player_id = ?", playerID).
					Update("avatar_path", avatarPath).Error; err != nil {
					return fmt.Errorf("failed to update player avatar_path: %w", err)
				}
			} else if !equip && rawPath != "" && lockedPlayer.AvatarPath == rawPath {
				avatarPath = "default_avatar.png"
				if err := tx.Table("players").
					Where("player_id = ?", playerID).
					Update("avatar_path", avatarPath).Error; err != nil {
					return fmt.Errorf("failed to reset player avatar_path: %w", err)
				}
			}
		}

		if err := tx.Model(&InventoryModel{}).
			Where("inventory_id = ?", row.InventoryID).
			Update("is_equiped", equip).Error; err != nil {
			return fmt.Errorf("failed to update inventory equip status: %w", err)
		}

		result = domain.EquipResult{
			InventoryID: row.InventoryID,
			ItemID:      row.ItemID,
			IsEquipped:  equip,
			AvatarPath:  avatarPath,
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	return &result, nil
}

// PlayerOwnsAvatar verifica si el jugador posee en su inventario un avatar cuyo metadata.asset_path coincida.
func (r *PostgresInventoryRepository) PlayerOwnsAvatar(ctx context.Context, playerID uuid.UUID, assetPath string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Table("inventories inv").
		Joins("JOIN items i ON i.item_id = inv.item_id").
		Where("inv.player_id = ? AND i.categoria_slug = 'avatar' AND i.metadata->>'asset_path' = ?", playerID, assetPath).
		Count(&count).Error
	if err != nil {
		return false, fmt.Errorf("failed to verify avatar ownership: %w", err)
	}
	return count > 0, nil
}
