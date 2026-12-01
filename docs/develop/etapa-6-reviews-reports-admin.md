# Etapa 6 — Reseñas, Reportes, Moderación y Gestión Administrativa

## Qué se hizo
1. **Middlewares de Rol (`server/internal/shared/middleware/`):**
   - Implementados `RequireRoles`, `AdminOnly` (`role == "admin"`, mensaje exacto `"Acceso denegado. No tiene permisos de administrador."`) y `ModeratorOrAdmin` (`role IN ("admin", "moderator")`).
2. **Módulo `reviews` (`HU-08`):**
   - Implementado `PostgresReviewRepository` (`Create`, `ListByGame` con `JOIN players` y `AVG(rating)`, `FindByID`, `Update`, `Delete`), `ReviewService` y `ReviewHandler`.
   - Rutas: `GET /api/v1/games/:slug/reviews`, `POST /api/v1/games/:slug/reviews`, `PATCH/DELETE /api/v1/reviews/:id` (propiedad verificada `403`) y `DELETE /api/v1/admin/reviews/:id` (`ModeratorOrAdmin`).
3. **Módulo `reports` y Gestión Administrativa (`HT-02`, `HT-03`, `HT-18`):**
   - Implementado `PostgresReportRepository` (`Create`, `ListByPlayer`, `ListAll`, `FindByID`, `UpdateStatus`), `ReportService` y `ReportHandler`.
   - Rutas: `POST /api/v1/reports`, `GET /api/v1/users/me/reports`, `GET /api/v1/admin/reports` (`?status=`) y `PATCH /api/v1/admin/reports/:id/status` (`ModeratorOrAdmin`).
   - Agregados `PATCH /api/v1/admin/players/:id/role` (`AdminOnly`, soporta `player`, `moderator`, `admin`) y `POST/PATCH /api/v1/admin/games` (`AdminOnly`, alta y actualización/activación en caliente).
4. **Pruebas, Documentación y Mock-Client:**
   - Agregado `middleware/auth_test.go` y `TestHTTPIntegration_ReviewsReportsAndAdmin` en `server/tests/http_integration_test.go`.
   - Documentados los contratos en `server/BACKEND.md` (Sección 12).
   - Agregadas las secciones **7. Reseñas**, **8. Reportes** y **9. Admin y Moderación** en `client/mock-client/`.
