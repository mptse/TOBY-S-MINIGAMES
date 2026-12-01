package application

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/toby-minigames/server/internal/modules/users/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/storage"
)

const MaxAvatarBytes int64 = 2 * 1024 * 1024

var allowedAvatarMIMEs = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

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
	if file == nil || size <= 0 {
		return nil, appErrors.Validation("invalid avatar file", "file must not be empty")
	}
	if size > MaxAvatarBytes {
		return nil, appErrors.Validation("avatar exceeds maximum size", "maximum allowed size is 2MB")
	}

	head := make([]byte, 512)
	n, readErr := io.ReadFull(file, head)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return nil, appErrors.Internal("failed to read avatar header")
	}
	head = head[:n]

	mimeType := http.DetectContentType(head)
	ext, ok := allowedAvatarMIMEs[mimeType]
	if !ok {
		return nil, appErrors.Validation("unsupported avatar format", "allowed formats: png, jpeg, webp")
	}

	player, err := s.playerRepo.FindByID(ctx, playerID)
	if err != nil {
		if errors.Is(err, domain.ErrPlayerNotFound) {
			return nil, appErrors.NotFound("player not found")
		}
		return nil, appErrors.Internal("failed to fetch player")
	}

	blobPath := fmt.Sprintf("avatars/%s-%d%s", playerID.String(), time.Now().UTC().UnixMilli(), ext)
	info, err := s.blobStorage.Put(ctx, blobPath, io.MultiReader(bytes.NewReader(head), file), &storage.PutOptions{
		ContentType: mimeType,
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

	if err := s.playerRepo.Update(ctx, player); err != nil {
		_ = s.blobStorage.Delete(ctx, info.Path)
		return nil, appErrors.Internal("failed to update player avatar")
	}

	if oldRelPath := extractAvatarBlobPath(oldAvatar); oldRelPath != "" && oldRelPath != info.Path {
		_ = s.blobStorage.Delete(ctx, oldRelPath)
	}

	return player, nil
}

func extractAvatarBlobPath(avatarPath string) string {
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
