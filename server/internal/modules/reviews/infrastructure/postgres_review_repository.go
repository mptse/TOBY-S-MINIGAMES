package infrastructure

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/toby-minigames/server/internal/modules/reviews/domain"
	"gorm.io/gorm"
)

type reviewAuthorRow struct {
	ReviewID          uuid.UUID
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

type reviewStatsRow struct {
	AverageRating float64
	TotalCount    int64
}

// PostgresReviewRepository implementa domain.GameReviewRepository con GORM y PostgreSQL.
type PostgresReviewRepository struct {
	db *gorm.DB
}

// NewPostgresReviewRepository crea una nueva instancia del repositorio de resenas.
func NewPostgresReviewRepository(db *gorm.DB) *PostgresReviewRepository {
	return &PostgresReviewRepository{db: db}
}

// Create inserta una nueva resena en la tabla game_reviews.
func (r *PostgresReviewRepository) Create(ctx context.Context, review *domain.GameReview) error {
	model := FromDomainGameReview(review)
	if err := r.db.WithContext(ctx).Create(model).Error; err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" && pgErr.ConstraintName == "idx_game_reviews_player_game" {
			return fmt.Errorf("%w: %v", domain.ErrReviewAlreadyExists, err)
		}
		return fmt.Errorf("failed to create review: %w", err)
	}
	return nil
}

// ListByGame retorna las resenas de un juego ordenadas por fecha descendente junto al promedio de estrellas.
func (r *PostgresReviewRepository) ListByGame(ctx context.Context, gameID, limit, offset int) (*domain.ReviewListResult, error) {
	var stats reviewStatsRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT COALESCE(AVG(rating), 0)::float8 AS average_rating, COUNT(*)::bigint AS total_count
		FROM game_reviews
		WHERE game_id = ?
	`, gameID).Scan(&stats).Error; err != nil {
		return nil, fmt.Errorf("failed to aggregate review stats: %w", err)
	}

	var rows []reviewAuthorRow
	if err := r.db.WithContext(ctx).Raw(`
		SELECT
			gr.review_id,
			gr.player_id,
			gr.game_id,
			p.display_name AS author_display_name,
			p.nickname AS author_nickname,
			p.avatar_path AS author_avatar_path,
			gr.rating,
			gr.comment,
			gr.created_at
		FROM game_reviews gr
		JOIN players p ON p.player_id = gr.player_id
		WHERE gr.game_id = ?
		ORDER BY gr.created_at DESC
		LIMIT ? OFFSET ?
	`, gameID, limit, offset).Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list game reviews: %w", err)
	}

	items := make([]*domain.ReviewWithAuthor, len(rows))
	for i, row := range rows {
		displayName := row.AuthorDisplayName
		if displayName == "" {
			displayName = row.AuthorNickname
		}
		items[i] = &domain.ReviewWithAuthor{
			ID:                row.ReviewID,
			PlayerID:          row.PlayerID,
			GameID:            row.GameID,
			AuthorDisplayName: displayName,
			AuthorNickname:    row.AuthorNickname,
			AuthorAvatarPath:  row.AuthorAvatarPath,
			Rating:            row.Rating,
			Comment:           row.Comment,
			CreatedAt:         row.CreatedAt,
		}
	}

	return &domain.ReviewListResult{
		Reviews:       items,
		AverageRating: stats.AverageRating,
		TotalCount:    stats.TotalCount,
	}, nil
}

// ListForModeration lista resenas de todos los juegos o de un juego especifico.
func (r *PostgresReviewRepository) ListForModeration(ctx context.Context, gameID *int, limit, offset int) (*domain.ReviewModerationListResult, error) {
	countQuery := r.db.WithContext(ctx).Model(&GameReviewModel{})
	listQuery := r.db.WithContext(ctx).Table("game_reviews gr").
		Select(`
			gr.review_id,
			gr.player_id,
			gr.game_id,
			g.name AS game_name,
			g.name_slug AS game_slug,
			p.display_name AS author_display_name,
			p.nickname AS author_nickname,
			p.avatar_path AS author_avatar_path,
			gr.rating,
			gr.comment,
			gr.created_at
		`).
		Joins("JOIN players p ON p.player_id = gr.player_id").
		Joins("JOIN games g ON g.game_id = gr.game_id")
	if gameID != nil {
		countQuery = countQuery.Where("game_id = ?", *gameID)
		listQuery = listQuery.Where("gr.game_id = ?", *gameID)
	}

	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("failed to count reviews for moderation: %w", err)
	}

	var rows []reviewAuthorRow
	if err := listQuery.
		Order("gr.created_at DESC, gr.review_id DESC").
		Limit(limit).
		Offset(offset).
		Scan(&rows).Error; err != nil {
		return nil, fmt.Errorf("failed to list reviews for moderation: %w", err)
	}

	items := make([]*domain.ReviewWithAuthor, len(rows))
	for i, row := range rows {
		displayName := row.AuthorDisplayName
		if displayName == "" {
			displayName = row.AuthorNickname
		}
		items[i] = &domain.ReviewWithAuthor{
			ID:                row.ReviewID,
			PlayerID:          row.PlayerID,
			GameID:            row.GameID,
			GameName:          row.GameName,
			GameSlug:          row.GameSlug,
			AuthorDisplayName: displayName,
			AuthorNickname:    row.AuthorNickname,
			AuthorAvatarPath:  row.AuthorAvatarPath,
			Rating:            row.Rating,
			Comment:           row.Comment,
			CreatedAt:         row.CreatedAt,
		}
	}

	return &domain.ReviewModerationListResult{Reviews: items, TotalCount: total}, nil
}

// FindByID busca una resena por su UUID.
func (r *PostgresReviewRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.GameReview, error) {
	var model GameReviewModel
	if err := r.db.WithContext(ctx).Where("review_id = ?", id).First(&model).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, fmt.Errorf("%w: %v", domain.ErrReviewNotFound, err)
		}
		return nil, fmt.Errorf("failed to find review by ID: %w", err)
	}
	return model.ToDomain(), nil
}

// Update actualiza rating y comment de una resena existente.
func (r *PostgresReviewRepository) Update(ctx context.Context, review *domain.GameReview) error {
	res := r.db.WithContext(ctx).
		Model(&GameReviewModel{}).
		Where("review_id = ?", review.ID).
		Updates(map[string]any{
			"rating":  review.Rating,
			"comment": review.Comment,
		})
	if res.Error != nil {
		return fmt.Errorf("failed to update review: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.ErrReviewNotFound
	}
	return nil
}

// Delete elimina una resena por su UUID.
func (r *PostgresReviewRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := r.db.WithContext(ctx).Where("review_id = ?", id).Delete(&GameReviewModel{})
	if res.Error != nil {
		return fmt.Errorf("failed to delete review: %w", res.Error)
	}
	if res.RowsAffected == 0 {
		return domain.ErrReviewNotFound
	}
	return nil
}
