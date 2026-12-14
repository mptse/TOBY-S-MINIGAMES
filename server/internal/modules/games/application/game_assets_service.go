package application

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/toby-minigames/server/internal/modules/games/domain"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/storage"
)

const (
	MaxThumbnailBytes          int64 = 2 * 1024 * 1024
	MaxBundleZipBytes          int64 = 5 * 1024 * 1024
	MaxBundleUncompressedBytes int64 = 20 * 1024 * 1024
	MaxBundleFiles                   = 200
	bundleUploadConcurrency          = 5
)

var unsafeSVGPattern = regexp.MustCompile(`(?i)(<\s*script\b|<\s*foreignobject\b|javascript:|on[a-z]+\s*=)`)

var allowedBundleExts = map[string]string{
	".html":  "text/html; charset=utf-8",
	".js":    "application/javascript; charset=utf-8",
	".mjs":   "application/javascript; charset=utf-8",
	".css":   "text/css; charset=utf-8",
	".json":  "application/json; charset=utf-8",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".jpeg":  "image/jpeg",
	".webp":  "image/webp",
	".svg":   "image/svg+xml",
	".mp3":   "audio/mpeg",
	".ogg":   "audio/ogg",
	".wav":   "audio/wav",
	".woff2": "font/woff2",
}

// GameAssetsService gestiona la subida segura de miniaturas y paquetes de minijuegos.
type GameAssetsService struct {
	gameRepo    domain.GameRepository
	blobStorage storage.BlobStorage
}

// NewGameAssetsService crea una nueva instancia de GameAssetsService.
func NewGameAssetsService(gameRepo domain.GameRepository, blobStorage storage.BlobStorage) *GameAssetsService {
	return &GameAssetsService{
		gameRepo:    gameRepo,
		blobStorage: blobStorage,
	}
}

// UploadThumbnail valida la imagen y actualiza thumbnail_slug del minijuego sin reiniciar el servidor.
func (s *GameAssetsService) UploadThumbnail(ctx context.Context, slug string, file io.Reader, size int64) (*domain.Game, error) {
	if s.blobStorage == nil {
		return nil, appErrors.Internal("storage service is not configured")
	}

	img, err := storage.ReadAndValidateImage(file, size, MaxThumbnailBytes)
	if err != nil {
		var valErr *storage.ErrImageValidation
		if errors.As(err, &valErr) {
			return nil, appErrors.Validation(valErr.Message, valErr.Detail)
		}
		return nil, appErrors.Internal("failed to read thumbnail stream")
	}

	game, err := s.findGame(ctx, slug)
	if err != nil {
		return nil, err
	}

	blobPath := fmt.Sprintf("games/%s/thumbnail-%d%s", game.Slug, time.Now().UTC().UnixMilli(), img.Extension)
	info, err := s.blobStorage.Put(ctx, blobPath, bytes.NewReader(img.Data), &storage.PutOptions{
		ContentType: img.ContentType,
		Metadata:    map[string]string{"game_slug": game.Slug},
	})
	if err != nil {
		return nil, appErrors.Internal("failed to store game thumbnail")
	}

	oldThumb := game.ThumbnailSlug
	game.ThumbnailSlug = info.URL
	if game.ThumbnailSlug == "" {
		game.ThumbnailSlug = info.Path
	}

	if err := s.gameRepo.Update(ctx, game); err != nil {
		cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		_ = s.blobStorage.Delete(cleanCtx, info.Path)
		return nil, appErrors.Internal("failed to update game thumbnail")
	}

	if oldRel := extractGameAssetBlobPath(oldThumb, game.Slug); oldRel != "" && oldRel != info.Path {
		_ = s.blobStorage.Delete(ctx, oldRel)
	}

	return game, nil
}

