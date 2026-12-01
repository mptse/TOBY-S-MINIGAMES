package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/toby-minigames/server/internal/modules/games/application"
	"github.com/toby-minigames/server/internal/modules/games/handler/dto"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/response"
)

// GameAssetsHandler expone los endpoints administrativos para subir miniaturas y bundles de minijuegos.
type GameAssetsHandler struct {
	service *application.GameAssetsService
}

// NewGameAssetsHandler crea una nueva instancia de GameAssetsHandler.
func NewGameAssetsHandler(service *application.GameAssetsService) *GameAssetsHandler {
	return &GameAssetsHandler{service: service}
}

// RegisterAdminRoutes registra POST /admin/games/:slug/thumbnail y /bundle bajo /api/v1.
func (h *GameAssetsHandler) RegisterAdminRoutes(rg *gin.RouterGroup, authMW, adminOnlyMW gin.HandlerFunc) {
	adminGroup := rg.Group("/admin/games")
	adminGroup.Use(authMW, adminOnlyMW)
	adminGroup.POST("/:slug/thumbnail", h.UploadThumbnail)
	adminGroup.POST("/:slug/bundle", h.UploadBundle)
}

// UploadThumbnail maneja POST /api/v1/admin/games/:slug/thumbnail.
func (h *GameAssetsHandler) UploadThumbnail(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, application.MaxThumbnailBytes+64*1024)

	header, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(c, appErrors.Validation("thumbnail exceeds maximum size", "maximum allowed size is 2MB"))
			return
		}
		response.Error(c, appErrors.Validation("thumbnail file is required", err.Error()))
		return
	}

	file, err := header.Open()
	if err != nil {
		response.Error(c, appErrors.Internal("failed to open uploaded thumbnail"))
		return
	}
	defer func() {
		_ = file.Close()
	}()

	game, err := h.service.UploadThumbnail(c.Request.Context(), c.Param("slug"), file, header.Size)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromDomainGameDetail(game), "Game thumbnail uploaded successfully")
}

// UploadBundle maneja POST /api/v1/admin/games/:slug/bundle.
func (h *GameAssetsHandler) UploadBundle(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, application.MaxBundleZipBytes+64*1024)

	header, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(c, appErrors.Validation("bundle exceeds maximum size", "maximum allowed zip size is 5MB"))
			return
		}
		response.Error(c, appErrors.Validation("bundle zip file is required", err.Error()))
		return
	}

	file, err := header.Open()
	if err != nil {
		response.Error(c, appErrors.Internal("failed to open uploaded bundle"))
		return
	}
	defer func() {
		_ = file.Close()
	}()

	game, err := h.service.UploadBundle(c.Request.Context(), c.Param("slug"), file, header.Size)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromDomainGameDetail(game), "Game bundle uploaded successfully")
}
