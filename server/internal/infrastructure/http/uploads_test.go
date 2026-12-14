package httpserver

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/toby-minigames/server/internal/shared/storage"
)

type bundleRouteStorage struct {
	content []byte
}

func (*bundleRouteStorage) Put(context.Context, string, io.Reader, *storage.PutOptions) (*storage.BlobInfo, error) {
	return nil, errors.New("not implemented")
}

func (s *bundleRouteStorage) Get(_ context.Context, path string) (io.ReadCloser, *storage.BlobInfo, error) {
	return io.NopCloser(bytes.NewReader(s.content)), &storage.BlobInfo{
		Path:        path,
		Size:        int64(len(s.content)),
		ContentType: "text/html; charset=utf-8",
	}, nil
}

func (s *bundleRouteStorage) Stat(_ context.Context, path string) (*storage.BlobInfo, error) {
	return &storage.BlobInfo{
		Path:        path,
		Size:        int64(len(s.content)),
		ContentType: "text/html; charset=utf-8",
	}, nil
}

func (*bundleRouteStorage) Delete(context.Context, string) error {
	return errors.New("not implemented")
}

func (*bundleRouteStorage) SignedURL(context.Context, string, time.Duration) (string, error) {
	return "", errors.New("not implemented")
}

func TestGameBundleAssetsRouteServesRemoteContentWithSecurityHeaders(t *testing.T) {
	gin.SetMode(gin.TestMode)
	store := &bundleRouteStorage{content: []byte("<html>game</html>")}
	router := gin.New()
	registerGameBundleAssetsRoute(router, store)

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/game-bundles/games/trivia/v-123/index.html", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}
	if recorder.Body.String() != string(store.content) {
		t.Fatalf("body = %q, want %q", recorder.Body.String(), store.content)
	}
	if got := recorder.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want *", got)
	}
	if got := recorder.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Errorf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := recorder.Header().Get("Content-Security-Policy"); got == "" || !strings.Contains(got, "sandbox allow-scripts") {
		t.Errorf("Content-Security-Policy = %q, want sandboxed HTML policy", got)
	}
}

func TestSanitizeGameBundleAssetPath(t *testing.T) {
	tests := []struct {
		path string
		ok   bool
	}{
		{"/games/trivia/v-123/game.js", true},
		{"/games/trivia/v-123/../other.js", false},
		{"/games/trivia/thumbnail-123.png", false},
		{"/games/trivia/v-123/.hidden", false},
	}
	for _, test := range tests {
		if _, ok := sanitizeGameBundleAssetPath(test.path); ok != test.ok {
			t.Errorf("sanitizeGameBundleAssetPath(%q) ok = %v, want %v", test.path, ok, test.ok)
		}
	}
}
