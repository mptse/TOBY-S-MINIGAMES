package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	appErrors "github.com/toby-minigames/server/internal/shared/errors"
	"github.com/toby-minigames/server/internal/shared/response"
	"github.com/toby-minigames/server/internal/shared/security"
)

const claimsContextKey = "auth_claims"

// SessionValidator verifica que la sesion de un jugador registrado siga vigente en base de datos.
type SessionValidator interface {
	ValidatePlayerSession(ctx context.Context, playerID string, tokenVersion int, claimRole string) (bool, error)
}

// AuthRequired valida el token Bearer JWT y guarda los claims en el contexto de Gin.
func AuthRequired(jwtMgr *security.JWTManager) gin.HandlerFunc {
	return AuthRequiredWithValidator(jwtMgr, nil)
}

// AuthRequiredWithValidator valida el JWT y, para cuentas registradas, verifica rol y token_version vigentes.
func AuthRequiredWithValidator(jwtMgr *security.JWTManager, validator SessionValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			response.Error(c, appErrors.Unauthorized("missing or malformed authorization header"))
			c.Abort()
			return
		}

		tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
		claims, err := jwtMgr.VerifyToken(strings.TrimSpace(tokenStr))
		if err != nil {
			response.Error(c, appErrors.Unauthorized("invalid or expired token"))
			c.Abort()
			return
		}

		if validator != nil && !claims.IsGuest && claims.Role != "guest" {
			valid, err := validator.ValidatePlayerSession(c.Request.Context(), claims.Subject, claims.TokenVersion, claims.Role)
			if err != nil {
				response.Error(c, appErrors.Internal("failed to validate player session"))
				c.Abort()
				return
			}
			if !valid {
				response.Error(c, appErrors.Unauthorized("session has been revoked or role changed"))
				c.Abort()
				return
			}
		}

		c.Set(claimsContextKey, claims)
		c.Next()
	}
}

// PlayerOnly bloquea el acceso a sesiones de invitados (is_guest = true) con HTTP 403.
func PlayerOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		claims, ok := GetClaims(c)
		if !ok {
			response.Error(c, appErrors.Unauthorized("missing authentication claims"))
			c.Abort()
			return
		}

		if claims.IsGuest || claims.Role == "guest" {
			response.Error(c, appErrors.Forbidden("guest accounts cannot access this resource"))
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequireRoles valida que el usuario autenticado no sea invitado y posea uno de los roles permitidos.
func RequireRoles(forbiddenMsg string, allowedRoles ...string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedRoles))
	for _, r := range allowedRoles {
		allowed[r] = struct{}{}
	}

	return func(c *gin.Context) {
		claims, ok := GetClaims(c)
		if !ok {
			response.Error(c, appErrors.Unauthorized("missing authentication claims"))
			c.Abort()
			return
		}

		if claims.IsGuest || claims.Role == "guest" {
			response.Error(c, appErrors.Forbidden(forbiddenMsg))
			c.Abort()
			return
		}

		if _, exists := allowed[claims.Role]; !exists {
			response.Error(c, appErrors.Forbidden(forbiddenMsg))
			c.Abort()
			return
		}

		c.Next()
	}
}

// AdminOnly restringe el acceso exclusivamente a cuentas con rol admin.
func AdminOnly() gin.HandlerFunc {
	return RequireRoles("Acceso denegado. No tiene permisos de administrador.", "admin")
}

// ModeratorOrAdmin restringe el acceso a cuentas con rol moderator o admin.
func ModeratorOrAdmin() gin.HandlerFunc {
	return RequireRoles("Acceso denegado. No tiene permisos de moderador o administrador.", "admin", "moderator")
}

// GetClaims extrae los claims JWT validados desde el contexto de Gin.
func GetClaims(c *gin.Context) (*security.TokenClaims, bool) {
	val, exists := c.Get(claimsContextKey)
	if !exists {
		return nil, false
	}
	claims, ok := val.(*security.TokenClaims)
	return claims, ok
}

// CORS configura las cabeceras de acceso entre origenes para clientes web y mock-client.
func CORS() gin.HandlerFunc {
	return CORSWithOrigins(nil)
}

// CORSWithOrigins configura cabeceras CORS permitiendo origenes explicitos en produccion o '*' si esta vacio.
func CORSWithOrigins(allowedOrigins []string) gin.HandlerFunc {
	allowed := make(map[string]struct{}, len(allowedOrigins))
	for _, o := range allowedOrigins {
		allowed[strings.TrimRight(strings.TrimSpace(o), "/")] = struct{}{}
	}

	return func(c *gin.Context) {
		if len(allowed) == 0 {
			c.Header("Access-Control-Allow-Origin", "*")
		} else if origin := strings.TrimRight(c.GetHeader("Origin"), "/"); origin != "" {
			if _, ok := allowed[origin]; ok {
				c.Header("Access-Control-Allow-Origin", origin)
				c.Header("Vary", "Origin")
			}
		}

		c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization, Idempotency-Key")

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}

// MaxJSONBodyBytes limita el tamano maximo del body para peticiones application/json.
func MaxJSONBodyBytes(limit int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		ct := strings.ToLower(c.GetHeader("Content-Type"))
		if !strings.HasPrefix(ct, "multipart/form-data") && c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, limit)
		}
		c.Next()
	}
}
