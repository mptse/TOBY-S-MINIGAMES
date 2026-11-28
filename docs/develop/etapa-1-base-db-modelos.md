# Etapa 1 — Base del Servidor, Esquema DB y Modelos

## Qué se hizo
1. **Entorno y Configuración (`b12ad89`):** Inicialización del módulo Go, configuración unificada mediante `DATABASE_URL` y servicio PostgreSQL 16 en Docker.
2. **Migración SQL Inicial (`6907423`):** Definición DDL versionada de las 10 tablas del modelo relacional (`players`, `games`, `categories`, `game_categories`, `match_history`, `items`, `inventories`, `game_profiles`, `game_reviews`, `reports`).
3. **Dominio Puro, Modelos GORM y Mappers (`c6ad8ce`, `da8a75d`):** Entidades sin dependencias de GORM en `domain/`, helper compartido para `JSONB`, modelos GORM (`*_model.go`) y conversores dedicados (`mapper.go`) en `infrastructure/`.
4. **Repositorios Base y Prueba Real (`e6826ba`):** Ajuste de puerto Docker PostgreSQL a `5433`, `Ping(ctx, db)`, `PostgresPlayerRepository`, `PostgresGameProfileRepository`, `PostgresGameRepository` y prueba de integración contra PostgreSQL.

## Módulos y Áreas
- **Raíz:** `docker-compose.yml`
- **`server/`:** `cmd/api/`, `internal/infrastructure/config/`, `internal/shared/database/`, `migrations/`, `internal/modules/{users,games,scores,economy,reviews,reports}/{domain,infrastructure}/`, `tests/`

## Archivos Clave
- [docker-compose.yml](../../docker-compose.yml)
- [server/.env.example](../../server/.env.example)
- [000001_initial_schema.up.sql](../../server/migrations/000001_initial_schema.up.sql) / [.down.sql](../../server/migrations/000001_initial_schema.down.sql)
- [database.go](../../server/internal/shared/database/database.go) y [jsonb.go](../../server/internal/shared/database/jsonb.go)
- [persistence_integration_test.go](../../server/tests/persistence_integration_test.go)

## Justificaciones Técnicas
- **`DATABASE_URL` única:** Simplifica el despliegue en Docker y la portabilidad frente a múltiples variables sueltas.
- **`game_data JSONB` en `game_profiles`:** Permite que cada minijuego guarde su propia estructura de progreso (mundos, niveles, récords por pista) sin alterar el esquema SQL.
- **Separación `domain/` vs `infrastructure/` + `mapper.go`:** Cumple Hexagonal Lite evitando tags o tipos de GORM dentro de la lógica de negocio.
- **Puerto `5433` en Docker:** Evita colisión con instancias locales de PostgreSQL en Windows (`5432`).
