package domain

import (
	"strings"
	"testing"
)

func TestValidateSlug(t *testing.T) {
	valid := []string{"trivia", "memory-match", "game-2026-v1", "a"}
	for _, s := range valid {
		if err := ValidateSlug(s); err != nil {
			t.Errorf("ValidateSlug(%q) unexpected error: %v", s, err)
		}
	}

	invalid := []string{
		"",
		"../evil",
		"games/trivia",
		"Trivia",
		"game_one",
		"-leading",
		"trailing-",
		"double--hyphen",
		strings.Repeat("a", MaxGameSlugLength+1),
	}
	for _, s := range invalid {
		if err := ValidateSlug(s); err == nil {
			t.Errorf("ValidateSlug(%q) expected error, got nil", s)
		}
	}
}

func TestNewGame_Validation(t *testing.T) {
	if _, err := NewGame("Trivia", "../../etc/passwd", "desc", "thumb.png"); err == nil {
		t.Error("NewGame() expected error for traversal slug")
	}
	if _, err := NewGame(strings.Repeat("x", MaxGameNameLength+1), "trivia", "desc", "thumb.png"); err == nil {
		t.Error("NewGame() expected error for oversized name")
	}
	if _, err := NewGame(strings.Repeat("😀", MaxGameNameLength+1), "trivia", "desc", "thumb.png"); err == nil {
		t.Error("NewGame() expected error for oversized Unicode name")
	}
	if _, err := NewGame("Trivia", "trivia", strings.Repeat("x", MaxGameDescriptionLength+1), "thumb.png"); err == nil {
		t.Error("NewGame() expected error for oversized description")
	}
	if _, err := NewGame("Trivia", "trivia", "desc", strings.Repeat("é", MaxGameThumbnailLength/2+1)); err == nil {
		t.Error("NewGame() expected error for thumbnail slug exceeding byte limit")
	}
	g, err := NewGame("Trivia", "trivia", "Juego de trivia", "thumb.png")
	if err != nil {
		t.Fatalf("NewGame() unexpected error: %v", err)
	}
	if g.Slug != "trivia" || !g.IsActive {
		t.Errorf("unexpected game created: %+v", g)
	}
}
