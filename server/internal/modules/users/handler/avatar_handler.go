package handler

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/toby-minigames/server/internal/modules/users/application"
	"github.com/toby-minigames/server/internal/modules/users/handler/dto"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/response"
)

// AvatarHandler expone el endpoint HTTP para subir el avatar del jugador autenticado.
type AvatarHandler struct {
	service *application.AvatarService
}

// NewAvatarHandler crea una nueva instancia de AvatarHandler.
func NewAvatarHandler(service *application.AvatarService) *AvatarHandler {
	return &AvatarHandler{service: service}
}

// RegisterRoutes registra POST /users/me/avatar bajo el grupo /api/v1.
func (h *AvatarHandler) RegisterRoutes(rg *gin.RouterGroup, authMW, playerOnlyMW gin.HandlerFunc) {
	usersGroup := rg.Group("/users")
	usersGroup.Use(authMW, playerOnlyMW)
	usersGroup.POST("/me/avatar", h.UploadAvatar)
}

// UploadAvatar maneja POST /api/v1/users/me/avatar.
func (h *AvatarHandler) UploadAvatar(c *gin.Context) {
	playerID, ok := parsePlayerID(c)
	if !ok {
		return
	}

	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, application.MaxAvatarBytes+64*1024)

	header, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			response.Error(c, appErrors.Validation("avatar exceeds maximum size", "maximum allowed size is 2MB"))
			return
		}
		response.Error(c, appErrors.Validation("avatar file is required", err.Error()))
		return
	}

	file, err := header.Open()
	if err != nil {
		response.Error(c, appErrors.Internal("failed to open uploaded avatar"))
		return
	}
	defer func() {
		_ = file.Close()
	}()

	player, err := h.service.UploadAvatar(c.Request.Context(), playerID, file, header.Size)
	if err != nil {
		response.Error(c, err)
		return
	}

	response.Success(c, http.StatusOK, dto.FromDomainPlayer(player), "Avatar uploaded successfully")
}
