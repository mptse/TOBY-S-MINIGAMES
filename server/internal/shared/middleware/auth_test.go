package middleware

import (
	"context"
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

type stubSessionValidator struct {
	version int
	role    string
}

func (s *stubSessionValidator) ValidatePlayerSession(_ context.Context, _ string, tokenVersion int, claimRole string) (bool, error) {
	return s.version == tokenVersion && s.role == claimRole, nil
}

func TestAuthRequiredWithValidator_RevokesStaleTokenVersion(t *testing.T) {
	gin.SetMode(gin.TestMode)
	jwtMgr, _ := security.NewJWTManager("middleware-secret", 24)
	validator := &stubSessionValidator{version: 2, role: "player"}

	r := gin.New()
	r.GET("/me", AuthRequiredWithValidator(jwtMgr, validator), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	staleToken, _ := jwtMgr.GeneratePlayerTokenWithVersion("p-1", "admin", 1)
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer "+staleToken)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for stale token version/role, got %d", rec.Code)
	}

	freshToken, _ := jwtMgr.GeneratePlayerTokenWithVersion("p-1", "player", 2)
	req2 := httptest.NewRequest(http.MethodGet, "/me", nil)
	req2.Header.Set("Authorization", "Bearer "+freshToken)
	rec2 := httptest.NewRecorder()
	r.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusOK {
		t.Fatalf("expected 200 for active token version, got %d", rec2.Code)
	}
}
