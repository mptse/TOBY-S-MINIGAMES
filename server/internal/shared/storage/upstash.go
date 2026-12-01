package storage

import (
	"context"
	"errors"
	"io"
	"time"

	blob "github.com/upstash/blob-go"
)

// UpstashStorage implementa BlobStorage utilizando Upstash Blob.
type UpstashStorage struct {
	bucket *blob.Bucket
}

// NewUpstashStorage crea un cliente de Upstash Blob a partir del token del bucket.
func NewUpstashStorage(token string) (*UpstashStorage, error) {
	bucket, err := blob.NewBucket(token)
	if err != nil {
		return nil, err
	}
	return &UpstashStorage{bucket: bucket}, nil
}

// NewUpstashStorageFromEnv crea un cliente de Upstash Blob leyendo UPSTASH_BLOB_TOKEN del entorno.
func NewUpstashStorageFromEnv() (*UpstashStorage, error) {
	bucket, err := blob.NewBucketFromEnv()
	if err != nil {
		return nil, err
	}
	return &UpstashStorage{bucket: bucket}, nil
}

func (s *UpstashStorage) Put(ctx context.Context, path string, data io.Reader, opts *PutOptions) (*BlobInfo, error) {
	var putOpts *blob.PutOptions
	var metadata map[string]string
	if opts != nil {
		putOpts = &blob.PutOptions{
			ContentType: opts.ContentType,
			Metadata:    opts.Metadata,
		}
		if len(opts.Metadata) > 0 {
			metadata = make(map[string]string, len(opts.Metadata))
			for k, v := range opts.Metadata {
				metadata[k] = v
			}
		}
	}

	res, err := s.bucket.Put(ctx, path, data, putOpts)
	if err != nil {
		return nil, mapUpstashError(err)
	}

	return &BlobInfo{
		Path:         res.Path,
		URL:          res.URL,
		Size:         res.Size,
		ContentType:  res.ContentType,
		ETag:         res.ETag,
		LastModified: res.UploadedAt,
		Metadata:     metadata,
	}, nil
}

func (s *UpstashStorage) Get(ctx context.Context, path string) (io.ReadCloser, *BlobInfo, error) {
	dl, err := s.bucket.Get(ctx, path)
	if err != nil {
		return nil, nil, mapUpstashError(err)
	}

	return dl.Body, toBlobInfo(&dl.BlobInfo), nil
}

func (s *UpstashStorage) Stat(ctx context.Context, path string) (*BlobInfo, error) {
	info, err := s.bucket.Info(ctx, path)
	if err != nil {
		return nil, mapUpstashError(err)
	}

	return toBlobInfo(info), nil
}

func (s *UpstashStorage) Delete(ctx context.Context, path string) error {
	if err := s.bucket.Delete(ctx, path); err != nil {
		return mapUpstashError(err)
	}
	return nil
}

func (s *UpstashStorage) SignedURL(ctx context.Context, path string, expiresIn time.Duration) (string, error) {
	signed, err := s.bucket.SignedReadURL(ctx, path, &blob.SignedReadURLOptions{
		ExpiresIn: expiresIn,
	})
	if err != nil {
		return "", mapUpstashError(err)
	}
	return signed.URL, nil
}

func toBlobInfo(info *blob.BlobInfo) *BlobInfo {
	if info == nil {
		return nil
	}
	return &BlobInfo{
		Path:         info.Path,
		URL:          info.URL,
		Size:         info.Size,
		ContentType:  info.ContentType,
		ETag:         info.ETag,
		LastModified: info.UploadedAt,
		Metadata:     info.Metadata,
	}
}

func mapUpstashError(err error) error {
	if errors.Is(err, blob.ErrNotFound) || blob.HasCode(err, blob.CodeNotFound) {
		return ErrNotFound
	}
	return err
}
