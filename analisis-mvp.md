# Análisis de MVP — Toby's Minigames

> **Fecha:** 2026-12-14
> **Alcance:** monorepo completo (`server/`, `client/`, `games/`, documentación y despliegue).
> **Base analizada:** rama de trabajo actual (último commit `52d47d8` + cambios locales sin commitear).
> **Método:** lectura de código, contratos, migraciones, configuración y ejecución de verificaciones disponibles.

---

## Veredicto rápido

**Como código, el producto está muy avanzado: backend y frontend cubren casi todo el alcance funcional. Como MVP "listo para demo desde un clon limpio", todavía no cumple por tres bloqueantes: los juegos no quedan publicados por defecto, no hay arranque reproducible de la base de datos y las puntuaciones se pueden falsificar trivialmente.**

| Dimensión | Estado | Comentario |
| :--- | :---: | :--- |
| Modelo de datos y backend | ✅ | 10 tablas, 8 módulos, transacciones, roles, storage, tests |
| Frontend definitivo | ✅ | SPA completa: catálogo, perfil, rankings, tienda, reseñas, reportes, admin |
| Minijuegos | ⚠️ | Trivia y Memory existen y están empaquetados, pero no se publican solos |
| Flujo "registro → jugar → puntaje → ranking" | ⚠️ | Funciona si la BD y los bundles se preparan a mano; falla en instalación limpia |
| Anti-cheat / integridad de ranking | ❌ | El cliente no usa el `match_token`; el servidor confía en el score enviado |
| Arranque reproducible (`docker compose up`) | ❌ | No hay runner de migraciones ni quickstart; el API arranca contra una BD vacía |
| Documentación como entregable | ⚠️ | Los checklists dicen "pendiente" para cosas ya implementadas |
| Calidad automatizada | ⚠️ | Backend con 66 pruebas y typecheck OK; sin E2E de navegador ni CI visible |

---

## 1. Lo que sí cumple para un MVP

### Backend: sólido y prácticamente completo
- Autenticación con registro, login, invitados, JWT, bcrypt, roles `player/moderator/admin` y revocación por `token_version` (`server/internal/shared/middleware/auth.go`, `server/migrations/000006_security_hardening.up.sql`).
- Catálogo de juegos y categorías, puntuaciones, rankings globales/diarios/semanales, economía, inventario, compras transaccionales con `SELECT ... FOR UPDATE`, reseñas, reportes y administración.
- Idempotencia de partidas mediante índice único `(player_id, client_match_id)`.
- Almacenamiento abstraído (`local`/`upstash`) con subida de avatares, miniaturas y bundles ZIP validados: límites de tamaño, anti-Zip Slip, sin symlinks, whitelist de extensiones y `index.html` obligatorio (`server/internal/modules/games/application/game_assets_service.go`).
- Respuestas HTTP unificadas, errores tipados, CORS, límite de body JSON y tests unitarios/de integración.

### Frontend: experiencia de producto real
- SPA con rutas para inicio/catálogo, detalle, acceso, perfil, rankings, tienda, reseñas, reportes y panel de administración (`client/web/src/main.ts`).
- Manejo de estados de carga, error, vacío y reintento; etiquetas ARIA, skip link, navegación por teclado y estilos responsive.
- Sesión en `sessionStorage` (mejor que `localStorage`), validación de respuestas y capa HTTP centralizada.
- Panel admin para roles, reportes, moderación de reseñas, creación de juegos, subida de miniaturas y publicación de bundles.

### Minijuegos: integración bien diseñada
- `Trivia` y `Memory` funcionan de forma autónoma (`games/*/index.html`) y como módulo montable con `mount(container, sdk)`.
- El host los aísla en Shadow DOM cerrado y entrega un SDK congelado sin exponer el JWT (`client/web/src/lib/game-host.ts`, `games/platform-sdk.js`).
- Los ZIP están construidos correctamente y contienen `index.html` en la raíz (`games/bundles/trivia.zip`, `games/bundles/memory.zip`).

### Calidad verificada
- `go test -count=1 ./...`: **66 pruebas, todas pasan** (las de PostgreSQL se omiten si no hay `DATABASE_URL`/`TEST_DATABASE_URL`).
- `tsc --noEmit -p tsconfig.web.json`: **sin errores**.
- `go vet ./...`: **sin hallazgos**.

---

## 2. Lo que NO cumple para un MVP (bloqueantes)

### P0.1 — En una instalación limpia no hay ningún juego jugable
La migración seed crea Trivia y Memory con `is_active = TRUE`, pero **no define `bundle_url`** (`server/migrations/000002_seed_catalog.up.sql`). La migración `000005` solo agrega la columna. No hay directorio `uploads/`, no hay comando que suba `games/bundles/*.zip` y el frontend deshabilita el botón cuando no hay bundle:

