package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/users/application"
	"github.com/toby-minigames/server/internal/modules/users/handler/dto"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/middleware"
	"github.com/toby-minigames/server/internal/shared/response"
)

// UserHandler expone los endpoints HTTP protegidos del modulo users.
type UserHandler struct {
	service *application.UserService
}

// NewUserHandler crea una nueva instancia de UserHandler.
func NewUserHandler(service *application.UserService) *UserHandler {
	return &UserHandler{service: service}
}

// RegisterRoutes registra las rutas protegidas de usuario bajo /users.
func (h *UserHandler) RegisterRoutes(rg *gin.RouterGroup, authMW, playerOnlyMW gin.HandlerFunc) {
	usersGroup := rg.Group("/users")
	usersGroup.Use(authMW, playerOnlyMW)
	usersGroup.GET("/me", h.GetMe)
	usersGroup.PATCH("/me", h.UpdateMe)
	usersGroup.GET("/me/games/:slug", h.GetMyGameProfile)
}

// RegisterAdminRoutes registra las rutas administrativas de jugadores bajo /admin/players.
func (h *UserHandler) RegisterAdminRoutes(rg *gin.RouterGroup, authMW, adminOnlyMW gin.HandlerFunc) {
	adminGroup := rg.Group("/admin/players")
	adminGroup.Use(authMW, adminOnlyMW)
	adminGroup.GET("", h.ListPlayers)
	adminGroup.PATCH("/:id/role", h.UpdatePlayerRole)
}

func parsePlayerID(c *gin.Context) (uuid.UUID, bool) {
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

// GetMe maneja GET /api/v1/users/me.
func (h *UserHandler) GetMe(c *gin.Context) {
	playerID, ok := parsePlayerID(c)
	if !ok {
		return
	}

	player, err := h.service.GetProfile(c.Request.Context(), playerID)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromDomainPlayer(player), "Player profile retrieved successfully")
}

// UpdateMe maneja PATCH /api/v1/users/me.
func (h *UserHandler) UpdateMe(c *gin.Context) {
	playerID, ok := parsePlayerID(c)
	if !ok {
		return
	}

	var req dto.UpdateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
		return
	}

	player, err := h.service.UpdateProfile(c.Request.Context(), playerID, req.Nickname, req.Bio, req.AvatarPath)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromDomainPlayer(player), "Player profile updated successfully")
}

// GetMyGameProfile maneja GET /api/v1/users/me/games/:slug.
func (h *UserHandler) GetMyGameProfile(c *gin.Context) {
	playerID, ok := parsePlayerID(c)
	if !ok {
		return
	}

	slug := c.Param("slug")
	profile, err := h.service.GetGameProfile(c.Request.Context(), playerID, slug)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromDomainGameProfile(profile), "Game profile retrieved successfully")
}

// UpdatePlayerRole maneja PATCH /api/v1/admin/players/:id/role.
func (h *UserHandler) UpdatePlayerRole(c *gin.Context) {
	targetID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, appErrors.Validation("invalid player id format", err.Error()))
		return
	}

	var req dto.UpdatePlayerRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
		return
	}

	player, err := h.service.UpdateRole(c.Request.Context(), targetID, req.Role)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromDomainPlayer(player), "Player role updated successfully")
}

// ListPlayers maneja GET /api/v1/admin/players.
func (h *UserHandler) ListPlayers(c *gin.Context) {
	limit, offset, ok := parseAdminPlayerPagination(c)
	if !ok {
		return
	}

	result, err := h.service.ListPlayers(c.Request.Context(), c.Query("search"), c.Query("role"), limit, offset)
	if err != nil {
		response.Error(c, err)
		return
	}

	players := make([]dto.AdminPlayerItemResponse, len(result.Players))
	for i, player := range result.Players {
		players[i] = dto.FromDomainAdminPlayer(player)
	}
	response.Success(c, http.StatusOK, gin.H{
		"players":     players,
		"total_count": result.TotalCount,
		"limit":       limit,
		"offset":      offset,
	}, "Players retrieved successfully")
}

func parseAdminPlayerPagination(c *gin.Context) (int, int, bool) {
	limit, offset := 20, 0
	if raw := c.Query("limit"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 || value > 100 {
			response.Error(c, appErrors.Validation("limit must be an integer between 1 and 100", nil))
			return 0, 0, false
		}
		limit = value
	}
	if raw := c.Query("offset"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 0 {
			response.Error(c, appErrors.Validation("offset must be a non-negative integer", nil))
			return 0, 0, false
		}
		offset = value
	}
	return limit, offset, true
}
