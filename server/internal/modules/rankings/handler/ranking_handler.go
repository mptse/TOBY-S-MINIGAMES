package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/toby-minigames/server/internal/modules/rankings/application"
	"github.com/toby-minigames/server/internal/modules/rankings/handler/dto"
	"github.com/toby-minigames/server/internal/shared/response"
)

// RankingHandler expone los endpoints HTTP publicos de tablas de clasificacion.
type RankingHandler struct {
	service *application.RankingService
}

// NewRankingHandler crea una nueva instancia de RankingHandler.
func NewRankingHandler(service *application.RankingService) *RankingHandler {
	return &RankingHandler{service: service}
}

// RegisterRoutes registra las rutas publicas de rankings bajo /rankings.
func (h *RankingHandler) RegisterRoutes(rg *gin.RouterGroup) {
	rankingsGroup := rg.Group("/rankings")
	rankingsGroup.GET("", h.GetGlobal)
	rankingsGroup.GET("/:slug", h.GetByGame)
}

// GetGlobal maneja GET /api/v1/rankings.
func (h *RankingHandler) GetGlobal(c *gin.Context) {
	rawPeriod := c.DefaultQuery("period", "all")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	period, entries, err := h.service.GetGlobal(c.Request.Context(), rawPeriod, limit)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{
		"period":   string(period),
		"rankings": dto.FromDomainRankingEntries(entries),
	}, "Global rankings retrieved successfully")
}

// GetByGame maneja GET /api/v1/rankings/:slug.
func (h *RankingHandler) GetByGame(c *gin.Context) {
	slug := c.Param("slug")
	rawPeriod := c.DefaultQuery("period", "all")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	period, entries, err := h.service.GetByGame(c.Request.Context(), slug, rawPeriod, limit)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{
		"game_slug": slug,
		"period":    string(period),
		"rankings":  dto.FromDomainRankingEntries(entries),
	}, "Game rankings retrieved successfully")
}
