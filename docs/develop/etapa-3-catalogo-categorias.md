# Etapa 3 — Seed de Catálogo, Categorías y Filtrado

## Qué se hizo
1. **Migración Seed Idempotente (`d2f1187`):** Inserción inicial con `ON CONFLICT DO NOTHING` de categorías (`cultura-general`, `memoria`, `agilidad-mental`), juegos (`trivia`, `memory`) y sus vínculos en `game_categories`.
2. **Categorías y Validación de Filtro (`264b218`, `7fa2161`):** Implementación de `PostgresCategoryRepository`, `GET /api/v1/categories`, validación estricta de `?category=<slug>` en `GET /api/v1/games`, documentación en `BACKEND.md` y pruebas HTTP.
3. **Filtros en Tiempo Real (`836a734`):** Actualización de `client/mock-client/` con pestañas dinámicas cargadas desde `GET /api/v1/categories` y grilla de juegos filtrable.

## Módulos y Áreas
- **`server/`:** `migrations/000002_seed_catalog.{up,down}.sql`, `internal/modules/games/{domain,infrastructure,application,handler}/`, `BACKEND.md`, `tests/http_integration_test.go`
- **`client/mock-client/`:** `index.html`, `css/styles.css`, `js/app.js`

## Archivos Clave
- [000002_seed_catalog.up.sql](../../server/migrations/000002_seed_catalog.up.sql)
- [postgres_category_repository.go](../../server/internal/modules/games/infrastructure/postgres_category_repository.go)
- [game_handler.go](../../server/internal/modules/games/handler/game_handler.go)
- [server/BACKEND.md](../../server/BACKEND.md)

## Justificaciones Técnicas
- **Seed idempotente (`ON CONFLICT DO NOTHING`):** Permite re-ejecutar la migración sin duplicar ni fallar en entornos compartidos.
- **Regla `404` vs `[]` en `?category=<slug>`:** Valida la existencia del slug antes de filtrar; devuelve `404 NOT_FOUND` si la categoría no existe y `200 OK` con `games: []` si existe pero no tiene juegos activos asignados.
