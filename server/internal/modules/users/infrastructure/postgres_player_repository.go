package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/toby-minigames/server/internal/modules/users/domain"
	"gorm.io/gorm"
)

// PostgresPlayerRepository implementa domain.PlayerRepository utilizando GORM y PostgreSQL.
type PostgresPlayerRepository struct {
	db *gorm.DB
}

// NewPostgresPlayerRepository crea una nueva instancia del repositorio de jugadores.
func NewPostgresPlayerRepository(db *gorm.DB) *PostgresPlayerRepository {
	return &PostgresPlayerRepository{db: db}
}

// Create inserta un nuevo jugador en la base de datos.
func (r *PostgresPlayerRepository) Create(ctx context.Context, player *domain.Player) error {
	model := FromDomainPlayer(player)
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		if isNicknameUniqueViolation(err) {
			return fmt.Errorf("%w: %v", domain.ErrNicknameTaken, err)
		}
		return fmt.Errorf("failed to create player: %w", err)
	}
	return nil
}

// FindByID busca un jugador por su identificador UUID.
func (r *PostgresPlayerRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Player, error) {
	var model PlayerModel
	if err := r.db.WithContext(ctx).Where("player_id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: %v", domain.ErrPlayerNotFound, err)
		}
		return nil, fmt.Errorf("failed to find player by ID: %w", err)
	}
	return model.ToDomain(), nil
}

// FindByEmail busca un jugador por su correo electronico.
func (r *PostgresPlayerRepository) FindByEmail(ctx context.Context, email string) (*domain.Player, error) {
	var model PlayerModel
	if err := r.db.WithContext(ctx).Where("email = ?", email).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: %v", domain.ErrPlayerNotFound, err)
		}
		return nil, fmt.Errorf("failed to find player by email: %w", err)
	}
	return model.ToDomain(), nil
}

// ListForAdmin busca jugadores por nombre visible o nickname y permite filtrar por rol.
func (r *PostgresPlayerRepository) ListForAdmin(ctx context.Context, search string, role *domain.PlayerRole, limit, offset int) (*domain.PlayerListResult, error) {
	query := r.db.WithContext(ctx).Model(&PlayerModel{})
	if search != "" {
		pattern := "%" + search + "%"
		query = query.Where("display_name ILIKE ? OR nickname ILIKE ?", pattern, pattern)
	}
	if role != nil {
		query = query.Where("role = ?", string(*role))
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count admin player results: %w", err)
	}

	var models []PlayerModel
	if err := query.
		Select("player_id, nickname, display_name, role").
		Order("display_name ASC, player_id ASC").
		Limit(limit).
		Offset(offset).
		Find(&models).Error; err != nil {
		return nil, fmt.Errorf("failed to list admin players: %w", err)
	}

	players := make([]*domain.Player, len(models))
	for i := range models {
		players[i] = models[i].ToDomain()
	}

	return &domain.PlayerListResult{Players: players, TotalCount: total}, nil
}

// ExistsByNickname verifica si ya existe un jugador registrado con el nickname canonico indicado.
func (r *PostgresPlayerRepository) ExistsByNickname(ctx context.Context, canonicalNickname string) (bool, error) {
	var count int64
	if err := r.db.WithContext(ctx).
		Model(&PlayerModel{}).
		Where("nickname = ?", canonicalNickname).
		Count(&count).Error; err != nil {
		return false, fmt.Errorf("failed to check nickname availability: %w", err)
	}
	return count > 0, nil
}

// Update persiste unicamente los campos editables de perfil y rol de un jugador,
// evitando sobrescribir columnas concurrentes como exp, tobycoin, email o password.
func (r *PostgresPlayerRepository) Update(ctx context.Context, player *domain.Player) error {
	if player == nil {
		return errors.New("player cannot be nil")
	}

	updates := map[string]any{
		"nickname":      player.Nickname,
		"display_name":  player.DisplayName,
		"bio":           player.Bio,
		"avatar_path":   player.AvatarPath,
		"role":          string(player.Role),
		"token_version": player.TokenVersion,
	}
	return r.applyUpdates(ctx, player.ID, updates)
}

// UpdateFields aplica un patch parcial sobre players para evitar lost updates entre campos independientes.
func (r *PostgresPlayerRepository) UpdateFields(ctx context.Context, id uuid.UUID, patch domain.PlayerPatch) error {
	updates := make(map[string]any)
	if patch.Nickname != nil {
		updates["nickname"] = *patch.Nickname
	}
	if patch.DisplayName != nil {
		updates["display_name"] = *patch.DisplayName
	}
	if patch.Bio != nil {
		updates["bio"] = *patch.Bio
	}
	if patch.AvatarPath != nil {
		updates["avatar_path"] = *patch.AvatarPath
	}
	if patch.Role != nil {
		updates["role"] = string(*patch.Role)
	}
	if patch.TokenVersion != nil {
		updates["token_version"] = *patch.TokenVersion
	}
	if len(updates) == 0 {
		return nil
	}

	return r.applyUpdates(ctx, id, updates)
}

func (r *PostgresPlayerRepository) applyUpdates(ctx context.Context, id uuid.UUID, updates map[string]any) error {
	res := r.db.WithContext(ctx).
		Model(&PlayerModel{}).
		Where("player_id = ?", id).
		Updates(updates)
	if res.Error != nil {
		if isNicknameUniqueViolation(res.Error) {
			return fmt.Errorf("%w: %v", domain.ErrNicknameTaken, res.Error)
		}
		return fmt.Errorf("failed to update player: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.ErrPlayerNotFound
	}
	return nil
}

func isNicknameUniqueViolation(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) && strings.Contains(err.Error(), "nickname") {
		return true
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		return strings.Contains(pgErr.ConstraintName, "nickname") || strings.Contains(pgErr.Detail, "nickname")
	}
	return false
}

// ValidatePlayerSession verifica que la cuenta exista y conserve el rol y token_version vigentes.
func (r *PostgresPlayerRepository) ValidatePlayerSession(ctx context.Context, playerID string, tokenVersion int, claimRole string) (bool, error) {
	id, err := uuid.Parse(playerID)
	if err != nil {
		return false, nil
	}

	var row struct {
		Role         string `gorm:"column:role"`
		TokenVersion int    `gorm:"column:token_version"`
	}
	err = r.db.WithContext(ctx).
		Table("players").
		Select("role, token_version").
		Where("player_id = ?", id).
		Take(&row).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, fmt.Errorf("failed to validate player session: %w", err)
	}

	if row.Role != claimRole {
		return false, nil
	}
	effectiveClaimVersion := tokenVersion
	if effectiveClaimVersion < 1 {
		effectiveClaimVersion = 1
	}
	return row.TokenVersion == effectiveClaimVersion, nil
}
