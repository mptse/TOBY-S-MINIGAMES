# Etapa 7 — Assets de Minijuegos, `PlatformSDK`, Cliente HTTP (`client/web/src/api/`) y Pruebas de Carga

## Qué se hizo
1. **Integración de Storage para Minijuegos (`HT-03`):**
   - Migración `000005_game_bundle_url` ampliando `thumbnail_slug` a `VARCHAR(500)` y agregando `bundle_url VARCHAR(500)`.
   - `GameAssetsService` (`games/application/game_assets_service.go`) y `GameAssetsHandler` (`games/handler/game_assets_handler.go`) con rutas `AdminOnly`:
     - `POST /api/v1/admin/games/:slug/thumbnail` (`<= 2 MB`, magic bytes `png`/`jpeg`/`webp`).
     - `POST /api/v1/admin/games/:slug/bundle` (`.zip <= 5 MB`, `<= 20 MB` descomprimido, `<= 200` archivos, anti-Zip Slip, sin symlinks, *whitelist* de extensiones web estáticas, `index.html` obligatorio en raíz).
   - Formularios agregados en `client/mock-client/`.
2. **Contrato y Puente `PlatformSDK` sin `window.postMessage` (`games/`):**
   - Especificación formal en `games/GAMES.md` (Sección 5) usando montaje en Shadow DOM (`mode: "closed"`) e instancia sellada (`Object.freeze`) por *closure*.
   - Implementación en `games/platform-sdk.js` (`createHostSDK`), manteniendo el JWT y `httpClient` aislados en el Host.
3. **Capa HTTP en TypeScript (`client/web/src/api/`, `HU-02`):**
   - `tsconfig.json`, `package.json`, `types.ts`, `httpClient.ts` (`ApiError`, manejo de JWT, normalización `{ success, data, error }`, errores de red y `FormData`) y 9 módulos por dominio (`auth`, `users`, `games`, `scores`, `rankings`, `store`, `reviews`, `reports`, `admin`) + `index.ts`.
4. **Pruebas de Carga (`HU-04`, `HU-05`):**
   - `server/tests/load_test.go` (`TestLoad_50ConcurrentStorageAndStatic` y `TestLoad_50ConcurrentUsers` con 50 goroutines simultáneas).
