package local

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/toby-minigames/server/internal/shared/storage"
)

// DefaultBaseDir es el directorio por defecto cuando no se especifica baseDir.
const DefaultBaseDir = "uploads"

// Storage implementa storage.BlobStorage almacenando archivos en el sistema de archivos local.
type Storage struct {
	baseDir       string
	baseURL       string
	signingSecret []byte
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

// WithSigningSecret configura una clave HMAC-SHA256 para firmar y verificar SignedURL locales.
func (s *Storage) WithSigningSecret(secret string) *Storage {
	if trimmed := strings.TrimSpace(secret); trimmed != "" {
		s.signingSecret = []byte(trimmed)
	}
	return s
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
		_ = os.Remove(fullPath)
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
	pruneEmptyParents(filepath.Dir(fullPath), s.baseDir)

	metaFile := s.metaPath(cleanRel)
	if err := os.Remove(metaFile); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("storage/local: delete metadata: %w", err)
	}
	pruneEmptyParents(filepath.Dir(metaFile), filepath.Join(s.baseDir, ".meta"))

	return nil
}

// DeletePrefix elimina de forma recursiva todos los blobs y metadatos bajo el prefijo indicado.
func (s *Storage) DeletePrefix(ctx context.Context, prefix string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	cleanRel, fullPath, err := s.resolvePath(prefix)
	if err != nil {
		return err
	}

	if err := os.RemoveAll(fullPath); err != nil {
		return fmt.Errorf("storage/local: delete prefix: %w", err)
	}
	pruneEmptyParents(filepath.Dir(fullPath), s.baseDir)

	metaDir := filepath.Join(s.baseDir, ".meta", filepath.FromSlash(cleanRel))
	if err := os.RemoveAll(metaDir); err != nil {
		return fmt.Errorf("storage/local: delete prefix metadata: %w", err)
	}
	pruneEmptyParents(filepath.Dir(metaDir), filepath.Join(s.baseDir, ".meta"))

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

	expiresAt := time.Now().UTC().Add(expiresIn).Unix()
	base := info.URL
	if base == "" {
		base = "/" + info.Path
	}
	if len(s.signingSecret) == 0 {
		return fmt.Sprintf("%s?expires=%d", base, expiresAt), nil
	}

	sig := s.computeSignature(info.Path, expiresAt)
	return fmt.Sprintf("%s?expires=%d&sig=%s", base, expiresAt, sig), nil
}

// VerifySignedURL valida la expiracion y firma HMAC-SHA256 de una URL firmada localmente.
func (s *Storage) VerifySignedURL(blobPath, expiresStr, sig string) bool {
	if len(s.signingSecret) == 0 {
		return false
	}
	cleanRel, _, err := s.resolvePath(blobPath)
	if err != nil {
		return false
	}
	expiresAt, err := strconv.ParseInt(strings.TrimSpace(expiresStr), 10, 64)
	if err != nil || time.Now().UTC().Unix() > expiresAt {
		return false
	}
	expected := s.computeSignature(cleanRel, expiresAt)
	return hmac.Equal([]byte(expected), []byte(strings.TrimSpace(sig)))
}

func (s *Storage) computeSignature(cleanRel string, expiresAt int64) string {
	mac := hmac.New(sha256.New, s.signingSecret)
	mac.Write([]byte(fmt.Sprintf("%s:%d", cleanRel, expiresAt)))
	return hex.EncodeToString(mac.Sum(nil))
}
