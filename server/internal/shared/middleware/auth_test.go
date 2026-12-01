package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/toby-minigames/server/internal/shared/security"
)

func setupRoleTestRouter(roleMW gin.HandlerFunc) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/protected", func(c *gin.Context) {
		if rawRole := c.Query("role"); rawRole != "" {
			c.Set(claimsContextKey, &security.TokenClaims{
				Role:    rawRole,
				IsGuest: rawRole == "guest",
			})
		}
		c.Next()
	}, roleMW, func(c *gin.Context) {
		c.Status(http.StatusOK)
	})
	return r
}

func TestAdminOnlyMiddleware(t *testing.T) {
	r := setupRoleTestRouter(AdminOnly())

	for _, denied := range []string{"player", "moderator", "guest"} {
		req := httptest.NewRequest(http.MethodGet, "/protected?role="+denied, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for role %q, got %d", denied, rec.Code)
		}

		var body struct {
			Error struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("failed decoding error body: %v", err)
		}
		if body.Error.Message != "Acceso denegado. No tiene permisos de administrador." {
			t.Errorf("unexpected forbidden message for %q: %q", denied, body.Error.Message)
		}
	}

	req := httptest.NewRequest(http.MethodGet, "/protected?role=admin", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin, got %d", rec.Code)
	}
}

func TestModeratorOrAdminMiddleware(t *testing.T) {
	r := setupRoleTestRouter(ModeratorOrAdmin())

	for _, denied := range []string{"player", "guest"} {
		req := httptest.NewRequest(http.MethodGet, "/protected?role="+denied, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 for role %q, got %d", denied, rec.Code)
		}
	}

	for _, allowed := range []string{"moderator", "admin"} {
		req := httptest.NewRequest(http.MethodGet, "/protected?role="+allowed, nil)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200 for role %q, got %d", allowed, rec.Code)
		}
	}
}
