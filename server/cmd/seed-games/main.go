package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/toby-minigames/server/internal/infrastructure/config"
	gamesApp "github.com/toby-minigames/server/internal/modules/games/application"
	gamesDomain "github.com/toby-minigames/server/internal/modules/games/domain"
	gamesInfra "github.com/toby-minigames/server/internal/modules/games/infrastructure"
	"github.com/toby-minigames/server/internal/shared/database"
	"github.com/toby-minigames/server/internal/shared/storage"
	localstorage "github.com/toby-minigames/server/internal/shared/storage/local"
)

type gameSeed struct {
	slug          string
	bundleFile    string
	thumbnailFile string
}

var gameSeeds = []gameSeed{
	{slug: "trivia", bundleFile: "trivia.zip", thumbnailFile: "mascot_bubble.png"},
	{slug: "memory", bundleFile: "memory.zip", thumbnailFile: "mascot_cyan.png"},
}

var storeSeeds = []struct {
	blobPath   string
	sourceFile string
}{
	{blobPath: "store/toby-gold.png", sourceFile: "mascot_toby.png"},
	{blobPath: "store/toby-space.png", sourceFile: "mascot_bubble.png"},
}

func main() {
	bundlesDir := flag.String("bundles-dir", "games/bundles", "directory containing the game ZIP bundles")
	assetsDir := flag.String("assets-dir", "client/web/public/assets", "directory containing game thumbnail images")
	flag.Parse()

	if err := run(*bundlesDir, *assetsDir); err != nil {
		log.Fatal(err)
	}
}

func run(bundlesDir, assetsDir string) error {
	cfg := config.Load()
	db, err := database.NewConnection(cfg.DatabaseURL, cfg.Environment, database.DefaultPoolConfig())
	if err != nil {
		return fmt.Errorf("connect database: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return fmt.Errorf("get database connection: %w", err)
	}
	defer sqlDB.Close()

	blobStore, err := newBlobStorage(cfg)
	if err != nil {
		return fmt.Errorf("initialize blob storage: %w", err)
	}
	gameRepo := gamesInfra.NewPostgresGameRepository(db)
	assetsService := gamesApp.NewGameAssetsService(gameRepo, blobStore)
	ctx := context.Background()

	for _, seed := range gameSeeds {
		game, err := gameRepo.FindBySlug(ctx, seed.slug)
		if err != nil {
			return fmt.Errorf("find seeded game %q: %w", seed.slug, err)
		}

		if err := ensureBundle(ctx, assetsService, blobStore, game, filepath.Join(bundlesDir, seed.bundleFile)); err != nil {
			return fmt.Errorf("seed %s bundle: %w", seed.slug, err)
		}
		if err := ensureThumbnail(ctx, assetsService, blobStore, game, filepath.Join(assetsDir, seed.thumbnailFile)); err != nil {
			return fmt.Errorf("seed %s thumbnail: %w", seed.slug, err)
		}
	}
	for _, seed := range storeSeeds {
		if err := ensureStorageAsset(ctx, blobStore, filepath.Join(assetsDir, seed.sourceFile), seed.blobPath); err != nil {
			return fmt.Errorf("seed store asset %s: %w", seed.blobPath, err)
		}
	}

	return nil
}

func newBlobStorage(cfg *config.Config) (storage.BlobStorage, error) {
	switch strings.ToLower(strings.TrimSpace(cfg.StorageDriver)) {
	case "", "local":
		return localstorage.New(cfg.StorageLocalDir, cfg.StoragePublicURL)
	case "upstash":
		return storage.NewUpstashStorage(cfg.UpstashBlobToken)
	default:
		return nil, fmt.Errorf("unsupported STORAGE_DRIVER: %s", cfg.StorageDriver)
	}
}

func ensureBundle(ctx context.Context, service *gamesApp.GameAssetsService, blobStore storage.BlobStorage, game *gamesDomain.Game, sourcePath string) error {
	if game.BundleURL != nil {
		if blobPath, ok := assetBlobPath(*game.BundleURL, "games/"+game.Slug+"/"); ok {
			if _, err := blobStore.Stat(ctx, blobPath); err == nil {
				return nil
			} else if !errors.Is(err, storage.ErrNotFound) {
				return fmt.Errorf("check existing bundle: %w", err)
			}
		}
	}

	file, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("open bundle %q: %w", sourcePath, err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat bundle %q: %w", sourcePath, err)
	}
	if _, err := service.UploadBundle(ctx, game.Slug, file, info.Size()); err != nil {
		return fmt.Errorf("upload bundle: %w", err)
	}
	return nil
}

func ensureThumbnail(ctx context.Context, service *gamesApp.GameAssetsService, blobStore storage.BlobStorage, game *gamesDomain.Game, sourcePath string) error {
	if blobPath, ok := assetBlobPath(game.ThumbnailSlug, "games/"+game.Slug+"/"); ok {
		if _, err := blobStore.Stat(ctx, blobPath); err == nil {
			return nil
		} else if !errors.Is(err, storage.ErrNotFound) {
			return fmt.Errorf("check existing thumbnail: %w", err)
		}
	}

	file, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("open thumbnail %q: %w", sourcePath, err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat thumbnail %q: %w", sourcePath, err)
	}
	if _, err := service.UploadThumbnail(ctx, game.Slug, file, info.Size()); err != nil {
		return fmt.Errorf("upload thumbnail: %w", err)
	}
	return nil
}

func ensureStorageAsset(ctx context.Context, blobStore storage.BlobStorage, sourcePath, blobPath string) error {
	if _, err := blobStore.Stat(ctx, blobPath); err == nil {
		return nil
	} else if !errors.Is(err, storage.ErrNotFound) {
		return fmt.Errorf("check existing asset: %w", err)
	}

	file, err := os.Open(sourcePath)
	if err != nil {
		return fmt.Errorf("open asset %q: %w", sourcePath, err)
	}
	defer file.Close()

	if _, err := blobStore.Put(ctx, blobPath, file, &storage.PutOptions{ContentType: "image/png"}); err != nil {
		return fmt.Errorf("upload asset: %w", err)
	}
	return nil
}

func assetBlobPath(assetURL, marker string) (string, bool) {
	parsed, err := url.Parse(assetURL)
	if err != nil {
		return "", false
	}
	index := strings.Index(parsed.Path, marker)
	if index < 0 {
		return "", false
	}
	return path.Clean(parsed.Path[index:]), true
}
