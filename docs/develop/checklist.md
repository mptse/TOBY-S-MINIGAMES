# Checklist Maestro de Desarrollo — Toby's Minigames

Seguimiento de etapas del proyecto. Cada etapa completada enlaza a su resumen técnico detallado en esta misma carpeta.

---

## Etapas Completadas

- [x] **[Etapa 1 — Base del Servidor, Esquema DB y Modelos](etapa-1-base-db-modelos.md)**
  - Módulo Go, configuración por `DATABASE_URL`, migración inicial de 10 tablas, entidades puras en `domain/`, modelos GORM + `mapper.go` y repositorios base.
- [x] **[Etapa 2 — Capa HTTP v1, Seguridad JWT, Contenedores y Mock-Client](etapa-2-api-auth-docker.md)**
  - Respuestas/errores estándar, `bcrypt` + JWT (`player` y `guest`), endpoints `auth`/`users`/`games`, `Dockerfile` multi-etapa y `mock-client` con Nginx.
- [x] **[Etapa 3 — Seed de Catálogo, Categorías y Filtrado](etapa-3-catalogo-categorias.md)**
  - Migración seed `000002`, `PostgresCategoryRepository`, `GET /api/v1/categories`, validación de `?category=` y filtros dinámicos en `mock-client`.
- [x] **[Etapa 4 — Puntuaciones, Subperfiles y Rankings](etapa-4-scores-rankings.md)** *(HU-06, HU-09, HU-14, HU-15)*
  - `POST /api/v1/scores` transaccional, cálculo determinista de recompensas, `GET /api/v1/users/me/matches` con filtros `?game=` y `?mode=`, y `GET /api/v1/rankings` (`all`, `daily`, `weekly`).
- [x] **[Etapa 5 — Economía Virtual y Tienda](etapa-5-economia-tienda.md)** *(HU-12, HU-16)*
  - Seed de recompensas (`000003`), catálogo público `GET /api/v1/store/items`, compra transaccional con `SELECT ... FOR UPDATE` (`POST /api/v1/store/purchase`), inventario (`GET /api/v1/users/me/inventory`) y equipamiento de avatares (`PATCH /api/v1/users/me/inventory/:item_id/equip`).
- [x] **Etapa 6 — Reseñas, Reportes y Panel Administrativo/Roles** *(HU-08, HT-02, HT-03, HT-18)*
  - Roles y moderación, reseñas/reportes, endpoints administrativos, filtros/paginación y gestión de catálogo implementados.

---

## Etapa en curso

- [ ] **Etapa 7 — PlatformSDK, Minijuegos, Frontend y validación final** *(HU-02, HU-03, HU-04, HU-05, HU-10, HU-13, HT-01)*
  - **Implementado:** `PlatformSDK`, Trivia/Memory, frontend definitivo, arranque con migraciones y seed de juegos.
  - **Pendiente de aceptación:** ejecutar Compose desde volúmenes limpios, el smoke test API, las comprobaciones visuales de los juegos y pruebas de carga si forman parte de la evaluación.
