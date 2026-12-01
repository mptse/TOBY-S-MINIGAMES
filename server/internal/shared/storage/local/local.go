package local

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/toby-minigames/server/internal/shared/storage"
)

// DefaultBaseDir es el directorio por defecto cuando no se especifica baseDir.
const DefaultBaseDir = "uploads"

// Storage implementa storage.BlobStorage almacenando archivos en el sistema de archivos local.
type Storage struct {
	baseDir string
	baseURL string
}

// New crea una instancia de almacenamiento local en baseDir.
// Si baseDir está vacío, usa DefaultBaseDir y lo crea automáticamente.
// baseURL es opcional y se usa para construir URLs públicas (ej. "http://localhost:8080/uploads").
func New(baseDir, baseURL string) (*Storage, error) {
	if strings.TrimSpace(baseDir) == "" {
		baseDir = DefaultBaseDir
	}

	absDir, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, fmt.Errorf("storage/local: resolve baseDir: %w", err)
	}

	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return nil, fmt.Errorf("storage/local: create baseDir: %w", err)
	}

	return &Storage{
		baseDir: absDir,
		baseURL: strings.TrimRight(baseURL, "/"),
	}, nil
}

func (s *Storage) Put(ctx context.Context, blobPath string, data io.Reader, opts *storage.PutOptions) (*storage.BlobInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if data == nil {
		return nil, errors.New("storage/local: data reader cannot be nil")
	}

	cleanRel, fullPath, err := s.resolvePath(blobPath)
	if err != nil {
		return nil, err
	}

	written, err := writeFileAtomically(fullPath, data)
	if err != nil {
		return nil, err
	}

	contentType, metadata := extractPutOptions(opts)
	if contentType == "" {
		contentType = detectContentType(cleanRel, written.header)
	}

	if err := s.writeMeta(cleanRel, fileMeta{
		ContentType: contentType,
		ETag:        written.etag,
		Metadata:    metadata,
	}); err != nil {
		return nil, err
	}

	return &storage.BlobInfo{
		Path:         cleanRel,
		URL:          s.publicURL(cleanRel),
		Size:         written.size,
		ContentType:  contentType,
		ETag:         written.etag,
		LastModified: written.modTime,
		Metadata:     metadata,
	}, nil
}

func (s *Storage) Get(ctx context.Context, blobPath string) (io.ReadCloser, *storage.BlobInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, nil, err
	}

	info, err := s.Stat(ctx, blobPath)
	if err != nil {
		return nil, nil, err
	}

	_, fullPath, err := s.resolvePath(blobPath)
	if err != nil {
		return nil, nil, err
	}

	f, err := os.Open(fullPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil, storage.ErrNotFound
		}
		return nil, nil, fmt.Errorf("storage/local: open file: %w", err)
	}

	return f, info, nil
}

func (s *Storage) Stat(ctx context.Context, blobPath string) (*storage.BlobInfo, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	cleanRel, fullPath, err := s.resolvePath(blobPath)
	if err != nil {
		return nil, err
	}

	stat, err := os.Stat(fullPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, storage.ErrNotFound
		}
		return nil, fmt.Errorf("storage/local: stat file: %w", err)
	}
	if stat.IsDir() {
		return nil, storage.ErrNotFound
	}

	meta, err := s.readMeta(cleanRel)
	if err != nil {
		return nil, err
	}

	contentType := meta.ContentType
	if contentType == "" {
		contentType = mime.TypeByExtension(filepath.Ext(cleanRel))
		if contentType == "" {
			contentType = "application/octet-stream"
		}
	}

	return &storage.BlobInfo{
		Path:         cleanRel,
		URL:          s.publicURL(cleanRel),
		Size:         stat.Size(),
		ContentType:  contentType,
		ETag:         meta.ETag,
		LastModified: stat.ModTime().UTC(),
		Metadata:     meta.Metadata,
	}, nil
}

func (s *Storage) Delete(ctx context.Context, blobPath string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	cleanRel, fullPath, err := s.resolvePath(blobPath)
	if err != nil {
		return err
	}

	if err := os.Remove(fullPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("storage/local: delete file: %w", err)
	}

	if err := os.Remove(s.metaPath(cleanRel)); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("storage/local: delete metadata: %w", err)
	}

	return nil
}

func (s *Storage) SignedURL(ctx context.Context, blobPath string, expiresIn time.Duration) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	info, err := s.Stat(ctx, blobPath)
	if err != nil {
		return "", err
	}

	expiresAt := time.Now().Add(expiresIn).Unix()
	if info.URL != "" {
		return fmt.Sprintf("%s?expires=%d", info.URL, expiresAt), nil
	}
	return fmt.Sprintf("/%s?expires=%d", info.Path, expiresAt), nil
}
