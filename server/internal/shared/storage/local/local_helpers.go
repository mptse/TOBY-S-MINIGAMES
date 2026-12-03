package local

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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

	"github.com/toby-minigames/server/internal/shared/storage"
)

type fileMeta struct {
	ContentType string            `json:"contentType,omitempty"`
	ETag        string            `json:"etag,omitempty"`
	Metadata    map[string]string `json:"metadata,omitempty"`
}

type writtenFile struct {
	size    int64
	etag    string
	header  []byte
	modTime time.Time
}

func writeFileAtomically(fullPath string, data io.Reader) (*writtenFile, error) {
	if err := os.MkdirAll(filepath.Dir(fullPath), 0o755); err != nil {
		return nil, fmt.Errorf("storage/local: create parent dir: %w", err)
	}

	tmpFile, err := os.CreateTemp(filepath.Dir(fullPath), ".tmp-*")
	if err != nil {
		return nil, fmt.Errorf("storage/local: create temp file: %w", err)
	}
	tmpName := tmpFile.Name()
	defer func() {
		_ = tmpFile.Close()
		_ = os.Remove(tmpName)
	}()

	hasher := sha256.New()
	header := make([]byte, 512)
	n, readErr := io.ReadFull(data, header)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return nil, fmt.Errorf("storage/local: read header: %w", readErr)
	}
	header = header[:n]

	if n > 0 {
		if _, err := tmpFile.Write(header); err != nil {
			return nil, fmt.Errorf("storage/local: write temp file: %w", err)
		}
		_, _ = hasher.Write(header)
	}

	rest, err := io.Copy(io.MultiWriter(tmpFile, hasher), data)
	if err != nil {
		return nil, fmt.Errorf("storage/local: copy data: %w", err)
	}
	if err := tmpFile.Close(); err != nil {
		return nil, fmt.Errorf("storage/local: close temp file: %w", err)
	}
	if err := os.Rename(tmpName, fullPath); err != nil {
		return nil, fmt.Errorf("storage/local: commit file: %w", err)
	}

	stat, err := os.Stat(fullPath)
	if err != nil {
		return nil, fmt.Errorf("storage/local: stat committed file: %w", err)
	}

	return &writtenFile{
		size:    int64(n) + rest,
		etag:    hex.EncodeToString(hasher.Sum(nil)),
		header:  header,
		modTime: stat.ModTime().UTC(),
	}, nil
}

func (s *Storage) resolvePath(blobPath string) (string, string, error) {
	normalized := strings.ReplaceAll(strings.TrimSpace(blobPath), "\\", "/")
	cleanRel := strings.TrimPrefix(path.Clean("/"+normalized), "/")
	if cleanRel == "" || cleanRel == "." {
		return "", "", errors.New("storage/local: invalid blob path")
	}
	for _, seg := range strings.Split(cleanRel, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, ".") {
			return "", "", errors.New("storage/local: invalid blob path")
		}
	}

	fullPath := filepath.Join(s.baseDir, filepath.FromSlash(cleanRel))
	rel, err := filepath.Rel(s.baseDir, fullPath)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", "", errors.New("storage/local: path escapes base directory")
	}

	return cleanRel, fullPath, nil
}

func pruneEmptyParents(dir, stopAt string) {
	cleanStop := filepath.Clean(stopAt)
	for {
		cleanDir := filepath.Clean(dir)
		if cleanDir == cleanStop || cleanDir == "." || cleanDir == string(filepath.Separator) {
			return
		}
		if err := os.Remove(cleanDir); err != nil {
			return
		}
		dir = filepath.Dir(cleanDir)
	}
}

func (s *Storage) metaPath(cleanRel string) string {
	return filepath.Join(s.baseDir, ".meta", filepath.FromSlash(cleanRel)+".json")
}

func (s *Storage) writeMeta(cleanRel string, meta fileMeta) error {
	mp := s.metaPath(cleanRel)
	if err := os.MkdirAll(filepath.Dir(mp), 0o755); err != nil {
		return fmt.Errorf("storage/local: create meta dir: %w", err)
	}

	raw, err := json.Marshal(meta)
	if err != nil {
		return fmt.Errorf("storage/local: marshal meta: %w", err)
	}
	if err := os.WriteFile(mp, raw, 0o644); err != nil {
		return fmt.Errorf("storage/local: write meta: %w", err)
	}
	return nil
}

func (s *Storage) readMeta(cleanRel string) (fileMeta, error) {
	var meta fileMeta
	raw, err := os.ReadFile(s.metaPath(cleanRel))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return meta, nil
		}
		return meta, fmt.Errorf("storage/local: read meta: %w", err)
	}
	if err := json.Unmarshal(raw, &meta); err != nil {
		return meta, fmt.Errorf("storage/local: unmarshal meta: %w", err)
	}
	return meta, nil
}

func (s *Storage) publicURL(cleanRel string) string {
	if s.baseURL == "" {
		return ""
	}
	return s.baseURL + "/" + cleanRel
}

func extractPutOptions(opts *storage.PutOptions) (string, map[string]string) {
	if opts == nil {
		return "", nil
	}
	var metadata map[string]string
	if len(opts.Metadata) > 0 {
		metadata = make(map[string]string, len(opts.Metadata))
		for k, v := range opts.Metadata {
			metadata[k] = v
		}
	}
	return opts.ContentType, metadata
}

func detectContentType(cleanRel string, header []byte) string {
	if extType := mime.TypeByExtension(filepath.Ext(cleanRel)); extType != "" {
		return extType
	}
	if len(header) > 0 {
		return http.DetectContentType(header)
	}
	return "application/octet-stream"
}
