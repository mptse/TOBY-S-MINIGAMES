package dto

import (
	"testing"

	"github.com/toby-minigames/server/internal/modules/games/domain"
)

func TestGameResponsesExposeBundleThroughSecureProxy(t *testing.T) {
	bundleURL := "https://cdn.example.test/games/trivia/v-123/index.html"
	game := &domain.Game{
		Slug:      "trivia",
		BundleURL: &bundleURL,
	}

	got := FromDomainGameDetail(game).BundleURL
	if got == nil || *got != "/game-bundles/games/trivia/v-123/index.html" {
		t.Fatalf("BundleURL = %v, want secure proxy URL", got)
	}
}

func TestGameResponsesOmitInvalidBundleURL(t *testing.T) {
	bundleURL := "javascript:alert(1)"
	game := &domain.Game{
		Slug:      "trivia",
		BundleURL: &bundleURL,
	}

	if got := FromDomainGameSummary(game).BundleURL; got != nil {
		t.Fatalf("BundleURL = %q, want nil for invalid URL", *got)
	}
}
