package dto

import (
	"time"

	"github.com/google/uuid"
	reviewsDomain "github.com/toby-minigames/server/internal/modules/reviews/domain"
)

// CreateReviewRequest representa el payload para publicar una resena de un juego.
type CreateReviewRequest struct {
	Rating  int    `json:"rating" binding:"required,min=1,max=5"`
	Comment string `json:"comment" binding:"required"`
}

// UpdateReviewRequest representa el payload para editar una resena propia.
type UpdateReviewRequest struct {
	Rating  *int    `json:"rating"`
	Comment *string `json:"comment"`
}

// ReviewResponse representa una resena individual devuelta tras crear o editar.
type ReviewResponse struct {
	ReviewID  uuid.UUID `json:"review_id"`
	PlayerID  uuid.UUID `json:"player_id"`
	GameID    int       `json:"game_id"`
	Rating    int       `json:"rating"`
	Comment   *string   `json:"comment"`
	CreatedAt time.Time `json:"created_at"`
}

// ReviewAuthorItemResponse representa una resena con datos publicos del autor.
type ReviewAuthorItemResponse struct {
	ReviewID          uuid.UUID `json:"review_id"`
	PlayerID          uuid.UUID `json:"player_id"`
	GameID            int       `json:"game_id"`
	AuthorDisplayName string    `json:"display_name"`
	AuthorNickname    string    `json:"nickname"`
	AuthorAvatarPath  string    `json:"avatar_path"`
	Rating            int       `json:"rating"`
	Comment           *string   `json:"comment"`
	CreatedAt         time.Time `json:"created_at"`
}

// AdminReviewItemResponse agrega datos del juego para la bandeja de moderacion.
type AdminReviewItemResponse struct {
	ReviewID          uuid.UUID `json:"review_id"`
	PlayerID          uuid.UUID `json:"player_id"`
	GameID            int       `json:"game_id"`
	GameName          string    `json:"game_name"`
	GameSlug          string    `json:"game_slug"`
	AuthorDisplayName string    `json:"display_name"`
	AuthorNickname    string    `json:"nickname"`
	AuthorAvatarPath  string    `json:"avatar_path"`
	Rating            int       `json:"rating"`
	Comment           *string   `json:"comment"`
	CreatedAt         time.Time `json:"created_at"`
}

// FromDomainReview convierte una entidad GameReview en su DTO.
func FromDomainReview(r *reviewsDomain.GameReview) ReviewResponse {
	return ReviewResponse{
		ReviewID:  r.ID,
		PlayerID:  r.PlayerID,
		GameID:    r.GameID,
		Rating:    r.Rating,
		Comment:   r.Comment,
		CreatedAt: r.CreatedAt,
	}
}

// FromDomainReviewList convierte el listado de resenas con autor a DTOs.
func FromDomainReviewList(items []*reviewsDomain.ReviewWithAuthor) []ReviewAuthorItemResponse {
	res := make([]ReviewAuthorItemResponse, len(items))
	for i, r := range items {
		res[i] = ReviewAuthorItemResponse{
			ReviewID:          r.ID,
			PlayerID:          r.PlayerID,
			GameID:            r.GameID,
			AuthorDisplayName: r.AuthorDisplayName,
			AuthorNickname:    r.AuthorNickname,
			AuthorAvatarPath:  r.AuthorAvatarPath,
			Rating:            r.Rating,
			Comment:           r.Comment,
			CreatedAt:         r.CreatedAt,
		}
	}
	return res
}

// FromDomainAdminReviewList convierte resenas con autor y juego a DTOs de moderacion.
func FromDomainAdminReviewList(items []*reviewsDomain.ReviewWithAuthor) []AdminReviewItemResponse {
	res := make([]AdminReviewItemResponse, len(items))
	for i, review := range items {
		res[i] = AdminReviewItemResponse{
			ReviewID:          review.ID,
			PlayerID:          review.PlayerID,
			GameID:            review.GameID,
			GameName:          review.GameName,
			GameSlug:          review.GameSlug,
			AuthorDisplayName: review.AuthorDisplayName,
			AuthorNickname:    review.AuthorNickname,
			AuthorAvatarPath:  review.AuthorAvatarPath,
			Rating:            review.Rating,
			Comment:           review.Comment,
			CreatedAt:         review.CreatedAt,
		}
	}
	return res
}
