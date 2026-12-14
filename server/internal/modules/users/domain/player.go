package domain

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

// PlayerRole representa el rol de autorizacion asignado a un jugador.
type PlayerRole string

const (
	RolePlayer    PlayerRole = "player"
	RoleModerator PlayerRole = "moderator"
	RoleAdmin     PlayerRole = "admin"
)

// ParsePlayerRole valida y convierte una cadena en un PlayerRole permitido.
func ParsePlayerRole(raw string) (PlayerRole, error) {
	switch PlayerRole(strings.ToLower(strings.TrimSpace(raw))) {
	case RolePlayer:
		return RolePlayer, nil
	case RoleModerator:
		return RoleModerator, nil
	case RoleAdmin:
		return RoleAdmin, nil
	default:
		return "", errors.New("invalid role: must be player, moderator, or admin")
	}
}

// Player representa la cuenta principal del usuario y su estado de progresion en la plataforma.
type Player struct {
	ID           uuid.UUID
	Email        string
	Password     string
	Nickname     string
	DisplayName  string
	Bio          *string
	Role         PlayerRole
	Exp          int
	Tobycoin     int
	AvatarPath   string
	TokenVersion int
}

// PlayerListResult agrupa una pagina de jugadores para la consola administrativa.
type PlayerListResult struct {
	Players    []*Player
	TotalCount int64
}

// NewPlayer crea y valida una nueva entidad Player con valores iniciales por defecto.
func NewPlayer(email, passwordHash, nickname string) (*Player, error) {
	email = strings.TrimSpace(email)

	if email == "" {
		return nil, errors.New("player email cannot be empty")
	}
	if len(email) > 255 {
		return nil, errors.New("player email exceeds maximum length of 255 characters")
	}
	if passwordHash == "" {
		return nil, errors.New("player password hash cannot be empty")
	}

	displayName, canonicalName, err := NormalizePlayerName(nickname)
	if err != nil {
		return nil, err
	}

	return &Player{
		ID:           uuid.New(),
		Email:        email,
		Password:     passwordHash,
		Nickname:     canonicalName,
		DisplayName:  displayName,
		Role:         RolePlayer,
		Exp:          0,
		Tobycoin:     0,
		AvatarPath:   "default_avatar.png",
		TokenVersion: 1,
	}, nil
}

// AddRewards incrementa la experiencia y los Tobycoins asegurando valores no negativos.
func (p *Player) AddRewards(expDelta, coinsDelta int) error {
	if expDelta < 0 || coinsDelta < 0 {
		return errors.New("reward deltas cannot be negative")
	}
	p.Exp += expDelta
	p.Tobycoin += coinsDelta
	return nil
}

// DeductCoins descuenta Tobycoins del saldo del jugador si cuenta con fondos suficientes.
func (p *Player) DeductCoins(amount int) error {
	if amount <= 0 {
		return errors.New("deduction amount must be greater than zero")
	}
	if p.Tobycoin < amount {
		return errors.New("insufficient tobycoin balance")
	}
	p.Tobycoin -= amount
	return nil
}
