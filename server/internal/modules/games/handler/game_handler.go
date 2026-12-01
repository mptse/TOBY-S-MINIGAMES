package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/toby-minigames/server/internal/modules/games/application"
	"github.com/toby-minigames/server/internal/modules/games/handler/dto"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/response"
)

// GameHandler expone los endpoints HTTP publicos del catalogo de minijuegos.
type GameHandler struct {
	service *application.GameService
}

// NewGameHandler crea una nueva instancia de GameHandler.
func NewGameHandler(service *application.GameService) *GameHandler {
	return &GameHandler{service: service}
}

// RegisterRoutes registra las rutas publicas de juegos y categorias bajo /api/v1.
func (h *GameHandler) RegisterRoutes(rg *gin.RouterGroup) {
	gamesGroup := rg.Group("/games")
	gamesGroup.GET("", h.List)
	gamesGroup.GET("/:slug", h.GetBySlug)

	rg.GET("/categories", h.ListCategories)
}

// RegisterAdminRoutes registra las rutas administrativas del catalogo bajo /admin/games.
func (h *GameHandler) RegisterAdminRoutes(rg *gin.RouterGroup, authMW, adminOnlyMW gin.HandlerFunc) {
	adminGroup := rg.Group("/admin/games")
	adminGroup.Use(authMW, adminOnlyMW)
	adminGroup.POST("", h.Create)
	adminGroup.PATCH("/:slug", h.Update)
}

// List maneja GET /api/v1/games.
func (h *GameHandler) List(c *gin.Context) {
	categorySlug := c.Query("category")
	games, err := h.service.ListGames(c.Request.Context(), categorySlug)
	if err != nil {
		response.Error(c, err)
		return
	}

	items := make([]dto.GameSummaryResponse, len(games))
	for i, g := range games {
		items[i] = dto.FromDomainGameSummary(g)
	}

	response.Success(c, http.StatusOK, gin.H{"games": items}, "Games retrieved successfully")
}

// GetBySlug maneja GET /api/v1/games/:slug.
func (h *GameHandler) GetBySlug(c *gin.Context) {
	slug := c.Param("slug")
	game, err := h.service.GetGameBySlug(c.Request.Context(), slug)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromDomainGameDetail(game), "Game detail retrieved successfully")
}

// ListCategories maneja GET /api/v1/categories.
func (h *GameHandler) ListCategories(c *gin.Context) {
	categories, err := h.service.ListCategories(c.Request.Context())
	if err != nil {
		response.Error(c, err)
		return
	}

	items := make([]dto.CategoryResponse, len(categories))
	for i, cat := range categories {
		items[i] = dto.FromDomainCategory(*cat)
	}

	response.Success(c, http.StatusOK, gin.H{"categories": items}, "Categories retrieved successfully")
}

// Create maneja POST /api/v1/admin/games.
func (h *GameHandler) Create(c *gin.Context) {
	var req dto.CreateGameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
		return
	}

	game, err := h.service.CreateGame(c.Request.Context(), req.Name, req.NameSlug, req.Description, req.ThumbnailSlug, req.IsActive)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusCreated, dto.FromDomainGameDetail(game), "Game created successfully")
}

// Update maneja PATCH /api/v1/admin/games/:slug.
func (h *GameHandler) Update(c *gin.Context) {
	var req dto.UpdateGameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
		return
	}

	game, err := h.service.UpdateGame(c.Request.Context(), c.Param("slug"), req.Name, req.Description, req.ThumbnailSlug, req.IsActive)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromDomainGameDetail(game), "Game updated successfully")
}
