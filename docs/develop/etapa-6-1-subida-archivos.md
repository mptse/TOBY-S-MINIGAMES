# Etapa 6.1 — Almacenamiento de Archivos (`BlobStorage`) y Subida de Avatares

## Qué se hizo
1. **Capa transversal de almacenamiento (`server/internal/shared/storage/`):**
   - Interfaz `BlobStorage` (`Put`, `Get`, `Stat`, `Delete`, `SignedURL`).
   - Implementación local en `storage/local/` (`local.Storage`) con `DefaultBaseDir = "uploads"` (agregado a `.gitignore`), escritura atómica, prevención de *path traversal* y metadatos en `.meta/`.
   - Implementación remota `UpstashStorage` (`upstash.go`) usando `github.com/upstash/blob-go`.
2. **Configuración y Wiring (`config.go`, `.env.example`, `cmd/api/main.go`, `router.go`):**
   - Variables `STORAGE_DRIVER` (`local` | `upstash`), `STORAGE_LOCAL_DIR`, `STORAGE_PUBLIC_URL` y `UPSTASH_BLOB_TOKEN`.
   - `NewRouterWithStorage` monta `/uploads` cuando se usa almacenamiento local y registra `AvatarHandler`.
3. **Servicio y Handler dedicados en `users`:**
   - `AvatarService` (`users/application/avatar_service.go`) y `AvatarHandler` (`users/handler/avatar_handler.go`) para `POST /api/v1/users/me/avatar`.
   - Valida límite de `2 MB` y MIME real por *magic bytes* (`image/png`, `image/jpeg`, `image/webp`), actualiza `avatar_path` y limpia el avatar previo.
4. **Pruebas y `mock-client`:**
   - `avatar_service_test.go`, `local_test.go`, `storage_test.go` y `TestHTTPIntegration_AvatarUpload` en `server/tests/http_integration_test.go`.
   - Formulario `POST /users/me/avatar` con vista previa en `client/mock-client/`.
