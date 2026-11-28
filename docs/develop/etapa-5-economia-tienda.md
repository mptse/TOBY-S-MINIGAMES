# Etapa 5 — Economía Virtual y Tienda

## Qué se hizo
1. **Seed de Ítems Iniciales (`server/migrations/`):**
   - Creadas las migraciones `000003_seed_store_items.up.sql` y `.down.sql` con 6 recompensas iniciales (`avatar`, `frame`, `theme`) usando `INSERT INTO items ... ON CONFLICT (item_name) DO NOTHING` y metadatos en `JSONB` (`asset_path`, `color`, `theme_id`).
2. **Módulo `economy` (`domain`, `application`, `infrastructure`, `handler`):**
   - Implementados `PostgresItemRepository` (`ListAll` ordenado por `price ASC` con filtro opcional `?category=`) y `PostgresInventoryRepository` (`ListByPlayer` con `JOIN items`, `PurchaseItemTransaction` y `SetEquipStatus`).
   - Compra atómica con bloqueo de fila `SELECT ... FOR UPDATE` (`clause.Locking{Strength: "UPDATE"}`), validaciones de ítem inexistente (`404 NOT_FOUND`), propiedad duplicada (`409 ITEM_ALREADY_OWNED`) y saldo insuficiente (`409 INSUFFICIENT_FUNDS`).
   - Equipamiento de ítems con sincronización automática de `players.avatar_path` y desequipamiento de otros avatares cuando `categoria_slug == "avatar"` y `equip == true`.
   - Expuestos `GET /api/v1/store/items`, `GET /api/v1/users/me/inventory`, `POST /api/v1/store/purchase` y `PATCH /api/v1/users/me/inventory/:item_id/equip` (protegidos con `PlayerOnly` salvo el catálogo público).
3. **Pruebas, Documentación y Mock-Client:**
   - Documentados los 4 endpoints y códigos de error en `server/BACKEND.md`.
   - Agregado `TestHTTPIntegration_StoreAndInventory` en `server/tests/http_integration_test.go`.
   - Añadida la sección **6. Tienda e Inventario** en `client/mock-client/` con listado por categoría, compra, equipamiento y visualización de saldo actualizado.

## Módulos y Áreas
- **`server/`:** `migrations/000003_*`, `internal/shared/errors/errors.go`, `internal/modules/economy/`, `internal/infrastructure/http/router.go`, `BACKEND.md`, `tests/http_integration_test.go`
- **`client/mock-client/`:** `index.html`, `js/app.js`

## Archivos Clave
- [000003_seed_store_items.up.sql](../../server/migrations/000003_seed_store_items.up.sql)
- [postgres_item_repository.go](../../server/internal/modules/economy/infrastructure/postgres_item_repository.go) y [postgres_inventory_repository.go](../../server/internal/modules/economy/infrastructure/postgres_inventory_repository.go)
- [economy_service.go](../../server/internal/modules/economy/application/economy_service.go) y [economy_handler.go](../../server/internal/modules/economy/handler/economy_handler.go)

## Justificaciones Técnicas
- **Bloqueo pesimista `FOR UPDATE` en `PurchaseItemTransaction`:** Previene condiciones de carrera si un jugador envía dos peticiones concurrentes de compra con saldo justo para una sola.
- **Códigos de error explícitos (`INSUFFICIENT_FUNDS`, `ITEM_ALREADY_OWNED`):** Permiten al cliente distinguir claramente entre falta de Tobycoins y un ítem ya adquirido sin depender de mensajes textuales.
