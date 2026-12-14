package application

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	reviewsDomain "github.com/toby-minigames/server/internal/modules/reviews/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
)

const (
	defaultReviewsLimit = 20
	maxReviewsLimit     = 100
)

// ReviewService orquesta la gestion y moderacion de resenas de minijuegos.
type ReviewService struct {
	reviewRepo reviewsDomain.GameReviewRepository
	gameRepo   gamesDomain.GameRepository
}

// NewReviewService crea una nueva instancia de ReviewService.
func NewReviewService(reviewRepo reviewsDomain.GameReviewRepository, gameRepo gamesDomain.GameRepository) *ReviewService {
	return &ReviewService{
		reviewRepo: reviewRepo,
		gameRepo:   gameRepo,
	}
}

// ListGameReviews retorna las resenas de un minijuego por su slug junto al promedio de estrellas.
func (s *ReviewService) ListGameReviews(ctx context.Context, gameSlug string, limit, offset int) (*reviewsDomain.ReviewListResult, error) {
	game, err := s.gameRepo.FindBySlug(ctx, strings.TrimSpace(gameSlug))
	if err != nil {
		if errors.Is(err, gamesDomain.ErrGameNotFound) {
			return nil, appErrors.NotFound("game not found")
		}
		return nil, appErrors.Internal("failed to resolve game")
	}

	if limit <= 0 {
		limit = defaultReviewsLimit
	}
	if limit > maxReviewsLimit {
		limit = maxReviewsLimit
	}
	if offset < 0 {
		offset = 0
	}

	res, err := s.reviewRepo.ListByGame(ctx, game.ID, limit, offset)
	if err != nil {
		return nil, appErrors.Internal("failed to list game reviews")
	}
	return res, nil
}

// ListForModeration pagina las resenas y permite filtrar por ID de juego.
func (s *ReviewService) ListForModeration(ctx context.Context, gameID *int, limit, offset int) (*reviewsDomain.ReviewModerationListResult, error) {
	if gameID != nil && *gameID < 1 {
		return nil, appErrors.Validation("game_id must be a positive integer", nil)
	}
	if limit < 1 || limit > maxReviewsLimit {
		return nil, appErrors.Validation("limit must be between 1 and 100", nil)
	}
	if offset < 0 {
		return nil, appErrors.Validation("offset cannot be negative", nil)
	}

	result, err := s.reviewRepo.ListForModeration(ctx, gameID, limit, offset)
	if err != nil {
		return nil, appErrors.Internal("failed to list reviews for moderation")
	}
	return result, nil
}

// CreateReview registra una nueva resena validando rating (1..5) y comentario obligatorio.
func (s *ReviewService) CreateReview(ctx context.Context, playerID uuid.UUID, gameSlug string, rating int, comment string) (*reviewsDomain.GameReview, error) {
	game, err := s.gameRepo.FindBySlug(ctx, strings.TrimSpace(gameSlug))
	if err != nil {
		if errors.Is(err, gamesDomain.ErrGameNotFound) {
			return nil, appErrors.NotFound("game not found")
		}
		return nil, appErrors.Internal("failed to resolve game")
	}

	trimmedComment := strings.TrimSpace(comment)
	if trimmedComment == "" {
		return nil, appErrors.Validation("comment is required and cannot be empty", nil)
	}

	review, err := reviewsDomain.NewGameReview(playerID, game.ID, rating, &trimmedComment)
	if err != nil {
		return nil, appErrors.Validation(err.Error(), nil)
	}

	if err := s.reviewRepo.Create(ctx, review); err != nil {
		if errors.Is(err, reviewsDomain.ErrReviewAlreadyExists) {
			return nil, appErrors.Conflict("you have already reviewed this game")
		}
		return nil, appErrors.Internal("failed to create review")
	}
	return review, nil
}

// UpdateReview actualiza rating y/o comentario verificando que la resena pertenezca al jugador.
func (s *ReviewService) UpdateReview(ctx context.Context, playerID, reviewID uuid.UUID, rating *int, comment *string) (*reviewsDomain.GameReview, error) {
	review, err := s.reviewRepo.FindByID(ctx, reviewID)
	if err != nil {
		if errors.Is(err, reviewsDomain.ErrReviewNotFound) {
			return nil, appErrors.NotFound("review not found")
		}
		return nil, appErrors.Internal("failed to fetch review")
	}

	if review.PlayerID != playerID {
		return nil, appErrors.Forbidden("you can only edit your own reviews")
	}

	if rating != nil {
		if *rating < 1 || *rating > 5 {
			return nil, appErrors.Validation("rating must be between 1 and 5", nil)
		}
		review.Rating = *rating
	}
	if comment != nil {
		trimmed := strings.TrimSpace(*comment)
		if trimmed == "" {
			return nil, appErrors.Validation("comment cannot be empty", nil)
		}
		review.Comment = &trimmed
	}

	if err := s.reviewRepo.Update(ctx, review); err != nil {
		return nil, appErrors.Internal("failed to update review")
	}
	return review, nil
}

// DeleteOwnReview elimina una resena verificando que pertenezca al jugador autenticado.
func (s *ReviewService) DeleteOwnReview(ctx context.Context, playerID, reviewID uuid.UUID) error {
	review, err := s.reviewRepo.FindByID(ctx, reviewID)
	if err != nil {
		if errors.Is(err, reviewsDomain.ErrReviewNotFound) {
			return appErrors.NotFound("review not found")
		}
		return appErrors.Internal("failed to fetch review")
	}

	if review.PlayerID != playerID {
		return appErrors.Forbidden("you can only delete your own reviews")
	}

	if err := s.reviewRepo.Delete(ctx, reviewID); err != nil {
		return appErrors.Internal("failed to delete review")
	}
	return nil
}

// DeleteReviewByModerator elimina cualquier resena por moderacion administrativa.
func (s *ReviewService) DeleteReviewByModerator(ctx context.Context, reviewID uuid.UUID) error {
	if err := s.reviewRepo.Delete(ctx, reviewID); err != nil {
		if errors.Is(err, reviewsDomain.ErrReviewNotFound) {
			return appErrors.NotFound("review not found")
		}
		return appErrors.Internal("failed to delete review")
	}
	return nil
}
