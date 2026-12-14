package application

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	usersDomain "github.com/toby-minigames/server/internal/modules/users/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/storage"
)

const (
	MaxBioLength             = 500
	MaxAvatarPathLength      = 500
	DefaultAvatarPath        = "default_avatar.png"
	defaultAdminPlayersLimit = 20
	maxAdminPlayersLimit     = 100
	maxAdminPlayerSearch     = 100
)

// AvatarOwnershipChecker verifica si un jugador posee en su inventario un avatar de tienda.
type AvatarOwnershipChecker interface {
	PlayerOwnsAvatar(ctx context.Context, playerID uuid.UUID, assetPath string) (bool, error)
}

// UserService orquesta los casos de uso de perfil de jugador y subperfiles por minijuego.
type UserService struct {
	playerRepo    usersDomain.PlayerRepository
	profileRepo   usersDomain.GameProfileRepository
	gameRepo      gamesDomain.GameRepository
	avatarChecker AvatarOwnershipChecker
	blobStorage   storage.BlobStorage
}

// NewUserService crea una nueva instancia de UserService.
func NewUserService(
	playerRepo usersDomain.PlayerRepository,
	profileRepo usersDomain.GameProfileRepository,
	gameRepo gamesDomain.GameRepository,
) *UserService {
	return &UserService{
		playerRepo:  playerRepo,
		profileRepo: profileRepo,
		gameRepo:    gameRepo,
	}
}

// WithAvatarSecurity inyecta el verificador de propiedad de avatares y el storage para limpieza de blobs huerfanos.
func (s *UserService) WithAvatarSecurity(checker AvatarOwnershipChecker, blobStorage storage.BlobStorage) *UserService {
	s.avatarChecker = checker
	s.blobStorage = blobStorage
	return s
}

// GetProfile obtiene la cuenta del jugador autenticado por su UUID.
func (s *UserService) GetProfile(ctx context.Context, playerID uuid.UUID) (*usersDomain.Player, error) {
	player, err := s.playerRepo.FindByID(ctx, playerID)
	if err != nil {
		if errors.Is(err, usersDomain.ErrPlayerNotFound) {
			return nil, appErrors.NotFound("player not found")
		}
		return nil, appErrors.Internal("failed to fetch player profile")
	}
	return player, nil
}

// ListPlayers pagina jugadores para la administracion, sin exponer credenciales.
func (s *UserService) ListPlayers(ctx context.Context, search, rawRole string, limit, offset int) (*usersDomain.PlayerListResult, error) {
	search = strings.TrimSpace(search)
	if utf8.RuneCountInString(search) > maxAdminPlayerSearch {
		return nil, appErrors.Validation("search exceeds maximum length of 100 characters", nil)
	}

	if limit == 0 {
		limit = defaultAdminPlayersLimit
	}
	if limit < 1 || limit > maxAdminPlayersLimit {
		return nil, appErrors.Validation("limit must be between 1 and 100", nil)
	}
	if offset < 0 {
		return nil, appErrors.Validation("offset cannot be negative", nil)
	}

	var role *usersDomain.PlayerRole
	if rawRole != "" {
		parsedRole, err := usersDomain.ParsePlayerRole(rawRole)
		if err != nil {
			return nil, appErrors.Validation(err.Error(), nil)
		}
		role = &parsedRole
	}

	result, err := s.playerRepo.ListForAdmin(ctx, search, role, limit, offset)
	if err != nil {
		return nil, appErrors.Internal("failed to list players for administration")
	}
	return result, nil
}

