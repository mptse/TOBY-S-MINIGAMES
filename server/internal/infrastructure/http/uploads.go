package httpserver

import (
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/toby-minigames/server/internal/shared/storage"
)

func registerLocalUploadsRoute(router *gin.Engine, localUploadDir string, blobStorage storage.BlobStorage) {
	absBase, err := filepath.Abs(localUploadDir)
	if err != nil {
		return
	}

	handler := func(c *gin.Context) {
		relPath, fullPath, ok := sanitizeLocalUploadPath(absBase, c.Param("filepath"))
		if !ok {
			c.Status(http.StatusNotFound)
			return
		}

		fileInfo, err := os.Stat(fullPath)
		if err != nil || fileInfo.IsDir() {
			c.Status(http.StatusNotFound)
			return
		}

		contentType := mime.TypeByExtension(strings.ToLower(filepath.Ext(relPath)))
		etag := ""
		if blobStorage != nil {
			if meta, statErr := blobStorage.Stat(c.Request.Context(), relPath); statErr == nil && meta != nil {
				if meta.ContentType != "" {
					contentType = meta.ContentType
				}
				if meta.ETag != "" {
					etag = `"` + meta.ETag + `"`
				}
			}
		}

		f, err := os.Open(fullPath)
		if err != nil {
			c.Status(http.StatusNotFound)
			return
		}
		defer func() {
			_ = f.Close()
		}()

		applyStaticSecurityHeaders(c, relPath, contentType, etag)
		if etag != "" && c.GetHeader("If-None-Match") == etag {
			c.Status(http.StatusNotModified)
			return
		}

		http.ServeContent(c.Writer, c.Request, filepath.Base(fullPath), fileInfo.ModTime(), f)
	}

	router.GET("/uploads/*filepath", handler)
	router.HEAD("/uploads/*filepath", handler)
}

func registerGameBundleAssetsRoute(router *gin.Engine, blobStorage storage.BlobStorage) {
	handler := func(c *gin.Context) {
		relPath, ok := sanitizeGameBundleAssetPath(c.Param("filepath"))
		if !ok {
			c.Status(http.StatusNotFound)
			return
		}

		var (
			reader io.ReadCloser
			info   *storage.BlobInfo
			err    error
		)
		if c.Request.Method == http.MethodHead {
			info, err = blobStorage.Stat(c.Request.Context(), relPath)
		} else {
			reader, info, err = blobStorage.Get(c.Request.Context(), relPath)
		}
		if err != nil {
			if errors.Is(err, storage.ErrNotFound) {
				c.Status(http.StatusNotFound)
			} else {
				c.Status(http.StatusBadGateway)
			}
			return
		}
		if info == nil {
			if reader != nil {
				_ = reader.Close()
			}
			c.Status(http.StatusBadGateway)
			return
		}
		if c.Request.Method != http.MethodHead && reader == nil {
			c.Status(http.StatusBadGateway)
			return
		}
		if reader != nil {
			defer func() {
				_ = reader.Close()
			}()
		}

		contentType := info.ContentType
		if contentType == "" {
			contentType = mime.TypeByExtension(strings.ToLower(filepath.Ext(relPath)))
			if contentType == "" {
				contentType = "application/octet-stream"
			}
		}
		etag := info.ETag
		if etag != "" && !strings.HasPrefix(etag, `"`) {
			etag = `"` + etag + `"`
		}
		applyStaticSecurityHeaders(c, relPath, contentType, etag)
		if etag != "" && c.GetHeader("If-None-Match") == etag {
			c.Status(http.StatusNotModified)
			return
		}
		c.Header("Content-Length", strconv.FormatInt(info.Size, 10))
		c.Status(http.StatusOK)
		if reader != nil {
			if _, err := io.Copy(c.Writer, reader); err != nil {
				_ = c.Error(err)
				c.Abort()
			}
		}
	}

	router.GET("/game-bundles/*filepath", handler)
	router.HEAD("/game-bundles/*filepath", handler)
}

func sanitizeGameBundleAssetPath(rawParam string) (string, bool) {
	if strings.Contains(rawParam, "\\") || strings.ContainsRune(rawParam, '\x00') {
		return "", false
	}

	trimmed := strings.TrimPrefix(rawParam, "/")
	segments := strings.Split(trimmed, "/")
	if len(segments) < 4 {
		return "", false
	}
	version := strings.TrimPrefix(segments[2], "v-")
	if segments[0] != "games" || segments[1] == "" ||
		!strings.HasPrefix(segments[2], "v-") || version == "" || strings.Trim(version, "0123456789") != "" {
		return "", false
	}
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." || strings.HasPrefix(segment, ".") || strings.Contains(segment, ":") {
			return "", false
		}
	}

	cleanRel := strings.TrimPrefix(path.Clean("/"+trimmed), "/")
	if cleanRel == "" || cleanRel == "." {
		return "", false
	}
	return cleanRel, true
}

func sanitizeLocalUploadPath(absBase, rawParam string) (string, string, bool) {
	if strings.Contains(rawParam, "\\") || strings.ContainsRune(rawParam, '\x00') {
		return "", "", false
	}

	trimmed := strings.TrimPrefix(rawParam, "/")
	if trimmed == "" {
		return "", "", false
	}

	for _, seg := range strings.Split(trimmed, "/") {
		if seg == "" || seg == "." || seg == ".." || strings.HasPrefix(seg, ".") {
			return "", "", false
		}
	}

	cleanRel := strings.TrimPrefix(path.Clean("/"+trimmed), "/")
	if cleanRel == "" || cleanRel == "." {
		return "", "", false
	}

	fullPath := filepath.Join(absBase, filepath.FromSlash(cleanRel))
	rel, err := filepath.Rel(absBase, fullPath)
	if err != nil || rel == "." || strings.HasPrefix(rel, "..") {
		return "", "", false
	}

	return cleanRel, fullPath, true
}

func applyStaticSecurityHeaders(c *gin.Context, relPath, contentType, etag string) {
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Referrer-Policy", "no-referrer")
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Cross-Origin-Resource-Policy", "cross-origin")

	if contentType != "" {
		c.Header("Content-Type", contentType)
	}
	if etag != "" {
		c.Header("ETag", etag)
	}

	ext := strings.ToLower(filepath.Ext(relPath))
	switch ext {
	case ".svg":
		c.Header("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'; img-src data:")
	case ".html", ".htm":
		c.Header("Content-Security-Policy", "sandbox allow-scripts; default-src 'none'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; media-src 'self' data: blob:; font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'none'")
	}

	if isImmutableUploadPath(relPath) {
		c.Header("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		c.Header("Cache-Control", "public, max-age=3600")
	}
}

func isImmutableUploadPath(relPath string) bool {
	if strings.HasPrefix(relPath, "avatars/") {
		return true
	}
	return strings.HasPrefix(relPath, "games/") && strings.Contains(relPath, "/v-")
}