// UploadBundle valida un paquete .zip (<=5MB, sin Zip Slip/Zip Bomb, whitelist de extensiones),
// sube sus assets a BlobStorage y actualiza bundle_url en caliente.
func (s *GameAssetsService) UploadBundle(ctx context.Context, slug string, zipReader io.Reader, size int64) (*domain.Game, error) {
	if s.blobStorage == nil {
		return nil, appErrors.Internal("storage service is not configured")
	}
	if zipReader == nil || size <= 0 {
		return nil, appErrors.Validation("invalid bundle file", "zip file must not be empty")
	}
	if size > MaxBundleZipBytes {
		return nil, appErrors.Validation("bundle exceeds maximum size", "maximum allowed zip size is 5MB")
	}

	game, err := s.findGame(ctx, slug)
	if err != nil {
		return nil, err
	}

	rawZip, err := io.ReadAll(io.LimitReader(zipReader, MaxBundleZipBytes+1))
	if err != nil {
		return nil, appErrors.Internal("failed to read zip bundle")
	}
	if int64(len(rawZip)) > MaxBundleZipBytes {
		return nil, appErrors.Validation("bundle exceeds maximum size", "maximum allowed zip size is 5MB")
	}

	zr, err := zip.NewReader(bytes.NewReader(rawZip), int64(len(rawZip)))
	if err != nil {
		return nil, appErrors.Validation("invalid zip archive", err.Error())
	}

	entries, err := validateZipEntries(zr)
	if err != nil {
		return nil, err
	}

	versionPrefix := fmt.Sprintf("games/%s/v-%d", game.Slug, time.Now().UTC().UnixMilli())
	uploadedPaths, uploadedIndexURL, err := s.uploadBundleEntries(ctx, versionPrefix, entries)
	if err != nil {
		s.cleanupUploadedPaths(ctx, uploadedPaths)
		return nil, err
	}
	if uploadedIndexURL == "" {
		s.cleanupUploadedPaths(ctx, uploadedPaths)
		return nil, appErrors.Internal("failed to locate uploaded bundle index")
	}

	var oldBundlePrefix string
	if game.BundleURL != nil {
		oldBundlePrefix = extractBundleVersionPrefix(*game.BundleURL, game.Slug)
	}

	bundleURL := fmt.Sprintf("/game-bundles/%s/index.html", versionPrefix)
	game.BundleURL = &bundleURL
	if err := s.gameRepo.Update(ctx, game); err != nil {
		s.cleanupUploadedPaths(ctx, uploadedPaths)
		return nil, appErrors.Internal("failed to update game bundle_url")
	}

	if oldBundlePrefix != "" && oldBundlePrefix != versionPrefix {
		if deleter, ok := s.blobStorage.(storage.PrefixDeleter); ok {
			_ = deleter.DeletePrefix(ctx, oldBundlePrefix)
		}
	}

	return game, nil
}

func (s *GameAssetsService) uploadBundleEntries(ctx context.Context, versionPrefix string, entries []validatedZipEntry) ([]string, string, error) {
	workers := bundleUploadConcurrency
	if len(entries) < workers {
		workers = len(entries)
	}

	jobs := make(chan validatedZipEntry, len(entries))
	for _, entry := range entries {
		jobs <- entry
	}
	close(jobs)

	var (
		mu            sync.Mutex
		uploadedPaths = make([]string, 0, len(entries))
		indexURL      string
		firstErr      error
	)

	uploadCtx, cancel := context.WithCancel(ctx)
	defer cancel()

	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for entry := range jobs {
				if uploadCtx.Err() != nil {
					return
				}
				info, err := s.uploadZipEntry(uploadCtx, versionPrefix, entry)
				mu.Lock()
				if err != nil {
					if firstErr == nil {
						firstErr = err
						cancel()
					}
					mu.Unlock()
					return
				}
				uploadedPaths = append(uploadedPaths, info.Path)
				if entry.cleanRel == "index.html" {
					indexURL = info.URL
					if indexURL == "" {
						indexURL = info.Path
					}
				}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if firstErr != nil {
		return uploadedPaths, "", firstErr
	}
	return uploadedPaths, indexURL, nil
}

func (s *GameAssetsService) cleanupUploadedPaths(ctx context.Context, paths []string) {
	if len(paths) == 0 {
		return
	}
	cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	for _, p := range paths {
		_ = s.blobStorage.Delete(cleanCtx, p)
	}
}

type validatedZipEntry struct {
	file        *zip.File
	cleanRel    string
	contentType string
}

func validateZipEntries(zr *zip.Reader) ([]validatedZipEntry, error) {
	if len(zr.File) == 0 {
		return nil, appErrors.Validation("empty zip archive", "bundle must contain index.html")
	}
	if len(zr.File) > MaxBundleFiles {
		return nil, appErrors.Validation("bundle has too many files", fmt.Sprintf("maximum allowed files is %d", MaxBundleFiles))
	}

	var totalUncompressed uint64
	hasIndexHTML := false
	entries := make([]validatedZipEntry, 0, len(zr.File))
	seenPaths := make(map[string]struct{}, len(zr.File))
	hasGameModule := false

	for _, f := range zr.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if f.Mode()&os.ModeSymlink != 0 {
			return nil, appErrors.Validation("symlinks are not allowed in bundle", f.Name)
		}

		cleanRel, err := sanitizeZipEntryPath(f.Name)
		if err != nil {
			return nil, err
		}
		if _, exists := seenPaths[cleanRel]; exists {
			return nil, appErrors.Validation("duplicate zip entry path", cleanRel)
		}
		seenPaths[cleanRel] = struct{}{}

		ext := strings.ToLower(filepath.Ext(cleanRel))
		contentType, allowed := allowedBundleExts[ext]
		if !allowed {
			return nil, appErrors.Validation("disallowed file type in bundle", fmt.Sprintf("%s (%s)", cleanRel, ext))
		}
		if contentType == "" {
			contentType = mime.TypeByExtension(ext)
		}

		if f.UncompressedSize64 > uint64(MaxBundleUncompressedBytes) {
			return nil, appErrors.Validation("bundle uncompressed size exceeds limit", "maximum total uncompressed size is 20MB")
		}
		totalUncompressed += f.UncompressedSize64
		if totalUncompressed > uint64(MaxBundleUncompressedBytes) {
			return nil, appErrors.Validation("bundle uncompressed size exceeds limit", "maximum total uncompressed size is 20MB")
		}

		if cleanRel == "index.html" {
			hasIndexHTML = true
		}
		if cleanRel == "game.js" {
			hasGameModule = true
		}
		entries = append(entries, validatedZipEntry{
			file:        f,
			cleanRel:    cleanRel,
			contentType: contentType,
		})
	}

	if !hasIndexHTML {
		return nil, appErrors.Validation("missing index.html", "bundle root must contain index.html")
	}
	if !hasGameModule {
		return nil, appErrors.Validation("missing game.js", "bundle root must contain the game module")
	}
	return entries, nil
}

