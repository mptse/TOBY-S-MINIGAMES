package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Errores de dominio para repositorios del modulo users.
var (
	ErrPlayerNotFound      = errors.New("player not found")
	ErrNicknameTaken       = errors.New("nickname is already taken")
	ErrGameProfileNotFound = errors.New("game profile not found")
)

// PlayerPatch define campos opcionales para actualizaciones parciales seguras de un jugador.
type PlayerPatch struct {
	Nickname     *string
	DisplayName  *string
	Bio          *string
	AvatarPath   *string
	Role         *PlayerRole
	TokenVersion *int
}

// IsEmpty indica si el patch no contiene ningun campo por actualizar.
func (p PlayerPatch) IsEmpty() bool {
	return p.Nickname == nil &&
		p.DisplayName == nil &&
		p.Bio == nil &&
		p.AvatarPath == nil &&
		p.Role == nil &&
		p.TokenVersion == nil
}

// PlayerRepository define las operaciones de persistencia para entidades Player.
type PlayerRepository interface {
	Create(ctx context.Context, player *Player) error
	FindByID(ctx context.Context, id uuid.UUID) (*Player, error)
	FindByEmail(ctx context.Context, email string) (*Player, error)
	ListForAdmin(ctx context.Context, search string, role *PlayerRole, limit, offset int) (*PlayerListResult, error)
	ExistsByNickname(ctx context.Context, canonicalNickname string) (bool, error)
	Update(ctx context.Context, player *Player) error
	UpdateFields(ctx context.Context, id uuid.UUID, patch PlayerPatch) error
}

// GameProfileRepository define las operaciones de persistencia para subperfiles por juego.
type GameProfileRepository interface {
	Upsert(ctx context.Context, profile *GameProfile) error
	FindByPlayerAndGame(ctx context.Context, playerID uuid.UUID, gameID int) (*GameProfile, error)
	ListByPlayer(ctx context.Context, playerID uuid.UUID) ([]*GameProfile, error)
}