```ts
// client/web/src/pages/game-detail.ts:63-87
const safeBundle = game.bundle_url ? assetUrl(game.bundle_url, "") : "";
// ...
`Juego aún no publicado`
```

**Resultado:** el usuario ve el catálogo, entra a un juego y no puede jugar. Es el fallo más grave para un MVP de minijuegos.

Además, los thumbnails seed (`trivia-thumb.png`, `memory-thumb.png`) no existen y, aunque existieran, `assetUrl()` los resolvería contra la raíz del API (`http://localhost:8080/trivia-thumb.png`), no contra `/uploads` ni contra el frontend, porque no llevan prefijo `games/`, `avatars/` o `store/`. Se cae al mascot por el fallback: no rompe, pero se ve incompleto.

### P0.2 — El arranque no es reproducible
- `docker-compose.yml` levanta PostgreSQL, el API y el `mock-client`, pero **no aplica migraciones**. `database.go` no hace `AutoMigrate`.
- El README no incluye quickstart ni instrucciones de migración.
- El frontend definitivo (`client/web`) no está en Compose; solo el mock-client.

**Resultado esperado en un clon limpio:** `docker compose up` → `/health` puede responder 200 porque solo hace ping, pero `GET /api/v1/games` falla con 500 por tablas inexistentes. Para el evaluador/usuario nuevo, el producto "no arranca".

### P0.3 — El ranking y la economía son falsificables
El backend tiene un mecanismo correcto de sesión de partida (`POST /api/v1/scores/sessions` y `match_token`), pero **el cliente nunca lo usa**:

- `client/web/src/lib/game-host.ts` envía solo `game_slug`, `game_mode`, `score` y `game_data`.
- `client/web/src/api/modules/scores.ts` no soporta `match_token`, `client_match_id` ni `duration_seconds`.
- `REQUIRE_MATCH_TOKEN=false` por defecto (`server/.env.example`).
- El servidor acepta cualquier score entre `0` y `1.000.000` y calcula recompensas deterministas (`score/10` XP, `score/50` coins) sin rate limiting.

**Resultado:** con un JWT válido y un `curl`, cualquier usuario puede enviar `score: 1000000` repetidamente, dominar rankings y farmear TobyCoins. El endpoint de sesión existe, pero está muerto desde el punto de vista del cliente.

---

## 3. Lo que no cumple, pero no bloquea el MVP

| Brecha | Impacto | Evidencia |
| :--- | :--- | :--- |
| Recompensas de tienda sin efecto real | Los avatares seed apuntan a assets inexistentes (`avatar_toby_gold.png`) y los marcos/temas no se renderizan. Las monedas no tienen un sumidero atractivo. | `server/migrations/000003_seed_store_items.up.sql`, `client/web/src/pages/store.ts`, `client/web/src/pages/profile.ts` |
| Sin rate limiting ni bloqueo de login | Fuerza bruta y spam de puntajes/reseñas posible. | No hay middleware de rate limit en `server/internal/infrastructure/http/router.go` |
| Sin refresh token ni endpoint de logout/revocación | El JWT dura 24 h y el "cerrar sesión" solo borra el token del navegador. | `server/internal/modules/auth/handler/auth_handler.go` solo expone register/login/guest |
| Reseñas duplicables | Un jugador puede publicar infinitas reseñas del mismo juego; no hay unique `(player_id, game_id)`. | `server/migrations/000001_initial_schema.up.sql` |
| Reportes admin sin paginación | La lista crece sin límite. | `client/web/src/api/modules/admin.ts` no envía `limit/offset` para reportes |
| Sin E2E de navegador ni CI | No se valida el recorrido completo registro→juego→ranking→compra. Las integraciones con BD se saltan sin variables. | `server/tests/*`, ausencia de workflow CI |
| Documentación desactualizada | `docs/develop/frontend/checklist.md` marca todas las etapas como pendientes; `docs/develop/checklist.md` deja Etapa 6/7 pendientes; `games/GAMES.md` dice "no implementar minijuegos"; `server/BACKEND.md` promete refresh tokens inexistentes. | Los archivos citados |
| Política de contraseña inconsistente | Backend exige mínimo 6, la UI mínimo 8. | `server/internal/modules/auth/application/auth_service.go:41`, `client/web/src/pages/access.ts:27` |
| Perfil con N+1 | Una petición por juego para cargar subperfiles. Con 2 juegos no importa; no escala. | `client/web/src/pages/profile.ts:132-134` |

---

## 4. La "prueba del checkout limpio"

Esto es lo que pasaría hoy si alguien clona el repo y sigue el sentido común:

1. `docker compose up` → PostgreSQL vacío, API arriba, pero sin tablas.
2. `GET /api/v1/games` → 500 por relación inexistente.
3. Si aplica las migraciones a mano → catálogo con Trivia y Memory.
4. Entra a Trivia → "Juego aún no publicado" porque `bundle_url` es `NULL`.
5. Si un admin sube `games/bundles/trivia.zip` por el panel → el juego ya carga y funciona.
6. Si activa `REQUIRE_MATCH_TOKEN=true` antes de arreglar el cliente → todos los envíos de puntaje fallan con 400.
7. El flujo completo funciona **solo** si alguien hizo los pasos 3 y 5 manualmente, y mantiene el token desactivado.

