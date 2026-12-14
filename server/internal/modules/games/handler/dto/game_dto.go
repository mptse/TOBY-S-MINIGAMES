package dto

import (
	"net/url"
	"strings"

	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
)

// CreateGameRequest representa el payload administrativo para registrar un minijuego.
type CreateGameRequest struct {
	Name          string `json:"name" binding:"required"`
	NameSlug      string `json:"name_slug" binding:"required"`
	Description   string `json:"description" binding:"required"`
	ThumbnailSlug string `json:"thumbnail_slug" binding:"required"`
	IsActive      *bool  `json:"is_active"`
}

// UpdateGameRequest representa el payload administrativo para actualizar un minijuego.
type UpdateGameRequest struct {
	Name          *string `json:"name"`
	Description   *string `json:"description"`
	ThumbnailSlug *string `json:"thumbnail_slug"`
	IsActive      *bool   `json:"is_active"`
}

// GameSummaryResponse representa la vista resumida de un minijuego en el catalogo.
type GameSummaryResponse struct {
	GameID        int     `json:"game_id"`
	Name          string  `json:"name"`
	NameSlug      string  `json:"name_slug"`
	Description   string  `json:"description"`
	ThumbnailSlug string  `json:"thumbnail_slug"`
	BundleURL     *string `json:"bundle_url,omitempty"`
	IsActive      bool    `json:"is_active"`
}

// CategoryResponse representa la vista publica de una categoria.
type CategoryResponse struct {
	CategoryID   int     `json:"category_id"`
	NameCategory string  `json:"name_category"`
	CategoryDesc *string `json:"category_desc"`
	CategorySlug string  `json:"category_slug"`
}

// GameDetailResponse representa el detalle completo de un minijuego incluyendo sus categorias.
type GameDetailResponse struct {
	GameID        int                `json:"game_id"`
	Name          string             `json:"name"`
	NameSlug      string             `json:"name_slug"`
	Description   string             `json:"description"`
	ThumbnailSlug string             `json:"thumbnail_slug"`
	BundleURL     *string            `json:"bundle_url,omitempty"`
	IsActive      bool               `json:"is_active"`
	Categories    []CategoryResponse `json:"categories"`
}

// FromDomainGameSummary convierte una entidad Game de dominio a su resumen DTO.
func FromDomainGameSummary(g *gamesDomain.Game) GameSummaryResponse {
	return GameSummaryResponse{
		GameID:        g.ID,
		Name:          g.Name,
		NameSlug:      g.Slug,
		Description:   g.Description,
		ThumbnailSlug: g.ThumbnailSlug,
		BundleURL:     gameBundleProxyURL(g),
		IsActive:      g.IsActive,
	}
}

// FromDomainCategory convierte una entidad Category de dominio en su DTO de respuesta.
func FromDomainCategory(c gamesDomain.Category) CategoryResponse {
	return CategoryResponse{
		CategoryID:   c.ID,
		NameCategory: c.Name,
		CategoryDesc: c.Description,
		CategorySlug: c.Slug,
	}
}

// FromDomainGameDetail convierte una entidad Game de dominio a su detalle DTO completo.
func FromDomainGameDetail(g *gamesDomain.Game) GameDetailResponse {
	categories := make([]CategoryResponse, len(g.Categories))
	for i, c := range g.Categories {
		categories[i] = FromDomainCategory(c)
	}

	return GameDetailResponse{
		GameID:        g.ID,
		Name:          g.Name,
		NameSlug:      g.Slug,
		Description:   g.Description,
		ThumbnailSlug: g.ThumbnailSlug,
		BundleURL:     gameBundleProxyURL(g),
		IsActive:      g.IsActive,
		Categories:    categories,
	}
}

func gameBundleProxyURL(game *gamesDomain.Game) *string {
	if game.BundleURL == nil {
		return nil
	}

	parsed, err := url.Parse(*game.BundleURL)
	if err != nil || (parsed.Scheme != "" && parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil
	}

	marker := "games/" + game.Slug + "/"
	index := strings.Index(parsed.Path, marker)
	if index < 0 {
		return nil
	}
	assetPath := parsed.Path[index:]
	segments := strings.Split(assetPath, "/")
	version := ""
	if len(segments) > 2 {
		version = strings.TrimPrefix(segments[2], "v-")
	}
	if len(segments) < 4 || segments[0] != "games" || segments[1] != game.Slug ||
		!strings.HasPrefix(segments[2], "v-") || version == "" || strings.Trim(version, "0123456789") != "" ||
		segments[len(segments)-1] != "index.html" {
		return nil
	}
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." || strings.ContainsAny(segment, `\:`) {
			return nil
		}
	}

	proxyURL := (&url.URL{Path: "/game-bundles/" + assetPath}).String()
	return &proxyURL
}
