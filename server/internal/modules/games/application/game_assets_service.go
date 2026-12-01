package application

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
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
)

var allowedThumbnailMIMEs = map[string]string{
	"image/png":  ".png",
	"image/jpeg": ".jpg",
	"image/webp": ".webp",
}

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
	if file == nil || size <= 0 {
		return nil, appErrors.Validation("invalid thumbnail file", "file must not be empty")
	}
	if size > MaxThumbnailBytes {
		return nil, appErrors.Validation("thumbnail exceeds maximum size", "maximum allowed size is 2MB")
	}

	head := make([]byte, 512)
	n, readErr := io.ReadFull(file, head)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return nil, appErrors.Internal("failed to read thumbnail header")
	}
	head = head[:n]

	mimeType := http.DetectContentType(head)
	ext, ok := allowedThumbnailMIMEs[mimeType]
	if !ok {
		return nil, appErrors.Validation("unsupported thumbnail format", "allowed formats: png, jpeg, webp")
	}

	game, err := s.findGame(ctx, slug)
	if err != nil {
		return nil, err
	}

	blobPath := fmt.Sprintf("games/%s/thumbnail-%d%s", game.Slug, time.Now().UTC().UnixMilli(), ext)
	info, err := s.blobStorage.Put(ctx, blobPath, io.MultiReader(bytes.NewReader(head), file), &storage.PutOptions{
		ContentType: mimeType,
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
		_ = s.blobStorage.Delete(ctx, info.Path)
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
	var indexURL string
	uploadedPaths := make([]string, 0, len(entries))

	for _, entry := range entries {
		info, err := s.uploadZipEntry(ctx, versionPrefix, entry)
		if err != nil {
			for _, p := range uploadedPaths {
				_ = s.blobStorage.Delete(ctx, p)
			}
			return nil, err
		}
		uploadedPaths = append(uploadedPaths, info.Path)
		if entry.cleanRel == "index.html" {
			indexURL = info.URL
			if indexURL == "" {
				indexURL = info.Path
			}
		}
	}

	game.BundleURL = &indexURL
	if err := s.gameRepo.Update(ctx, game); err != nil {
		for _, p := range uploadedPaths {
			_ = s.blobStorage.Delete(ctx, p)
		}
		return nil, appErrors.Internal("failed to update game bundle_url")
	}

	return game, nil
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
		entries = append(entries, validatedZipEntry{
			file:        f,
			cleanRel:    cleanRel,
			contentType: contentType,
		})
	}

	if !hasIndexHTML {
		return nil, appErrors.Validation("missing index.html", "bundle root must contain index.html")
	}
	return entries, nil
}

func sanitizeZipEntryPath(rawName string) (string, error) {
	normalized := strings.ReplaceAll(rawName, "\\", "/")
	if strings.HasPrefix(normalized, "/") || strings.Contains(normalized, ":") {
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
	cleanSlug := strings.TrimSpace(slug)
	if cleanSlug == "" {
		return nil, appErrors.Validation("game slug is required", nil)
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
