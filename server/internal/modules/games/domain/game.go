package domain

import (
	"errors"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	MaxGameNameLength        = 150
	MaxGameSlugLength        = 150
	MaxGameDescriptionLength = 1000
	MaxGameThumbnailLength   = 500
)

var validSlugRegex = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// ValidateSlug verifica que el slug sea URL-safe y libre de secuencias de path traversal.
func ValidateSlug(slug string) error {
	if slug == "" {
		return errors.New("game slug cannot be empty")
	}
	if len(slug) > MaxGameSlugLength {
		return errors.New("game slug exceeds maximum length of 150 characters")
	}
	if !validSlugRegex.MatchString(slug) {
		return errors.New("game slug must contain only lowercase alphanumeric characters and single hyphens")
	}
	return nil
}

// Category representa una etiqueta de clasificacion para los minijuegos.
type Category struct {
	ID          int
	Name        string
	Description *string
	Slug        string
}

// Game representa un minijuego registrado en el catalogo de la plataforma.
type Game struct {
	ID            int
	Name          string
	Slug          string
	Description   string
	ThumbnailSlug string
	BundleURL     *string
	IsActive      bool
	CreatedAt     time.Time
	Categories    []Category
}

// NewGame crea y valida una nueva entidad Game.
func NewGame(name, slug, description, thumbnailSlug string) (*Game, error) {
	name = strings.TrimSpace(name)
	slug = strings.ToLower(strings.TrimSpace(slug))
	description = strings.TrimSpace(description)
	thumbnailSlug = strings.TrimSpace(thumbnailSlug)

	if name == "" {
		return nil, errors.New("game name cannot be empty")
	}
	if utf8.RuneCountInString(name) > MaxGameNameLength {
		return nil, errors.New("game name exceeds maximum length of 150 characters")
	}
	if err := ValidateSlug(slug); err != nil {
		return nil, err
	}
	if description == "" {
		return nil, errors.New("game description cannot be empty")
	}
	if utf8.RuneCountInString(description) > MaxGameDescriptionLength {
		return nil, errors.New("game description exceeds maximum length of 1000 characters")
	}
	if thumbnailSlug == "" {
		return nil, errors.New("game thumbnail slug cannot be empty")
	}
	if len(thumbnailSlug) > MaxGameThumbnailLength {
		return nil, errors.New("game thumbnail slug exceeds maximum length of 500 characters")
	}

	return &Game{
		Name:          name,
		Slug:          slug,
		Description:   description,
		ThumbnailSlug: thumbnailSlug,
		IsActive:      true,
		CreatedAt:     time.Now().UTC(),
		Categories:    []Category{},
	}, nil
}

// NewCategory crea y valida una nueva entidad Category.
func NewCategory(name, slug string, description *string) (*Category, error) {
	name = strings.TrimSpace(name)
	slug = strings.TrimSpace(slug)

	if name == "" {
		return nil, errors.New("category name cannot be empty")
	}
	if slug == "" {
		return nil, errors.New("category slug cannot be empty")
	}

	return &Category{
		Name:        name,
		Description: description,
		Slug:        slug,
	}, nil
}