Eso no es un MVP reproducible; es una demo que depende del estado de la máquina del desarrollador.

---

## 5. Ruta mínima para cerrarlo (priorizada)

### Sprint corto 1 — "Demo jugable desde cero" (P0)
1. **Sembrar bundles y miniaturas.**
   - Opción recomendada: comando `cmd/seed-games` que lea `games/bundles/*.zip`, use `GameAssetsService.UploadBundle` y actualice `bundle_url`; lo mismo para miniaturas reales.
   - Alternativa simple: servir `games/` como estático y sembrar `bundle_url` con una URL absoluta válida.
   - Corregir los thumbnails seed para que usen rutas `games/...` o URLs absolutas.
2. **Runner de migraciones en Compose.**
   - Servicio `migrate` (golang-migrate o imagen equivalente) que aplique `up` antes del API.
   - Añadir servicio del frontend (`client/web`) o documentar `npm install && npm run dev`.
3. **Quickstart en README** con variables, migraciones, seed de juegos y credenciales de prueba (`cmd/seed-local`).

### Sprint corto 2 — "Ranking confiable" (P0/P1)
4. **Conectar el `match_token` de punta a punta.**
   - Al lanzar el juego: `POST /scores/sessions` y pasar `session_id`/`match_token` al host.
   - En `gameOver`: enviar `match_token`, `client_match_id` y `duration_seconds`.
   - Activar `REQUIRE_MATCH_TOKEN=true` en staging.
5. **Añadir plausibilidad y límites.**
   - Score máximo por segundo/modo, rate limit por jugador e IP, y límite de recompensas por ventana temporal.

### Sprint corto 3 — "MVP presentable" (P1)
6. Reemplazar los ítems de tienda sin assets por recompensas reales o marcar marcos/temas como "próximamente".
7. Rate limiting en login/registro, unicidad de reseña por jugador/juego y paginación de reportes.
8. Actualizar checklists y `BACKEND.md`/`GAMES.md` a la realidad.
9. Añadir un smoke test E2E (Playwright o script HTTP) y un workflow de CI.

---

## 6. Criterio de aceptación de MVP

El producto puede llamarse MVP cuando desde un clon limpio se cumpla esto sin pasos manuales ocultos:

- [ ] `docker compose up --build` deja migraciones aplicadas y `/health` OK.
- [ ] El catálogo muestra Trivia y Memory con miniaturas reales.
- [ ] Ambos juegos se abren y se pueden terminar desde la plataforma.
- [ ] Un jugador registrado ve su puntaje, XP y monedas persistidos, y aparece en el ranking.
- [ ] Un invitado puede jugar, pero no persiste ni contamina rankings.
- [ ] Una compra descuenta saldo y aparece en el inventario.
- [ ] El admin puede publicar un ZIP nuevo y el juego queda disponible sin reiniciar.
- [ ] El envío de puntaje exige sesión de partida válida y tiene rate limiting.
- [ ] Existe un smoke test E2E que recorre el flujo anterior.
- [ ] La documentación coincide con lo implementado.

---

## 7. Conclusión

**Fortalezas:** el producto tiene una base técnica muy por encima de un prototipo típico de minijuegos: arquitectura modular, transacciones, roles, storage validado, SDK aislado y dos juegos reales. El esfuerzo restante no es "construir la plataforma", sino **cerrar la última milla de operación y confianza**.

**Riesgo principal:** que la demo se evalúe como "catálogo bonito donde los juegos no se pueden jugar" y que el ranking se perciba como no confiable.

**Estimación:** con los tres P0 resueltos (bundles seed + Compose con migraciones + match token/cliente), el producto pasa de "código avanzado" a **MVP demostrable**. Sin ellos, es un prototipo funcional que depende de preparación manual.

---

## 8. Verificaciones ejecutadas y limitaciones

| Verificación | Resultado |
| :--- | :--- |
| `go test -count=1 ./...` | ✅ 66 pruebas pasan; integraciones PostgreSQL omitidas sin `DATABASE_URL`/`TEST_DATABASE_URL` |
| `tsc --noEmit -p tsconfig.web.json` | ✅ Sin errores |
| `go vet ./...` | ✅ Sin hallazgos |
| `npm run build` | ⚠️ No verificable: `vite` no estaba instalado en `node_modules` (solo TypeScript); existe `dist/` previo, pero debe reconstruirse antes de desplegar |
| E2E en navegador | ⚠️ No ejecutado: Docker no disponible en el entorno de análisis y no hay suite E2E |
| Pruebas con PostgreSQL real | ⚠️ Omitidas por falta de base de datos de prueba en este entorno |