func sanitizeZipEntryPath(rawName string) (string, error) {
	normalized := strings.ReplaceAll(rawName, "\\", "/")
	if strings.HasPrefix(normalized, "/") || strings.Contains(normalized, ":") || strings.ContainsRune(normalized, '\x00') {
		return "", appErrors.Validation("invalid zip entry path", rawName)
	}
	for _, seg := range strings.Split(normalized, "/") {
		if seg == ".." || strings.HasPrefix(seg, ".") && seg != "." {
			return "", appErrors.Validation("disallowed zip entry path", rawName)
		}
	}
	cleanRel := strings.TrimPrefix(path.Clean("/"+normalized), "/")
	if cleanRel == "" || cleanRel == "." {
		return "", appErrors.Validation("invalid zip entry path", rawName)
	}
	return cleanRel, nil
}

func (s *GameAssetsService) uploadZipEntry(ctx context.Context, versionPrefix string, entry validatedZipEntry) (*storage.BlobInfo, error) {
	rc, err := entry.file.Open()
	if err != nil {
		return nil, appErrors.Internal("failed to open zip entry")
	}
	defer func() {
		_ = rc.Close()
	}()

	limited := io.LimitReader(rc, MaxBundleUncompressedBytes+1)
	data, err := io.ReadAll(limited)
	if err != nil {
		return nil, appErrors.Internal("failed to read zip entry")
	}
	if int64(len(data)) > MaxBundleUncompressedBytes {
		return nil, appErrors.Validation("bundle uncompressed size exceeds limit", "maximum total uncompressed size is 20MB")
	}
	if entry.contentType == "image/svg+xml" && unsafeSVGPattern.Match(data) {
		return nil, appErrors.Validation("unsafe svg content in bundle", entry.cleanRel)
	}

	blobPath := versionPrefix + "/" + entry.cleanRel
	info, err := s.blobStorage.Put(ctx, blobPath, bytes.NewReader(data), &storage.PutOptions{
		ContentType: entry.contentType,
	})
	if err != nil {
		return nil, appErrors.Internal("failed to store bundle asset")
	}
	return info, nil
}

func (s *GameAssetsService) findGame(ctx context.Context, slug string) (*domain.Game, error) {
	cleanSlug := strings.ToLower(strings.TrimSpace(slug))
	if err := domain.ValidateSlug(cleanSlug); err != nil {
		return nil, appErrors.Validation(err.Error(), nil)
	}
	game, err := s.gameRepo.FindBySlug(ctx, cleanSlug)
	if err != nil {
		if errors.Is(err, domain.ErrGameNotFound) {
			return nil, appErrors.NotFound("game not found")
		}
		return nil, appErrors.Internal("failed to fetch game")
	}
	return game, nil
}

func extractGameAssetBlobPath(assetURL, slug string) string {
	marker := "games/" + slug + "/"
	if strings.HasPrefix(assetURL, marker) {
		return assetURL
	}
	if idx := strings.Index(assetURL, "/"+marker); idx != -1 {
		return strings.TrimPrefix(assetURL[idx:], "/")
	}
	return ""
}

func extractBundleVersionPrefix(bundleURL, slug string) string {
	rel := extractGameAssetBlobPath(bundleURL, slug)
	if rel == "" {
		return ""
	}
	prefix := "games/" + slug + "/v-"
	if !strings.HasPrefix(rel, prefix) {
		return ""
	}
	return path.Dir(rel)
}
