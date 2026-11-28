# Etapa 2 — Capa HTTP v1, Seguridad JWT, Contenedores y Mock-Client

## Qué se hizo
1. **Capa Compartida HTTP y Seguridad (`9c16e01`, `833a5e7`):** Envoltorios JSON estándar (`Success`/`Error`), catálogo de códigos de error (`VALIDATION_ERROR`, `UNAUTHORIZED`, `FORBIDDEN`, `NOT_FOUND`, `CONFLICT`, `INTERNAL_ERROR`), hashing `bcrypt`, gestor JWT `HS256` y middlewares `AuthRequired`, `PlayerOnly` y `CORS`.
2. **Endpoints `/api/v1` y DTOs (`565f5b5`, `d365a13`, `36c0788`, `a52f9e1`):**
   - `auth`: `POST /auth/register`, `POST /auth/login`, `POST /auth/guest`.
   - `users`: `GET /users/me`, `PATCH /users/me`, `GET /users/me/games/:slug`.
   - `games`: `GET /games` (`?category=`), `GET /games/:slug`.
   - DTOs separados en `handler/dto/` y router Gin con `GET /health`.
3. **Dockerización y Mock-Client (`465e362`, `fbddc83`):** `Dockerfile` multi-etapa para la API Go, servicio `api` + `mock-client` (Nginx) en Compose y panel web en Vanilla JS.

## Módulos y Áreas
- **`server/`:** `internal/shared/{errors,response,security,middleware}/`, `internal/infrastructure/http/router.go`, `internal/modules/{auth,users,games}/{application,handler,handler/dto}/`, `Dockerfile`, `.dockerignore`, `tests/http_integration_test.go`
- **`client/mock-client/`:** `index.html`, `css/styles.css`, `js/{api.js,app.js}`

## Archivos Clave
- [router.go](../../server/internal/infrastructure/http/router.go)
- [jwt.go](../../server/internal/shared/security/jwt.go) y [auth.go](../../server/internal/shared/middleware/auth.go)
- [auth_handler.go](../../server/internal/modules/auth/handler/auth_handler.go)
- [user_handler.go](../../server/internal/modules/users/handler/user_handler.go)
- [server/Dockerfile](../../server/Dockerfile)
- [client/mock-client/index.html](../../client/mock-client/index.html)

## Justificaciones Técnicas
- **JWT efímero para invitados (`is_guest: true`):** Permite jugar sin ensuciar la tabla `players` ni violar la restricción `email NOT NULL UNIQUE`; `PlayerOnly` bloquea con `403 FORBIDDEN` las rutas persistentes.
- **Errores centinela de dominio (`ErrPlayerNotFound`, `ErrGameNotFound`):** Permiten a `application/` distinguir un `404`/`401` de un `500` sin importar `gorm`.
- **Multi-stage `Dockerfile` (`golang:1.25-alpine` → `alpine:3.21`):** Elimina el compilador y vulnerabilidades de Debian, ejecutando la API con usuario no-root (`appuser`).