// UpdateProfile actualiza parcialmente nickname, bio y/o avatar_path del jugador autenticado.
func (s *UserService) UpdateProfile(ctx context.Context, playerID uuid.UUID, nickname, bio, avatarPath *string) (*usersDomain.Player, error) {
	player, err := s.GetProfile(ctx, playerID)
	if err != nil {
		return nil, err
	}

	var patch usersDomain.PlayerPatch

	if nickname != nil {
		displayName, canonicalName, err := usersDomain.NormalizePlayerName(*nickname)
		if err != nil {
			return nil, appErrors.Validation(err.Error(), nil)
		}
		if err := usersDomain.ValidateRegisteredCanonical(canonicalName); err != nil {
			return nil, appErrors.Validation(err.Error(), nil)
		}
		if canonicalName != player.Nickname {
			exists, err := s.playerRepo.ExistsByNickname(ctx, canonicalName)
			if err != nil {
				return nil, appErrors.Internal("failed to verify nickname availability")
			}
			if exists {
				return nil, appErrors.Conflict("nickname is already taken")
			}
		}
		player.Nickname = canonicalName
		player.DisplayName = displayName
		patch.Nickname = &canonicalName
		patch.DisplayName = &displayName
	}

	if bio != nil {
		trimmedBio := strings.TrimSpace(*bio)
		if utf8.RuneCountInString(trimmedBio) > MaxBioLength {
			return nil, appErrors.Validation("bio exceeds maximum length of 500 characters", nil)
		}
		player.Bio = &trimmedBio
		patch.Bio = &trimmedBio
	}

	var oldUploadedAvatar string
	if avatarPath != nil {
		trimmedAvatar := strings.TrimSpace(*avatarPath)
		if trimmedAvatar == "" {
			return nil, appErrors.Validation("avatar_path cannot be empty", nil)
		}
		if len(trimmedAvatar) > MaxAvatarPathLength {
			return nil, appErrors.Validation("avatar_path exceeds maximum length", nil)
		}
		if hasUnsafeAvatarScheme(trimmedAvatar) {
			return nil, appErrors.Validation("invalid avatar_path scheme", nil)
		}

		if trimmedAvatar != player.AvatarPath && trimmedAvatar != DefaultAvatarPath {
			if s.avatarChecker == nil {
				return nil, appErrors.Forbidden("custom avatar_path cannot be assigned directly; use POST /users/me/avatar or equip an owned store avatar")
			}
			owns, err := s.avatarChecker.PlayerOwnsAvatar(ctx, playerID, trimmedAvatar)
			if err != nil {
				return nil, appErrors.Internal("failed to verify avatar ownership")
			}
			if !owns {
				return nil, appErrors.Forbidden("avatar_path must be default_avatar.png or an owned store avatar")
			}
		}

		if trimmedAvatar != player.AvatarPath {
			oldUploadedAvatar = ExtractAvatarBlobPath(player.AvatarPath)
		}
		player.AvatarPath = trimmedAvatar
		patch.AvatarPath = &trimmedAvatar
	}

	if !patch.IsEmpty() {
		if err := s.playerRepo.UpdateFields(ctx, player.ID, patch); err != nil {
			if errors.Is(err, usersDomain.ErrNicknameTaken) {
				return nil, appErrors.Conflict("nickname is already taken")
			}
			return nil, appErrors.Internal("failed to update player profile")
		}
	}

	if oldUploadedAvatar != "" && s.blobStorage != nil {
		_ = s.blobStorage.Delete(ctx, oldUploadedAvatar)
	}

	return player, nil
}

func hasUnsafeAvatarScheme(val string) bool {
	lower := strings.ToLower(val)
	return strings.HasPrefix(lower, "javascript:") ||
		strings.HasPrefix(lower, "data:") ||
		strings.HasPrefix(lower, "vbscript:") ||
		strings.Contains(lower, "://")
}

// GetGameProfile obtiene el subperfil de un jugador para un minijuego identificado por su slug.
func (s *UserService) GetGameProfile(ctx context.Context, playerID uuid.UUID, gameSlug string) (*usersDomain.GameProfile, error) {
	game, err := s.gameRepo.FindBySlug(ctx, strings.TrimSpace(gameSlug))
	if err != nil {
		if errors.Is(err, gamesDomain.ErrGameNotFound) {
			return nil, appErrors.NotFound("game not found")
		}
		return nil, appErrors.Internal("failed to resolve game by slug")
	}

	profile, err := s.profileRepo.FindByPlayerAndGame(ctx, playerID, game.ID)
	if err != nil {
		if errors.Is(err, usersDomain.ErrGameProfileNotFound) {
			return nil, appErrors.NotFound("game profile not found for this player")
		}
		return nil, appErrors.Internal("failed to fetch game profile")
	}

	return profile, nil
}

// UpdateRole asigna un rol valido (player, moderator, admin) a un jugador existente.
func (s *UserService) UpdateRole(ctx context.Context, targetPlayerID uuid.UUID, rawRole string) (*usersDomain.Player, error) {
	role, err := usersDomain.ParsePlayerRole(rawRole)
	if err != nil {
		return nil, appErrors.Validation(err.Error(), nil)
	}

	player, err := s.GetProfile(ctx, targetPlayerID)
	if err != nil {
		return nil, err
	}
	if player.Role == role {
		return player, nil
	}

	player.Role = role
	if player.TokenVersion < 1 {
		player.TokenVersion = 1
	}
	player.TokenVersion++
	if err := s.playerRepo.UpdateFields(ctx, player.ID, usersDomain.PlayerPatch{
		Role:         &role,
		TokenVersion: &player.TokenVersion,
	}); err != nil {
		return nil, appErrors.Internal("failed to update player role")
	}

	return player, nil
}
