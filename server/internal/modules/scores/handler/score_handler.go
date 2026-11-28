package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/scores/application"
	scoresDomain "github.com/toby-minigames/server/internal/modules/scores/domain"
	"github.com/toby-minigames/server/internal/modules/scores/handler/dto"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/middleware"
	"github.com/toby-minigames/server/internal/shared/response"
)

// ScoreHandler expone los endpoints HTTP de puntajes e historial de partidas.
type ScoreHandler struct {
	service *application.ScoreService
}

// NewScoreHandler crea una nueva instancia de ScoreHandler.
func NewScoreHandler(service *application.ScoreService) *ScoreHandler {
	return &ScoreHandler{service: service}
}

// RegisterRoutes registra las rutas de puntajes bajo /api/v1.
func (h *ScoreHandler) RegisterRoutes(rg *gin.RouterGroup, authMW, playerOnlyMW gin.HandlerFunc) {
	rg.POST("/scores", authMW, h.RecordScore)
	rg.GET("/users/me/matches", authMW, playerOnlyMW, h.ListMyMatches)
}

// RecordScore maneja POST /api/v1/scores para jugadores registrados e invitados.
func (h *ScoreHandler) RecordScore(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Error(c, appErrors.Unauthorized("missing authentication claims"))
		return
	}

	var req dto.RecordScoreRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
		return
	}

	playerID := uuid.Nil
	if !claims.IsGuest {
		parsed, err := uuid.Parse(claims.Subject)
		if err != nil {
			response.Error(c, appErrors.Unauthorized("invalid player subject in token"))
			return
		}
		playerID = parsed
	}

	out, err := h.service.RecordScore(
		c.Request.Context(),
		playerID,
		claims.IsGuest,
		req.GameSlug,
		req.GameMode,
		req.Score,
		req.GameData,
	)
	if err != nil {
		response.Error(c, err)
		return
	}

	status := http.StatusCreated
	msg := "Score recorded successfully"
	if !out.Persisted {
		status = http.StatusOK
		msg = "Guest score simulated (not persisted)"
	}

	response.Success(c, status, dto.FromRecordScoreOutput(out), msg)
}

// ListMyMatches maneja GET /api/v1/users/me/matches con filtros opcionales ?game= y ?mode=.
func (h *ScoreHandler) ListMyMatches(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Error(c, appErrors.Unauthorized("missing authentication claims"))
		return
	}

	playerID, err := uuid.Parse(claims.Subject)
	if err != nil {
		response.Error(c, appErrors.Unauthorized("invalid player subject in token"))
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	filter := scoresDomain.MatchFilter{
		GameSlug: c.Query("game"),
		GameMode: c.Query("mode"),
		Limit:    limit,
		Offset:   offset,
	}

	matches, err := h.service.ListMyMatches(c.Request.Context(), playerID, filter)
	if err != nil {
		response.Error(c, err)
		return
	}

	items := make([]dto.MatchHistoryResponse, len(matches))
	for i, m := range matches {
		items[i] = dto.FromDomainMatchHistory(m)
	}

	response.Success(c, http.StatusOK, gin.H{"matches": items}, "Match history retrieved successfully")
}
