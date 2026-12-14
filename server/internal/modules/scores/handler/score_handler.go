package handler

import (
	"net/http"
	"strconv"
	"time"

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
	rg.POST("/scores/sessions", authMW, middleware.NewRateLimitMiddleware(20, time.Minute), h.StartSession)
	rg.POST("/scores", authMW, middleware.NewRateLimitMiddleware(30, time.Minute), h.RecordScore)
	rg.GET("/users/me/matches", authMW, playerOnlyMW, h.ListMyMatches)
}

// StartSession maneja POST /api/v1/scores/sessions para emitir un match_token firmado.
func (h *ScoreHandler) StartSession(c *gin.Context) {
	claims, ok := middleware.GetClaims(c)
	if !ok {
		response.Error(c, appErrors.Unauthorized("missing authentication claims"))
		return
	}

	var req dto.StartMatchSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
		return
	}

	out, err := h.service.StartMatchSession(c.Request.Context(), claims.Subject, req.GameSlug, req.GameMode)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusCreated, dto.StartMatchSessionResponse{
		SessionID:  out.SessionID,
		MatchToken: out.MatchToken,
		GameSlug:   out.GameSlug,
		GameMode:   out.GameMode,
		IssuedAt:   out.IssuedAt,
		ExpiresAt:  out.ExpiresAt,
	}, "Match session started successfully")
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

	clientMatchID := req.ClientMatchID
	if clientMatchID == "" {
		clientMatchID = c.GetHeader("Idempotency-Key")
	}

	out, err := h.service.RecordScoreWithInput(c.Request.Context(), application.RecordScoreInput{
		PlayerID:        playerID,
		SubjectID:       claims.Subject,
		IsGuest:         claims.IsGuest,
		GameSlug:        req.GameSlug,
		GameMode:        req.GameMode,
		Score:           req.Score,
		DurationSeconds: req.DurationSeconds,
		GameData:        req.GameData,
		MatchToken:      req.MatchToken,
		ClientMatchID:   clientMatchID,
	})
	if err != nil {
		response.Error(c, err)
		return
	}

	status := http.StatusCreated
	msg := "Score recorded successfully"
	if !out.Persisted {
		status = http.StatusOK
		msg = "Guest score simulated (not persisted)"
	} else if out.IdempotentReplay {
		status = http.StatusOK
		msg = "Score already recorded for this session"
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
