package storage

import (
	"context"
	"errors"
	"io"
	"time"
)

var (
	ErrNotFound = errors.New("storage: Object not found")
)

type BlobInfo struct {
	Path         string            // Ej: "avatars/user-123.png"
	URL          string            // URL pública del CDN (vacía si el bucket es privado)
	Size         int64             // Tamaño en bytes
	ContentType  string            // MIME type
	ETag         string            // Hash del archivo
	LastModified time.Time         // Fecha de subida/modificación
	Metadata     map[string]string // Metadatos extra
}

type PutOptions struct {
	ContentType string
	Metadata    map[string]string
}

type BlobStorage interface {
	Put(ctx context.Context, path string, data io.Reader, opts *PutOptions) (*BlobInfo, error)

	Get(ctx context.Context, path string) (io.ReadCloser, *BlobInfo, error)

	Stat(ctx context.Context, path string) (*BlobInfo, error)

	Delete(ctx context.Context, path string) error

	// SignedURL genera un enlace temporal para buckets privados
	SignedURL(ctx context.Context, path string, expiresIn time.Duration) (string, error)
}

// PrefixDeleter permite eliminar multiples objetos bajo un prefijo comun (ej. versiones antiguas de bundles).
type PrefixDeleter interface {
	DeletePrefix(ctx context.Context, prefix string) error
}
