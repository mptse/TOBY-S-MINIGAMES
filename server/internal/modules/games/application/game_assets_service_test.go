package application

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/toby-minigames/server/internal/modules/games/domain"
	"github.com/toby-minigames/server/internal/shared/storage"
	localstorage "github.com/toby-minigames/server/internal/shared/storage/local"
)

type stubGameRepo struct {
	games map[string]*domain.Game
}

func (r *stubGameRepo) Create(_ context.Context, g *domain.Game) error {
	r.games[g.Slug] = g
	return nil
}

func (r *stubGameRepo) Update(_ context.Context, g *domain.Game) error {
	r.games[g.Slug] = g
	return nil
}

func (r *stubGameRepo) FindByID(_ context.Context, id int) (*domain.Game, error) {
	for _, g := range r.games {
		if g.ID == id {
			return g, nil
		}
	}
	return nil, domain.ErrGameNotFound
}

func (r *stubGameRepo) FindBySlug(_ context.Context, slug string) (*domain.Game, error) {
	g, ok := r.games[slug]
	if !ok {
		return nil, domain.ErrGameNotFound
	}
	return g, nil
}

func (r *stubGameRepo) ListActive(_ context.Context) ([]*domain.Game, error) {
	return nil, nil
}

func (r *stubGameRepo) ListActiveByCategory(_ context.Context, _ string) ([]*domain.Game, error) {
	return nil, nil
}

func buildTestZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip.Create(%q) error = %v", name, err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("zip.Write(%q) error = %v", name, err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip.Close() error = %v", err)
	}
	return buf.Bytes()
}

func TestGameAssetsService_UploadThumbnail(t *testing.T) {
	ctx := context.Background()
	store, err := localstorage.New(t.TempDir(), "http://localhost:8080/uploads")
	if err != nil {
		t.Fatalf("localstorage.New() error = %v", err)
	}

	game, _ := domain.NewGame("Trivia", "trivia", "Juego de trivia", "trivia_thumb.png")
	game.ID = 1
	repo := &stubGameRepo{games: map[string]*domain.Game{"trivia": game}}
	svc := NewGameAssetsService(repo, store)

	pngBytes := []byte{
		0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A,
		0x00, 0x00, 0x00, 0x0D, 0x49, 0x48, 0x44, 0x52,
		0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
		0x08, 0x06, 0x00, 0x00, 0x00, 0x1F, 0x15, 0xC4,
		0x89, 0x00, 0x00, 0x00, 0x00, 0x49, 0x45, 0x4E,
		0x44, 0xAE, 0x42, 0x60, 0x82,
	}

	updated, err := svc.UploadThumbnail(ctx, "trivia", bytes.NewReader(pngBytes), int64(len(pngBytes)))
	if err != nil {
		t.Fatalf("UploadThumbnail() error = %v", err)
	}
	if !strings.HasPrefix(updated.ThumbnailSlug, "http://localhost:8080/uploads/games/trivia/thumbnail-") {
		t.Fatalf("ThumbnailSlug = %q, unexpected", updated.ThumbnailSlug)
	}

	firstPath := extractGameAssetBlobPath(updated.ThumbnailSlug, "trivia")
	if _, err := store.Stat(ctx, firstPath); err != nil {
		t.Fatalf("Stat(%q) error = %v", firstPath, err)
	}

	if _, err := svc.UploadThumbnail(ctx, "trivia", strings.NewReader("not-image"), 9); err == nil {
		t.Error("expected error for invalid thumbnail format")
	}
	if _, err := svc.UploadThumbnail(ctx, "trivia", bytes.NewReader(pngBytes), MaxThumbnailBytes+1); err == nil {
		t.Error("expected error for oversized thumbnail")
	}
}

