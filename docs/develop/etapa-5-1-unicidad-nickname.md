# Sub-fase 5.1 — Sanitización, `display_name` (Estilos), Unicidad Canónica y Protección de Guests

## Qué se hizo
1. **Dependencia y Migración SQL (`server/go.mod`, `server/migrations/`):**
   - Promovida `golang.org/x/text` (`v0.34.0`) a dependencia directa en `server/go.mod` manteniendo compatibilidad con Go `1.25.0`.
   - Creadas `000004_player_display_name_and_unique_nickname.up.sql` y `.down.sql`: agregan `display_name`, realizan backfill seguro ante posibles duplicados previos usando `ROW_NUMBER() OVER (PARTITION BY LOWER(TRIM(nickname)) ORDER BY player_id)` y crean `idx_players_nickname_unique` sobre `players (nickname)`.
2. **Sanitización y Canonización (`server/internal/modules/users/domain/`):**
   - Creado `nickname.go` con `NormalizePlayerName` (normalización Unicode `NFKC`, eliminación de caracteres de control/invisibles, prohibición explícita de `#`, colapso de espacios y restricción a caracteres latinos/dígitos/`_`/`-`) y `ValidateRegisteredCanonical` (bloqueo de prefijos reservados `invitado_` y `guest_`).
   - Actualizados `Player` (`DisplayName`), `PlayerRepository` (`ExistsByNickname`, `ErrNicknameTaken`), `PlayerModel`, `mapper.go` y `PostgresPlayerRepository` (captura de SQLSTATE `23505`).
3. **JWT, `auth`, `users` y `rankings`:**
   - Agregado `DisplayName` a `TokenClaims` y `GenerateGuestToken` en `shared/security/jwt.go`.
   - `AuthService.Register` y `UserService.UpdateProfile` validan unicidad canónica (`409 Conflict`), permitiendo al propio jugador cambiar solo el estilo de `display_name` sin falsos conflictos.
   - `AuthService.Guest` valida el nombre canónico contra `players` (`409 Conflict` si pertenece a un registrado) y concatena el discriminador efímero `#xxxx` tras normalizar.
   - Actualizados los DTOs de `auth`, `users` y `rankings` (incluyendo consultas en `PostgresRankingRepository`) para exponer `display_name` junto a `nickname`.
4. **Mock-Client, Documentación y Pruebas:**
   - Sincronizado `client/mock-client/` (`index.html`, `js/app.js`) para mostrar `display_name` + `@nickname` en la identidad activa y en la vista de rankings.
   - Documentados los contratos en `server/BACKEND.md` (Sección 11).
   - Agregadas pruebas unitarias en `users/domain/nickname_test.go` y `auth/application/auth_service_test.go`, y actualizados los tests de `shared/security/security_test.go`.

## Archivos Clave
- [000004_player_display_name_and_unique_nickname.up.sql](../../server/migrations/000004_player_display_name_and_unique_nickname.up.sql)
- [nickname.go](../../server/internal/modules/users/domain/nickname.go)
- [postgres_player_repository.go](../../server/internal/modules/users/infrastructure/postgres_player_repository.go)
- [auth_service.go](../../server/internal/modules/auth/application/auth_service.go)
- [user_service.go](../../server/internal/modules/users/application/user_service.go)
- [jwt.go](../../server/internal/shared/security/jwt.go)
