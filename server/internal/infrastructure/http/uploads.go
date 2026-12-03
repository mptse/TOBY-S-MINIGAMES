package httpserver

import (
	"mime"
	"net/http"
	"os"
	"path"
	"path/filepath"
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

	if contentType != "" {
		c.Header("Content-Type", contentType)
	}
	if etag != "" {
		c.Header("ETag", etag)
	}

	ext := strings.ToLower(filepath.Ext(relPath))
	switch ext {
	case ".svg":
		c.Header("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
	case ".html", ".htm":
		c.Header("Content-Security-Policy", "sandbox allow-scripts; default-src 'self'; object-src 'none'")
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
