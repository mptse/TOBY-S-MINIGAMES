package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/reviews/application"
	"github.com/toby-minigames/server/internal/modules/reviews/handler/dto"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/middleware"
	"github.com/toby-minigames/server/internal/shared/response"
)

// ReviewHandler expone los endpoints HTTP de resenas y moderacion.
type ReviewHandler struct {
	service *application.ReviewService
}

// NewReviewHandler crea una nueva instancia de ReviewHandler.
func NewReviewHandler(service *application.ReviewService) *ReviewHandler {
	return &ReviewHandler{service: service}
}

// RegisterRoutes registra rutas publicas y de jugadores para resenas.
func (h *ReviewHandler) RegisterRoutes(rg *gin.RouterGroup, authMW, playerOnlyMW gin.HandlerFunc) {
	rg.GET("/games/:slug/reviews", h.ListByGame)
	rg.POST("/games/:slug/reviews", authMW, playerOnlyMW, middleware.NewRateLimitMiddleware(5, time.Hour), h.Create)

	reviewsGroup := rg.Group("/reviews")
	reviewsGroup.Use(authMW, playerOnlyMW)
	reviewsGroup.PATCH("/:id", h.Update)
	reviewsGroup.DELETE("/:id", h.DeleteOwn)
}

// RegisterAdminRoutes registra rutas de moderacion de resenas bajo /admin/reviews.
func (h *ReviewHandler) RegisterAdminRoutes(rg *gin.RouterGroup, authMW, modOrAdminMW gin.HandlerFunc) {
	adminGroup := rg.Group("/admin/reviews")
	adminGroup.Use(authMW, modOrAdminMW)
	adminGroup.GET("", h.ListForModeration)
	adminGroup.DELETE("/:id", h.DeleteByModerator)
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

// ListByGame maneja GET /api/v1/games/:slug/reviews.
func (h *ReviewHandler) ListByGame(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	res, err := h.service.ListGameReviews(c.Request.Context(), c.Param("slug"), limit, offset)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{
		"average_rating": res.AverageRating,
		"total_count":    res.TotalCount,
		"reviews":        dto.FromDomainReviewList(res.Reviews),
	}, "Game reviews retrieved successfully")
}

// ListForModeration maneja GET /api/v1/admin/reviews.
func (h *ReviewHandler) ListForModeration(c *gin.Context) {
	limit, offset, ok := parseAdminReviewPagination(c)
	if !ok {
		return
	}

	var gameID *int
	if raw := c.Query("game_id"); raw != "" {
		value, err := strconv.Atoi(raw)
		if err != nil || value < 1 {
			response.Error(c, appErrors.Validation("game_id must be a positive integer", nil))
			return
		}
		gameID = &value
	}

	result, err := h.service.ListForModeration(c.Request.Context(), gameID, limit, offset)
	if err != nil {
		response.Error(c, err)
		return
	}
	response.Success(c, http.StatusOK, gin.H{
		"reviews":     dto.FromDomainAdminReviewList(result.Reviews),
		"total_count": result.TotalCount,
		"limit":       limit,
		"offset":      offset,
	}, "Reviews retrieved for moderation")
}

func parseAdminReviewPagination(c *gin.Context) (int, int, bool) {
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

// Create maneja POST /api/v1/games/:slug/reviews.
func (h *ReviewHandler) Create(c *gin.Context) {
	playerID, ok := parsePlayerID(c)
	if !ok {
		return
	}

	var req dto.CreateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
		return
	}

	review, err := h.service.CreateReview(c.Request.Context(), playerID, c.Param("slug"), req.Rating, req.Comment)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusCreated, dto.FromDomainReview(review), "Review created successfully")
}

// Update maneja PATCH /api/v1/reviews/:id.
func (h *ReviewHandler) Update(c *gin.Context) {
	playerID, ok := parsePlayerID(c)
	if !ok {
		return
	}

	reviewID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, appErrors.Validation("invalid review id format", err.Error()))
		return
	}

	var req dto.UpdateReviewRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
		return
	}

	review, err := h.service.UpdateReview(c.Request.Context(), playerID, reviewID, req.Rating, req.Comment)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromDomainReview(review), "Review updated successfully")
}

// DeleteOwn maneja DELETE /api/v1/reviews/:id.
func (h *ReviewHandler) DeleteOwn(c *gin.Context) {
	playerID, ok := parsePlayerID(c)
	if !ok {
		return
	}

	reviewID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, appErrors.Validation("invalid review id format", err.Error()))
		return
	}

	if err := h.service.DeleteOwnReview(c.Request.Context(), playerID, reviewID); err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"deleted": true}, "Review deleted successfully")
}

// DeleteByModerator maneja DELETE /api/v1/admin/reviews/:id.
func (h *ReviewHandler) DeleteByModerator(c *gin.Context) {
	reviewID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, appErrors.Validation("invalid review id format", err.Error()))
		return
	}

	if err := h.service.DeleteReviewByModerator(c.Request.Context(), reviewID); err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"deleted": true}, "Review removed by moderator")
}
