package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/reports/application"
	"github.com/toby-minigames/server/internal/modules/reports/handler/dto"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/middleware"
	"github.com/toby-minigames/server/internal/shared/response"
)

// ReportHandler expone los endpoints HTTP de reportes para jugadores y moderadores/admins.
type ReportHandler struct {
	service *application.ReportService
}

// NewReportHandler crea una nueva instancia de ReportHandler.
func NewReportHandler(service *application.ReportService) *ReportHandler {
	return &ReportHandler{service: service}
}

// RegisterRoutes registra rutas de reportes para jugadores autenticados.
func (h *ReportHandler) RegisterRoutes(rg *gin.RouterGroup, authMW, playerOnlyMW gin.HandlerFunc) {
	rg.POST("/reports", authMW, playerOnlyMW, middleware.NewRateLimitMiddleware(5, time.Hour), h.Create)
	rg.GET("/users/me/reports", authMW, playerOnlyMW, h.ListMine)
}

// RegisterAdminRoutes registra rutas administrativas de reportes bajo /admin/reports.
func (h *ReportHandler) RegisterAdminRoutes(rg *gin.RouterGroup, authMW, modOrAdminMW gin.HandlerFunc) {
	adminGroup := rg.Group("/admin/reports")
	adminGroup.Use(authMW, modOrAdminMW)
	adminGroup.GET("", h.ListAll)
	adminGroup.PATCH("/:id/status", h.UpdateStatus)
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

// Create maneja POST /api/v1/reports.
func (h *ReportHandler) Create(c *gin.Context) {
	playerID, ok := parsePlayerID(c)
	if !ok {
		return
	}

	var req dto.CreateReportRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
		return
	}

	report, err := h.service.CreateReport(c.Request.Context(), playerID, req.GameSlug, req.Description)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusCreated, dto.FromDomainReport(report), "Report submitted successfully")
}

// ListMine maneja GET /api/v1/users/me/reports.
func (h *ReportHandler) ListMine(c *gin.Context) {
	playerID, ok := parsePlayerID(c)
	if !ok {
		return
	}

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	reports, err := h.service.ListMyReports(c.Request.Context(), playerID, limit, offset)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"reports": dto.FromDomainReportList(reports)}, "Player reports retrieved successfully")
}

// ListAll maneja GET /api/v1/admin/reports.
func (h *ReportHandler) ListAll(c *gin.Context) {
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "20"))
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))

	reports, err := h.service.ListReports(c.Request.Context(), c.Query("status"), limit, offset)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, gin.H{"reports": dto.FromDomainReportList(reports)}, "Reports retrieved successfully")
}

// UpdateStatus maneja PATCH /api/v1/admin/reports/:id/status.
func (h *ReportHandler) UpdateStatus(c *gin.Context) {
	reportID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		response.Error(c, appErrors.Validation("invalid report id format", err.Error()))
		return
	}

	var req dto.UpdateReportStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, appErrors.Validation("invalid request payload", err.Error()))
		return
	}

	updated, err := h.service.UpdateReportStatus(c.Request.Context(), reportID, req.Status)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromDomainReport(updated), "Report status updated successfully")
}
