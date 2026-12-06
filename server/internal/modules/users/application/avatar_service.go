package application

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/users/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/storage"
)

const MaxAvatarBytes int64 = 2 * 1024 * 1024

// AvatarService gestiona la subida y actualizacion de avatares de jugador.
type AvatarService struct {
	playerRepo  domain.PlayerRepository
	blobStorage storage.BlobStorage
}

// NewAvatarService crea una nueva instancia de AvatarService.
func NewAvatarService(playerRepo domain.PlayerRepository, blobStorage storage.BlobStorage) *AvatarService {
	return &AvatarService{
		playerRepo:  playerRepo,
		blobStorage: blobStorage,
	}
}

// UploadAvatar valida la imagen, la almacena en BlobStorage y actualiza el avatar del jugador.
func (s *AvatarService) UploadAvatar(ctx context.Context, playerID uuid.UUID, file io.Reader, size int64) (*domain.Player, error) {
	if s.blobStorage == nil {
		return nil, appErrors.Internal("storage service is not configured")
	}

	img, err := storage.ReadAndValidateImage(file, size, MaxAvatarBytes)
	if err != nil {
		var valErr *storage.ErrImageValidation
		if errors.As(err, &valErr) {
			return nil, appErrors.Validation(valErr.Message, valErr.Detail)
		}
		return nil, appErrors.Internal("failed to read avatar stream")
	}

	player, err := s.playerRepo.FindByID(ctx, playerID)
	if err != nil {
		if errors.Is(err, domain.ErrPlayerNotFound) {
			return nil, appErrors.NotFound("player not found")
		}
		return nil, appErrors.Internal("failed to fetch player")
	}

	blobPath := fmt.Sprintf("avatars/%s-%d%s", playerID.String(), time.Now().UTC().UnixMilli(), img.Extension)
	info, err := s.blobStorage.Put(ctx, blobPath, bytes.NewReader(img.Data), &storage.PutOptions{
		ContentType: img.ContentType,
		Metadata: map[string]string{
			"player_id": playerID.String(),
		},
	})
	if err != nil {
		return nil, appErrors.Internal("failed to store avatar")
	}

	oldAvatar := player.AvatarPath
	player.AvatarPath = info.URL
	if player.AvatarPath == "" {
		player.AvatarPath = info.Path
	}

	if err := s.playerRepo.UpdateFields(ctx, player.ID, domain.PlayerPatch{AvatarPath: &player.AvatarPath}); err != nil {
		cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = s.blobStorage.Delete(cleanCtx, info.Path)
		return nil, appErrors.Internal("failed to update player avatar")
	}

	if oldRelPath := ExtractAvatarBlobPath(oldAvatar); oldRelPath != "" && oldRelPath != info.Path {
		_ = s.blobStorage.Delete(ctx, oldRelPath)
	}

	return player, nil
}

// ExtractAvatarBlobPath extrae la clave relativa del blob si el avatar fue subido a storage.
func ExtractAvatarBlobPath(avatarPath string) string {
	if avatarPath == "" || avatarPath == "default_avatar.png" {
		return ""
	}
	if strings.HasPrefix(avatarPath, "avatars/") {
		return avatarPath
	}
	if idx := strings.Index(avatarPath, "/avatars/"); idx != -1 {
		return strings.TrimPrefix(avatarPath[idx:], "/")
	}
	return ""
}
