package handler

import (
	"errors"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/economy/application"
	"github.com/toby-minigames/server/internal/modules/economy/handler/dto"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/middleware"
	"github.com/toby-minigames/server/internal/shared/response"
)

// EconomyHandler expone los endpoints HTTP de tienda virtual e inventario.
type EconomyHandler struct {
	service *application.EconomyService
}

// NewEconomyHandler crea una nueva instancia de EconomyHandler.
func NewEconomyHandler(service *application.EconomyService) *EconomyHandler {
	return &EconomyHandler{service: service}
}

// RegisterRoutes registra las rutas de tienda e inventario bajo /api/v1.
func (h *EconomyHandler) RegisterRoutes(rg *gin.RouterGroup, authMW, playerOnlyMW gin.HandlerFunc) {
	rg.GET("/store/items", h.ListStoreItems)
	rg.POST("/store/purchase", authMW, playerOnlyMW, middleware.NewRateLimitMiddleware(10, time.Minute), h.PurchaseItem)
	rg.GET("/users/me/inventory", authMW, playerOnlyMW, h.ListMyInventory)
	rg.PATCH("/users/me/inventory/:item_id/equip", authMW, playerOnlyMW, h.EquipItem)
}

// ListStoreItems maneja GET /api/v1/store/items con filtro opcional ?category=<categoria_slug>.
func (h *EconomyHandler) ListStoreItems(c *gin.Context) {
	items, err := h.service.ListStoreItems(c.Request.Context(), c.Query("category"))
	if err != nil {
		response.Error(c, err)
		return
	}

	out := make([]dto.StoreItemResponse, len(items))
	for i, item := range items {
		out[i] = dto.FromDomainItem(item)
	}

	response.Success(c, http.StatusOK, gin.H{"items": out}, "Store items retrieved successfully")
}

// ListMyInventory maneja GET /api/v1/users/me/inventory para jugadores registrados.
func (h *EconomyHandler) ListMyInventory(c *gin.Context) {
	playerID, ok := extractPlayerID(c)
	if !ok {
		return
	}

	items, err := h.service.ListPlayerInventory(c.Request.Context(), playerID)
	if err != nil {
		response.Error(c, err)
		return
	}

	out := make([]dto.InventoryItemResponse, len(items))
	for i, item := range items {
		out[i] = dto.FromDomainInventoryItem(item)
	}

	response.Success(c, http.StatusOK, gin.H{"items": out}, "Player inventory retrieved successfully")
}

// PurchaseItem maneja POST /api/v1/store/purchase para jugadores registrados.
func (h *EconomyHandler) PurchaseItem(c *gin.Context) {
	playerID, ok := extractPlayerID(c)
	if !ok {
		return
	}

	var req dto.PurchaseItemRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
		return
	}

	itemID, err := uuid.Parse(req.ItemID)
	if err != nil {
		response.Error(c, appErrors.Validation("invalid item_id UUID", err.Error()))
		return
	}

	res, err := h.service.PurchaseItem(c.Request.Context(), playerID, itemID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusCreated, dto.FromPurchaseResult(res), "Item purchased successfully")
}

// EquipItem maneja PATCH /api/v1/users/me/inventory/:item_id/equip para jugadores registrados.
func (h *EconomyHandler) EquipItem(c *gin.Context) {
	playerID, ok := extractPlayerID(c)
	if !ok {
		return
	}

	itemID, err := uuid.Parse(c.Param("item_id"))
	if err != nil {
		response.Error(c, appErrors.Validation("invalid item_id UUID", err.Error()))
		return
	}

	var req dto.EquipItemRequest
	if c.Request.ContentLength > 0 {
		if err := c.ShouldBindJSON(&req); err != nil && !errors.Is(err, io.EOF) {
			response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
			return
		}
	}

	equip := true
	if req.Equip != nil {
		equip = *req.Equip
	}

	res, err := h.service.EquipItem(c.Request.Context(), playerID, itemID, equip)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromEquipResult(res), "Inventory item updated successfully")
}

func extractPlayerID(c *gin.Context) (uuid.UUID, bool) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Error(c, appErrors.Unauthorized("missing authentication claims"))
		return uuid.Nil, false
	}

	playerID, err := uuid.Parse(claims.Subject)
	if err != nil {
		response.Error(c, appErrors.Unauthorized("invalid player subject in token"))
		return uuid.Nil, false
	}
	return playerID, true
}
