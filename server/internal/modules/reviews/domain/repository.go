package domain

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

// ErrReviewNotFound indica que la resena solicitada no existe.
var (
	ErrReviewNotFound      = errors.New("review not found")
	ErrReviewAlreadyExists = errors.New("player already reviewed this game")
)

// ReviewWithAuthor representa una resena junto con los datos publicos de su autor.
type ReviewWithAuthor struct {
	ID                uuid.UUID
	PlayerID          uuid.UUID
	GameID            int
	GameName          string
	GameSlug          string
	AuthorDisplayName string
	AuthorNickname    string
	AuthorAvatarPath  string
	Rating            int
	Comment           *string
	CreatedAt         time.Time
}

// ReviewListResult agrupa las resenas paginadas de un juego y su promedio de estrellas.
type ReviewListResult struct {
	Reviews       []*ReviewWithAuthor
	AverageRating float64
	TotalCount    int64
}

// ReviewModerationListResult agrupa las resenas paginadas para moderacion.
type ReviewModerationListResult struct {
	Reviews    []*ReviewWithAuthor
	TotalCount int64
}

// GameReviewRepository define las operaciones de persistencia para las resenas de juegos.
type GameReviewRepository interface {
	Create(ctx context.Context, review *GameReview) error
	ListByGame(ctx context.Context, gameID, limit, offset int) (*ReviewListResult, error)
	ListForModeration(ctx context.Context, gameID *int, limit, offset int) (*ReviewModerationListResult, error)
	FindByID(ctx context.Context, id uuid.UUID) (*GameReview, error)
	Update(ctx context.Context, review *GameReview) error
	Delete(ctx context.Context, id uuid.UUID) error
}
