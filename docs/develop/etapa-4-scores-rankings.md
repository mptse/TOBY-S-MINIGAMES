# Etapa 4 — Puntuaciones, Subperfiles y Rankings

## Qué se hizo
1. **Módulo `scores`:**
   - Implementado `PostgresMatchHistoryRepository` con `ListByPlayer` (filtros opcionales `?game=<slug>` y `?mode=<game_mode>`, paginación) y `RecordMatchTransaction` en una sola transacción SQL (`match_history` + upsert `game_profiles` con `GREATEST` y merge `JSONB` + suma de recompensas en `players`).
   - Implementado `ScoreService` con fórmula determinista de XP/Tobycoins, rechazo de `score < 0` con `400 VALIDATION_ERROR`, simulación sin persistencia (`persisted: false`) para invitados y tests unitarios.
   - Expuestos `POST /api/v1/scores` y `GET /api/v1/users/me/matches`.
2. **Módulo `rankings`:**
   - Creado módulo completo (`domain`, `application`, `infrastructure`, `handler`, `handler/dto`).
   - Expuestos `GET /api/v1/rankings` (global) y `GET /api/v1/rankings/:slug` (por juego) con soporte para `period=all|daily|weekly` y `limit`.
3. **Pruebas y Mock-Client:**
   - Agregado `TestHTTPIntegration_ScoresAndRankings` en `http_integration_test.go`, documentados los contratos en `BACKEND.md` y añadidos los paneles **4. Scores** y **5. Rankings** en `client/mock-client/`.

## Módulos y Áreas
- **`server/`:** `internal/modules/scores/`, `internal/modules/rankings/`, `internal/infrastructure/http/router.go`, `BACKEND.md`, `tests/http_integration_test.go`
- **`client/mock-client/`:** `index.html`, `css/styles.css`, `js/app.js`

## Archivos Clave
- [postgres_match_history_repository.go](../../server/internal/modules/scores/infrastructure/postgres_match_history_repository.go)
- [score_service.go](../../server/internal/modules/scores/application/score_service.go) y [score_handler.go](../../server/internal/modules/scores/handler/score_handler.go)
- [postgres_ranking_repository.go](../../server/internal/modules/rankings/infrastructure/postgres_ranking_repository.go)
- [ranking_service.go](../../server/internal/modules/rankings/application/ranking_service.go) y [ranking_handler.go](../../server/internal/modules/rankings/handler/ranking_handler.go)

## Justificaciones Técnicas
- **Recompensas calculadas en el servidor:** Evita manipulación de XP/Tobycoins desde el cliente y aplica topes deterministas por partida (`5..500` XP, `1..100` Tobycoins para `score > 0`; `0` para `score == 0`).
- **Transacción atómica en repositorio:** Garantiza consistencia entre historial, récord/partidas jugadas y saldo de jugador sin exponer `gorm` en `application/`.
- **Consultas de ranking por periodo:** `all` lee directamente `game_profiles` (evitando escanear todo `match_history`), mientras `daily` y `weekly` agregan `MAX(score_obtained)` sobre `match_history` usando el índice en `played_at`.
