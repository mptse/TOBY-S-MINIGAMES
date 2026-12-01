package application

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	usersDomain "github.com/toby-minigames/server/internal/modules/users/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
)

// UserService orquesta los casos de uso de perfil de jugador y subperfiles por minijuego.
type UserService struct {
	playerRepo  usersDomain.PlayerRepository
	profileRepo usersDomain.GameProfileRepository
	gameRepo    gamesDomain.GameRepository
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

// UpdateProfile actualiza parcialmente nickname, bio y/o avatar_path del jugador autenticado.
func (s *UserService) UpdateProfile(ctx context.Context, playerID uuid.UUID, nickname, bio, avatarPath *string) (*usersDomain.Player, error) {
	player, err := s.GetProfile(ctx, playerID)
	if err != nil {
		return nil, err
	}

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
	}

	if bio != nil {
		trimmedBio := strings.TrimSpace(*bio)
		player.Bio = &trimmedBio
	}

	if avatarPath != nil {
		trimmedAvatar := strings.TrimSpace(*avatarPath)
		if trimmedAvatar == "" {
			return nil, appErrors.Validation("avatar_path cannot be empty", nil)
		}
		player.AvatarPath = trimmedAvatar
	}

	if err := s.playerRepo.Update(ctx, player); err != nil {
		if errors.Is(err, usersDomain.ErrNicknameTaken) {
			return nil, appErrors.Conflict("nickname is already taken")
		}
		return nil, appErrors.Internal("failed to update player profile")
	}

	return player, nil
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

	player.Role = role
	if err := s.playerRepo.Update(ctx, player); err != nil {
		return nil, appErrors.Internal("failed to update player role")
	}

	return player, nil
}
