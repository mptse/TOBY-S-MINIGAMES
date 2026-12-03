package application

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	usersDomain "github.com/toby-minigames/server/internal/modules/users/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/security"
)

// AuthService orquesta los casos de uso de registro, login e invitados.
type AuthService struct {
	playerRepo usersDomain.PlayerRepository
	jwtMgr     *security.JWTManager
}

// NewAuthService crea una nueva instancia de AuthService.
func NewAuthService(playerRepo usersDomain.PlayerRepository, jwtMgr *security.JWTManager) *AuthService {
	return &AuthService{
		playerRepo: playerRepo,
		jwtMgr:     jwtMgr,
	}
}

// GuestSession representa los datos efimeros de una sesion de invitado.
type GuestSession struct {
	GuestID     string
	Nickname    string
	DisplayName string
	Role        string
}

// Register registra un nuevo jugador, valida unicidad de correo y nickname canonico, y retorna JWT + jugador.
func (s *AuthService) Register(ctx context.Context, email, password, nickname string) (string, *usersDomain.Player, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	if email == "" || len(email) > 255 || !strings.Contains(email, "@") || len(password) < 6 || len(password) > 72 {
		return "", nil, appErrors.Validation("invalid registration fields", map[string]string{
			"requirements": "valid email (<=255 chars), password (6..72 chars), and valid nickname are required",
		})
	}

	displayName, canonicalName, err := usersDomain.NormalizePlayerName(nickname)
	if err != nil {
		return "", nil, appErrors.Validation(err.Error(), nil)
	}
	if err := usersDomain.ValidateRegisteredCanonical(canonicalName); err != nil {
		return "", nil, appErrors.Validation(err.Error(), nil)
	}

	_, err = s.playerRepo.FindByEmail(ctx, email)
	if err == nil {
		return "", nil, appErrors.Conflict("email is already registered")
	}
	if !errors.Is(err, usersDomain.ErrPlayerNotFound) {
		return "", nil, appErrors.Internal("failed to verify email availability")
	}

	exists, err := s.playerRepo.ExistsByNickname(ctx, canonicalName)
	if err != nil {
		return "", nil, appErrors.Internal("failed to verify nickname availability")
	}
	if exists {
		return "", nil, appErrors.Conflict("nickname is already taken")
	}

	hash, err := security.HashPassword(password)
	if err != nil {
		return "", nil, appErrors.Internal("failed to process password")
	}

	player, err := usersDomain.NewPlayer(email, hash, displayName)
	if err != nil {
		return "", nil, appErrors.Validation(err.Error(), nil)
	}

	if err := s.playerRepo.Create(ctx, player); err != nil {
		if errors.Is(err, usersDomain.ErrNicknameTaken) {
			return "", nil, appErrors.Conflict("nickname is already taken")
		}
		return "", nil, appErrors.Internal("failed to create player account")
	}

	token, err := s.jwtMgr.GeneratePlayerTokenWithVersion(player.ID.String(), string(player.Role), player.TokenVersion)
	if err != nil {
		return "", nil, appErrors.Internal("failed to generate authentication token")
	}

	return token, player, nil
}

// Login autentica a un jugador registrado por correo y contrasena.
func (s *AuthService) Login(ctx context.Context, email, password string) (string, *usersDomain.Player, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if email == "" || password == "" {
		return "", nil, appErrors.Validation("email and password are required", nil)
	}

	player, err := s.playerRepo.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, usersDomain.ErrPlayerNotFound) {
			return "", nil, appErrors.Unauthorized("invalid email or password")
		}
		return "", nil, appErrors.Internal("failed to fetch player account")
	}

	if err := security.CheckPassword(player.Password, password); err != nil {
		return "", nil, appErrors.Unauthorized("invalid email or password")
	}

	token, err := s.jwtMgr.GeneratePlayerTokenWithVersion(player.ID.String(), string(player.Role), player.TokenVersion)
	if err != nil {
		return "", nil, appErrors.Internal("failed to generate authentication token")
	}

	return token, player, nil
}

// Guest emite un JWT temporal para un jugador invitado sin persistir en PostgreSQL,
// validando que no suplante el nombre canonico de un jugador registrado.
func (s *AuthService) Guest(ctx context.Context, nickname string) (string, *GuestSession, error) {
	guestUUID := uuid.New()
	tag := strings.ReplaceAll(guestUUID.String(), "-", "")[:4]

	var displayName string
	var canonicalName string

	if strings.TrimSpace(nickname) == "" {
		displayName = fmt.Sprintf("Invitado_%s", tag)
		canonicalName = fmt.Sprintf("invitado_%s", tag)
	} else {
		cleanDisplay, baseCanonical, err := usersDomain.NormalizePlayerName(nickname)
		if err != nil {
			return "", nil, appErrors.Validation(err.Error(), nil)
		}

		exists, err := s.playerRepo.ExistsByNickname(ctx, baseCanonical)
		if err != nil {
			return "", nil, appErrors.Internal("failed to verify nickname availability")
		}
		if exists {
			return "", nil, appErrors.Conflict("nickname is already taken by a registered player")
		}

		displayName = fmt.Sprintf("%s#%s", cleanDisplay, tag)
		canonicalName = fmt.Sprintf("%s#%s", baseCanonical, tag)
	}

	guestID := guestUUID.String()
	token, err := s.jwtMgr.GenerateGuestToken(guestID, canonicalName, displayName)
	if err != nil {
		return "", nil, appErrors.Internal("failed to generate guest token")
	}

	return token, &GuestSession{
		GuestID:     guestID,
		Nickname:    canonicalName,
		DisplayName: displayName,
		Role:        "guest",
	}, nil
}
