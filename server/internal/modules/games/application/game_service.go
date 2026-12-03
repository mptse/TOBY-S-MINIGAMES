package application

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
)

// GameService orquesta las consultas del catalogo de minijuegos y categorias.
type GameService struct {
	gameRepo     gamesDomain.GameRepository
	categoryRepo gamesDomain.CategoryRepository
}

// NewGameService crea una nueva instancia de GameService.
func NewGameService(gameRepo gamesDomain.GameRepository, categoryRepo gamesDomain.CategoryRepository) *GameService {
	return &GameService{
		gameRepo:     gameRepo,
		categoryRepo: categoryRepo,
	}
}

// ListGames retorna los minijuegos activos, filtrados opcionalmente por slug de categoria.
func (s *GameService) ListGames(ctx context.Context, categorySlug string) ([]*gamesDomain.Game, error) {
	categorySlug = strings.TrimSpace(categorySlug)
	if categorySlug != "" {
		if _, err := s.categoryRepo.FindBySlug(ctx, categorySlug); err != nil {
			if errors.Is(err, gamesDomain.ErrCategoryNotFound) {
				return nil, appErrors.NotFound("category not found")
			}
			return nil, appErrors.Internal("failed to verify category")
		}

		games, err := s.gameRepo.ListActiveByCategory(ctx, categorySlug)
		if err != nil {
			return nil, appErrors.Internal("failed to list games by category")
		}
		return games, nil
	}

	games, err := s.gameRepo.ListActive(ctx)
	if err != nil {
		return nil, appErrors.Internal("failed to list active games")
	}
	return games, nil
}

// GetGameBySlug retorna el detalle completo de un minijuego y sus categorias.
func (s *GameService) GetGameBySlug(ctx context.Context, slug string) (*gamesDomain.Game, error) {
	game, err := s.gameRepo.FindBySlug(ctx, strings.TrimSpace(slug))
	if err != nil {
		if errors.Is(err, gamesDomain.ErrGameNotFound) {
			return nil, appErrors.NotFound("game not found")
		}
		return nil, appErrors.Internal("failed to fetch game detail")
	}
	return game, nil
}

// ListCategories retorna todas las categorias disponibles ordenadas alfabeticamente.
func (s *GameService) ListCategories(ctx context.Context) ([]*gamesDomain.Category, error) {
	categories, err := s.categoryRepo.ListAll(ctx)
	if err != nil {
		return nil, appErrors.Internal("failed to list categories")
	}
	return categories, nil
}

// CreateGame registra un nuevo minijuego en el catalogo validando que su slug no exista.
func (s *GameService) CreateGame(ctx context.Context, name, slug, description, thumbnailSlug string, isActive *bool) (*gamesDomain.Game, error) {
	slug = strings.ToLower(strings.TrimSpace(slug))
	if err := gamesDomain.ValidateSlug(slug); err != nil {
		return nil, appErrors.Validation(err.Error(), nil)
	}

	_, err := s.gameRepo.FindBySlug(ctx, slug)
	if err == nil {
		return nil, appErrors.Conflict("game slug already exists")
	}
	if !errors.Is(err, gamesDomain.ErrGameNotFound) {
		return nil, appErrors.Internal("failed to verify game slug availability")
	}

	game, err := gamesDomain.NewGame(name, slug, description, thumbnailSlug)
	if err != nil {
		return nil, appErrors.Validation(err.Error(), nil)
	}
	if isActive != nil {
		game.IsActive = *isActive
	}

	if err := s.gameRepo.Create(ctx, game); err != nil {
		if errors.Is(err, gamesDomain.ErrGameSlugTaken) {
			return nil, appErrors.Conflict("game slug already exists")
		}
		return nil, appErrors.Internal("failed to create game")
	}
	return game, nil
}

// UpdateGame actualiza parcialmente los metadatos o el estado is_active de un minijuego por su slug.
func (s *GameService) UpdateGame(ctx context.Context, slug string, name, description, thumbnailSlug *string, isActive *bool) (*gamesDomain.Game, error) {
	game, err := s.gameRepo.FindBySlug(ctx, strings.TrimSpace(slug))
	if err != nil {
		if errors.Is(err, gamesDomain.ErrGameNotFound) {
			return nil, appErrors.NotFound("game not found")
		}
		return nil, appErrors.Internal("failed to fetch game")
	}

	if name != nil {
		trimmed := strings.TrimSpace(*name)
		if trimmed == "" {
			return nil, appErrors.Validation("game name cannot be empty", nil)
		}
		if utf8.RuneCountInString(trimmed) > gamesDomain.MaxGameNameLength {
			return nil, appErrors.Validation("game name exceeds maximum length of 150 characters", nil)
		}
		game.Name = trimmed
	}
	if description != nil {
		trimmed := strings.TrimSpace(*description)
		if trimmed == "" {
			return nil, appErrors.Validation("game description cannot be empty", nil)
		}
		if utf8.RuneCountInString(trimmed) > gamesDomain.MaxGameDescriptionLength {
			return nil, appErrors.Validation("game description exceeds maximum length of 1000 characters", nil)
		}
		game.Description = trimmed
	}
	if thumbnailSlug != nil {
		trimmed := strings.TrimSpace(*thumbnailSlug)
		if trimmed == "" {
			return nil, appErrors.Validation("game thumbnail_slug cannot be empty", nil)
		}
		if len(trimmed) > gamesDomain.MaxGameThumbnailLength {
			return nil, appErrors.Validation("game thumbnail_slug exceeds maximum length of 500 characters", nil)
		}
		game.ThumbnailSlug = trimmed
	}
	if isActive != nil {
		game.IsActive = *isActive
	}

	if err := s.gameRepo.Update(ctx, game); err != nil {
		return nil, appErrors.Internal("failed to update game")
	}
	return game, nil
}