func TestGameAssetsService_UploadBundle(t *testing.T) {
	ctx := context.Background()
	store, err := localstorage.New(t.TempDir(), "http://localhost:8080/uploads")
	if err != nil {
		t.Fatalf("localstorage.New() error = %v", err)
	}

	game, _ := domain.NewGame("Trivia", "trivia", "Juego de trivia", "trivia_thumb.png")
	game.ID = 1
	repo := &stubGameRepo{games: map[string]*domain.Game{"trivia": game}}
	svc := NewGameAssetsService(repo, store)

	validZip := buildTestZip(t, map[string]string{
		"index.html": "<html><body>Trivia</body></html>",
		"game.js":    "export function mount() {}",
	})
	updated, err := svc.UploadBundle(ctx, "trivia", bytes.NewReader(validZip), int64(len(validZip)))
	if err != nil {
		t.Fatalf("UploadBundle() error = %v", err)
	}
	if updated.BundleURL == nil || !strings.HasPrefix(*updated.BundleURL, "/game-bundles/games/trivia/v-") || !strings.HasSuffix(*updated.BundleURL, "/index.html") {
		t.Fatalf("BundleURL = %v, want the secure bundle proxy URL", updated.BundleURL)
	}

	// Reject zip without index.html
	noIndexZip := buildTestZip(t, map[string]string{"js/main.js": "console.log(1)"})
	if _, err := svc.UploadBundle(ctx, "trivia", bytes.NewReader(noIndexZip), int64(len(noIndexZip))); err == nil {
		t.Error("expected error when index.html is missing")
	}

	// Reject disallowed extension (.sh)
	badExtZip := buildTestZip(t, map[string]string{"index.html": "ok", "game.js": "export function mount() {}", "hack.sh": "not allowed"})
	if _, err := svc.UploadBundle(ctx, "trivia", bytes.NewReader(badExtZip), int64(len(badExtZip))); err == nil {
		t.Error("expected error for disallowed .sh file")
	}

	// Reject zip slip
	slipZip := buildTestZip(t, map[string]string{"index.html": "ok", "../evil.js": "bad"})
	if _, err := svc.UploadBundle(ctx, "trivia", bytes.NewReader(slipZip), int64(len(slipZip))); err == nil {
		t.Error("expected error for zip slip path")
	}

	// Reject unsafe SVG containing <script>
	xssSVGZip := buildTestZip(t, map[string]string{
		"index.html": "<html></html>",
		"game.js":    "export function mount() {}",
		"icon.svg":   "<svg><script>alert(1)</script></svg>",
	})
	if _, err := svc.UploadBundle(ctx, "trivia", bytes.NewReader(xssSVGZip), int64(len(xssSVGZip))); err == nil {
		t.Error("expected error for unsafe svg with script tag")
	}

	// Reject invalid slug with traversal characters
	if _, err := svc.UploadBundle(ctx, "../evil", bytes.NewReader(validZip), int64(len(validZip))); err == nil {
		t.Error("expected error for invalid traversal slug")
	}

	missingModuleZip := buildTestZip(t, map[string]string{"index.html": "<html></html>"})
	if _, err := svc.UploadBundle(ctx, "trivia", bytes.NewReader(missingModuleZip), int64(len(missingModuleZip))); err == nil {
		t.Error("expected error when root game.js is missing")
	}

	duplicateZip := func() []byte {
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		for _, name := range []string{"game.js", "./game.js", "index.html"} {
			writer, err := zw.Create(name)
			if err != nil {
				t.Fatalf("zip.Create(%q) error = %v", name, err)
			}
			if _, err := writer.Write([]byte("entry")); err != nil {
				t.Fatalf("zip.Write(%q) error = %v", name, err)
			}
		}
		if err := zw.Close(); err != nil {
			t.Fatalf("zip.Close() error = %v", err)
		}
		return buf.Bytes()
	}()
	if _, err := svc.UploadBundle(ctx, "trivia", bytes.NewReader(duplicateZip), int64(len(duplicateZip))); err == nil {
		t.Error("expected error for duplicate normalized zip paths")
	}

	// Verify ErrNotFound check on non-existent game
	if _, err := svc.UploadBundle(ctx, "missing", bytes.NewReader(validZip), int64(len(validZip))); err == nil {
		t.Error("expected error for missing game")
	}

	// Ensure unused import check doesn't fail
	_ = errors.Is(storage.ErrNotFound, storage.ErrNotFound)
}

func TestGameAssetsService_RealBundles(t *testing.T) {
	ctx := context.Background()
	store, err := localstorage.New(t.TempDir(), "http://localhost:8080/uploads")
	if err != nil {
		t.Fatalf("localstorage.New() error = %v", err)
	}

	for _, slug := range []string{"memory", "trivia"} {
		bundlePath := filepath.Join("..", "..", "..", "..", "..", "games", "bundles", slug+".zip")
		raw, err := os.ReadFile(bundlePath)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				t.Skipf("%s not packed yet; skipping", bundlePath)
			}
			t.Fatalf("ReadFile(%q) error = %v", bundlePath, err)
		}

		game, _ := domain.NewGame(strings.ToUpper(slug), slug, "Minijuego "+slug, slug+"-thumb.png")
		game.ID = 1
		repo := &stubGameRepo{games: map[string]*domain.Game{slug: game}}
		svc := NewGameAssetsService(repo, store)

		updated, err := svc.UploadBundle(ctx, slug, bytes.NewReader(raw), int64(len(raw)))
		if err != nil {
			t.Fatalf("UploadBundle(%q) error = %v", slug, err)
		}
		if updated.BundleURL == nil || !strings.HasSuffix(*updated.BundleURL, "/index.html") {
			t.Fatalf("BundleURL for %q = %v, want /index.html suffix", slug, updated.BundleURL)
		}
	}
}
