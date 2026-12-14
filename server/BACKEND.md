# Tobi's Minigames - Especificaciones del Backend

Documento técnico que detalla la arquitectura, estándares, módulos y reglas de negocio para el desarrollo del backend de **TOBY'S MINI GAMES** dentro del directorio `server/`.

---

## 1. Contexto del Área `server/`

El directorio `server/` alberga el núcleo del backend de la plataforma, implementado como un monolito modular en Go. Provee una API REST para la gestión de usuarios, autenticación, persistencia de puntuaciones, rankings, economía virtual y administración de los minijuegos.

> [!IMPORTANT]
> **Distinción clave:** 
> - `server/internal/modules/games/` administra los metadatos, catálogo y lógica de negocio de los juegos en el backend.
> - El directorio raíz `games/` contiene las aplicaciones web jugables independientes que corren en el navegador del cliente.

---

## 2. Stack Tecnológico Acordado

| Componente | Tecnología | Propósito y Justificación |
| :--- | :--- | :--- |
| **Lenguaje** | **Go 1.24+** | Alto rendimiento, tipado estático robusto, concurrencia nativa y bajo consumo de memoria. |
| **Framework HTTP** | **Gin Framework** | Enrutador HTTP eficiente, minimalista y con soporte flexible de middlewares. |
| **ORM** | **GORM** | Mapeo objeto-relacional para agilizar operaciones de persistencia en PostgreSQL. |
| **Base de Datos** | **PostgreSQL** | Motor relacional para asegurar integridad transaccional y consistencia de datos. |
| **Contenedores** | **Docker** (`server/Dockerfile`) | Imagen estandarizada para empaquetado del servicio backend. |
| **Migraciones** | **SQL versionado** (`server/migrations/`) | Scripts incrementales para trazabilidad y versionado de esquemas. |
| **Seguridad** | **JWT & bcrypt** | Autenticación stateless mediante tokens y hashing robusto de contraseñas. |
| **Caché / Sesiones** | **Redis** *(Futuro)* | Integración posterior planificada **únicamente** cuando exista una necesidad justificada (rankings de alta frecuencia, rate limiting). |

> [!NOTE]
> La orquestación de servicios en desarrollo se realiza mediante el `docker-compose.yml` ubicado en la raíz del repositorio. El archivo `server/Dockerfile` pertenece exclusivamente al backend.

---

## 3. Arquitectura: Monolito Modular (Hexagonal Lite)

El backend sigue una arquitectura **Hexagonal Lite (Puertos y Adaptadores)** organizada por módulos funcionales desacoplados.

### 3.1. Capas por Módulo (`server/internal/modules/<modulo>/`)

Cada módulo funcional se divide en cuatro capas estrictas:

```text
server/internal/modules/<modulo>/
├── domain/          # Entidades puras, Value Objects e interfaces (puertos)
├── application/     # Casos de uso y orquestación de la lógica de negocio
├── infrastructure/  # Repositorios GORM, adaptadores de DB y clientes externos
└── handler/         # Controladores Gin, rutas HTTP, DTOs de entrada y salida
```

#### Responsabilidades y Reglas de Dependencia:

1. **`domain/` (Dominio):**
   - Entidades y reglas de negocio puras.
   - Definición de interfaces de repositorios y servicios externos (puertos de salida).
   - **Regla estricta:** No debe importar Gin, GORM, PostgreSQL ni detalles de infraestructura.

2. **`application/` (Aplicación):**
   - Implementa los casos de uso (e.g. `RegisterUserUseCase`, `SubmitScoreUseCase`).
   - Orquesta la lógica del negocio y transacciones.
   - Depende exclusivamente de `domain/`.

3. **`infrastructure/` (Infraestructura):**
   - Implementa los puertos definidos en el dominio utilizando GORM / PostgreSQL (e.g. `PostgresUserRepository`).
   - Conoce detalles de base de datos pero no conceptos de presentación HTTP.

4. **`handler/` (Presentación / Adaptador HTTP):**
   - Define las rutas HTTP y controladores Gin.
   - Deserializa y valida los DTOs de entrada (request).
   - Invoca a los casos de uso de `application/`.
   - Transforma resultados o errores en respuestas JSON unificadas (response).

```mermaid
flowchart TD
    HTTP["Cliente HTTP / Gin Router"] --> Handler["handler (Presentación)"]
    Handler --> App["application (Casos de Uso)"]
    App --> Domain["domain (Entidades y Puertos)"]
    Infra["infrastructure (GORM / PostgreSQL)"] -. implementa puertos .-> Domain
    App --> Infra
```

---

## 4. Organización del Directorio `server/`

```text
server/
├── cmd/
│   └── api/
│       └── main.go                  # Punto de entrada: inicialización de config, DB, rutas y servidor
│
├── internal/
│   ├── modules/                     # Módulos funcionales desacoplados
│   │   ├── auth/                    # Registro, login, sesiones de invitado y middleware JWT
│   │   ├── users/                   # Gestión de perfiles y cuentas de usuario
│   │   ├── games/                   # Catálogo de juegos, metadatos y configuración en backend
│   │   ├── scores/                  # Registro, validación y trazabilidad de puntuaciones
│   │   ├── rankings/                # Tablas de clasificación globales y periódicas
│   │   ├── economy/                 # Moneda virtual, recompensas y tienda
│   │   ├── reviews/                 # Calificaciones y reseñas de juegos
│   │   └── reports/                 # Reporte de incidencias y soporte
│   │
│   ├── shared/                      # Componentes transversales reutilizables
│   │   ├── database/                # Conexión DB, helpers y transacciones
│   │   ├── middleware/              # Auth JWT, CORS, Logger, Recovery
│   │   ├── errors/                  # Tipos de errores de dominio y mapeo HTTP
│   │   ├── response/                # Formato estándar JSON de respuestas
│   │   └── security/                # Hashing bcrypt y gestión de JWT
│   │
│   └── infrastructure/
│       └── config/                  # Lectura de variables de entorno y configuración
│
├── migrations/                      # Scripts SQL versionados (up / down)
├── tests/                           # Pruebas de integración transversales
├── Dockerfile                       # Construcción de la imagen Docker del backend
├── .env.example                     # Plantilla de variables de entorno del servidor
└── go.mod                           # Módulo Go y dependencias versionadas
```

---

## 5. Módulos Funcionales del Backend

1. **`auth`:** Registro de cuentas, autenticación con bcrypt, emisión/validación de JWT y middleware de protección de rutas. No hay refresh token ni endpoint de revocación global; cerrar sesión en el cliente borra el JWT local, que deja de ser válido al expirar según `JWT_EXPIRATION_HOURS`.
2. **`users`:** Administración de perfiles, datos del jugador y subperfiles específicos por juego.
3. **`games`:** Catálogo de minijuegos registrados en la plataforma, configuración de umbrales y metadatos.
4. **`scores`:** Recepción de resultados de partidas, validación de integridad (duración vs puntuación) y almacenamiento de récords individuales.
5. **`rankings`:** Tablas de clasificación por minijuego, globales y temporales (diario, semanal, histórico).
6. **`economy`:** Puntos/monedas acumuladas, catálogo de recompensas (avatares, cosméticos) y procesamiento transaccional de canjes.
7. **`reviews`:** Calificaciones (1 a 5 estrellas) y opiniones de usuarios sobre los minijuegos.
8. **`reports`:** Registro de anomalías técnicas, denuncias de comportamiento o incidencias en partidas.

---

## 6. Reglas de Persistencia y Transacciones

1. **Transacciones Obligatorias:** Toda operación que involucre múltiples escrituras o afecte saldos e inventarios debe ejecutarse dentro de una transacción de base de datos.
   - *Ejemplo en `economy`:* Validar saldo → Descontar monedas → Crear registro de ítem → Registrar auditoría.
2. **Migraciones Versionadas:** No utilizar migraciones automáticas destructivas en entornos productivos o compartidos. Todo cambio de esquema requiere un archivo `.sql` en `server/migrations/`.
3. **Independencia del Dominio:** Las entidades de `domain/` no deben estar atadas a tags o tipos exclusivos de GORM.

---

## 7. Formato Estándar de Respuestas HTTP

Todas las respuestas expuestas por los handlers deben utilizar el formato unificado provisto por `internal/shared/response`:

### Respuesta Exitosa:
```json
{
  "success": true,
  "data": { ... },
  "message": "Operación realizada con éxito"
}
```

### Respuesta de Error:
```json
{
  "success": false,
  "error": {
    "code": "INVALID_CREDENTIALS",
    "message": "El correo o la contraseña son incorrectos",
    "details": null
  }
}
```

---

## 8. Contratos Públicos de Catálogo (`games`)

1. **`GET /api/v1/categories`:**
   - Retorna todas las categorías disponibles ordenadas alfabéticamente por `name_category`:
     ```json
     {
       "success": true,
       "data": { "categories": [ { "category_id": 1, "name_category": "...", "category_desc": "...", "category_slug": "..." } ] },
       "message": "Categories retrieved successfully"
     }
     ```
2. **`GET /api/v1/games` (con filtro opcional `?category=<slug>`):**
   - Sin parámetro `category`: retorna todos los minijuegos activos (`is_active = true`).
   - Con `category=<slug>`:
     - Si el `slug` **no existe** en `categories`, responde `404 NOT_FOUND`.
     - Si el `slug` **existe** pero no tiene juegos activos asignados, responde `200 OK` con `{ "games": [] }` (lista vacía, nunca `null`).
3. **`GET /api/v1/games/:slug`:**
   - Retorna el detalle completo del minijuego incluyendo su arreglo `categories`, o `404 NOT_FOUND` si el `slug` no existe.

---

## 9. Contratos de Puntuaciones (`scores`) y Clasificación (`rankings`)

1. **`POST /api/v1/scores/sessions` (Protegido `AuthRequired` — acepta `player` y `guest`):**
   - Body: `{ "game_slug", "game_mode"? }`.
   - Responde `201 Created` con `{ "session_id", "match_token", "game_slug", "game_mode", "issued_at", "expires_at" }`. El token firmado vincula sujeto, juego, modo e identificador de sesión.
2. **`POST /api/v1/scores` (Protegido `AuthRequired` — acepta `player` y `guest`):**
   - Body: `{ "game_slug", "game_mode"?, "score", "duration_seconds", "match_token", "client_match_id", "game_data"? }`.
   - En el stack Compose el token de partida es obligatorio. El servidor valida firma, expiración, sujeto, juego, modo, duración y los límites de score de Trivia/Memory. La sesión vincula una puntuación persistida a una clave idempotente para evitar duplicar recompensas.
   - `score < 0` retorna `400 VALIDATION_ERROR`. `score == 0` es válido sin recompensa.
   - **Invitado (`guest`):** Responde `200 OK` con `{ "persisted": false, ... }` sin escribir en PostgreSQL.
   - **Jugador (`player`):** Calcula `xp_earned` y `tobycoins_earned` en el servidor y ejecuta una transacción atómica (`match_history` + `game_profiles` + `players`), respondiendo `201 Created` con `{ "persisted": true, "match_id", ... }`.
3. **`GET /api/v1/users/me/matches` (Protegido `PlayerOnly`):**
   - Query params opcionales: `?game=<slug>&mode=<game_mode>&limit=20&offset=0`.
4. **`GET /api/v1/rankings` y `GET /api/v1/rankings/:slug` (Públicos):**
   - Query params opcionales: `?period=all|daily|weekly&limit=10`.
   - `all` consulta `game_profiles`; `daily`/`weekly` agregan `MAX(score_obtained)` sobre `match_history`.

---

## 10. Contratos de Tienda Virtual e Inventario (`economy`)

1. **`GET /api/v1/store/items` (Pública):**
   - Query param opcional: `?category=<categoria_slug>`.
   - Retorna `{ "items": [ { "item_id", "game_id", "item_name", "desc_item", "price", "metadata", "categoria_slug" } ] }` ordenados por `price ASC`.
2. **`GET /api/v1/users/me/inventory` (Protegido `PlayerOnly`):**
   - Invitados reciben `403 FORBIDDEN`.
   - Retorna `{ "items": [ { "inventory_id", "item_id", "item_name", "desc_item", "categoria_slug", "metadata", "is_equiped" } ] }`.
3. **`POST /api/v1/store/purchase` (Protegido `PlayerOnly`):**
   - Body: `{ "item_id": "<uuid>" }`.
   - Ejecuta transacción SQL atómica bloqueando la fila del jugador (`SELECT ... FOR UPDATE`).
   - Respuesta `201 Created`: `{ "inventory_id", "item_id", "item_name", "remaining_tobycoin": 120 }`.
   - Códigos de error específicos:
     - `404 NOT_FOUND`: el ítem no existe.
     - `409 ITEM_ALREADY_OWNED`: el jugador ya posee este ítem en su inventario.
     - `409 INSUFFICIENT_FUNDS`: el saldo de `tobycoin` del jugador es menor al precio del ítem.
4. **`PATCH /api/v1/users/me/inventory/:item_id/equip` (Protegido `PlayerOnly`):**
   - Path: `item_id` (UUID). Body opcional: `{ "equip": true | false }` (por defecto `true`).
   - Respuesta `200 OK`: `{ "inventory_id", "item_id", "is_equiped": true, "avatar_path"?: "..." }`.
   - Si `categoria_slug == "avatar"` y `equip == true`, desmarca otros avatares equipados del jugador y actualiza automáticamente `players.avatar_path` con `metadata.asset_path`.

---

## 11. Contratos de Identidad, Sanitización y Protección de Guests (`auth` / `users`)

1. **Separación `display_name` vs `nickname` canónico:**
   - Todo nombre recibido en `POST /api/v1/auth/register`, `PATCH /api/v1/users/me` y `POST /api/v1/auth/guest` pasa por normalización Unicode (`NFKC`), limpieza de caracteres de control/invisibles, colapso de espacios y prohibición explícita de `#`.
   - **`display_name`:** conserva las mayúsculas, minúsculas y tildes válidas del jugador.
   - **`nickname`:** versión canónica (sin diacríticos, en minúsculas y con separadores normalizados) sujeta a índice `UNIQUE` en `players`.
   - Los prefijos canónicos `invitado_` y `guest_` están reservados exclusivamente para sesiones de invitados (`400 VALIDATION_ERROR` si un registrado intenta usarlos).
2. **Sesiones `guest` (`POST /api/v1/auth/guest`):**
   - Si se envía `nickname`, se valida su forma canónica contra `players`; si coincide con un jugador registrado, responde `409 CONFLICT`.
   - Si está libre, el servidor añade un discriminador efímero (`#xxxx`) al `nickname` y al `display_name` (o genera `Invitado_xxxx` / `invitado_xxxx` si viene vacío) y expone ambos en el JWT (`TokenClaims.Nickname` y `TokenClaims.DisplayName`).
3. **Actualización de perfil (`PATCH /api/v1/users/me`):**
   - Cambiar solo el estilo del propio nombre (mismo `nickname` canónico) se permite sin conflicto; intentar usar el `nickname` canónico de otro jugador responde `409 CONFLICT`.

---

## 12. Contratos de Reseñas (`reviews`), Reportes (`reports`) y Gestión Administrativa (`admin`)

1. **Middlewares de Rol (`internal/shared/middleware/auth.go`):**
   - `AdminOnly`: restringe a `role == "admin"`, devolviendo `403 FORBIDDEN` con `"Acceso denegado. No tiene permisos de administrador."`.
   - `ModeratorOrAdmin`: restringe a `role IN ("admin", "moderator")`.
2. **Reseñas (`reviews` — HU-08):**
   - `GET /api/v1/games/:slug/reviews` (Pública): retorna `{ "average_rating", "total_count", "reviews" }` ordenadas por `created_at DESC` con `display_name` del autor.
   - `POST /api/v1/games/:slug/reviews` (`PlayerOnly`): requiere `rating` (`1..5`) y `comment` no vacío.
   - `PATCH /api/v1/reviews/:id` y `DELETE /api/v1/reviews/:id` (`PlayerOnly`): solo el autor (`review.player_id == currentPlayerID`); si pertenece a otro jugador retorna `403 FORBIDDEN`.
   - `DELETE /api/v1/admin/reviews/:id` (`ModeratorOrAdmin`): eliminación por moderación.
3. **Reportes (`reports` — SRS 3.2 #11):**
   - `POST /api/v1/reports` (`PlayerOnly`): recibe `{ "game_slug"?, "description" }` y crea el reporte en estado `pending`.
   - `GET /api/v1/users/me/reports` (`PlayerOnly`): lista los reportes del jugador autenticado.
   - `GET /api/v1/admin/reports` (`ModeratorOrAdmin`): lista reportes con filtro opcional `?status=pending|in_review|reviewed|resolved|dismissed`.
   - `PATCH /api/v1/admin/reports/:id/status` (`ModeratorOrAdmin`): actualiza el estado del reporte.
4. **Administración de Roles y Catálogo (`AdminOnly` — HT-03, HT-18):**
   - `GET /api/v1/admin/players` (`AdminOnly`): lista jugadores con paginación (`limit` predeterminado `20`, rango `1..100`; `offset` predeterminado `0`) y filtros opcionales `search` (coincidencia parcial, sin distinción entre mayúsculas/minúsculas sobre `display_name` o `nickname`) y `role=player|moderator|admin`. Responde `{ "players": [{ "player_id", "nickname", "display_name", "role" }], "total_count", "limit", "offset" }`; no expone email ni credenciales. `search` admite hasta 100 caracteres. Parámetros inválidos responden `400 VALIDATION_ERROR`.
   - `PATCH /api/v1/admin/players/:id/role`: asigna `player`, `moderator` o `admin`.
   - `POST /api/v1/admin/games`: crea un nuevo minijuego en el catálogo (`409 CONFLICT` si el `name_slug` ya existe).
   - `PATCH /api/v1/admin/games/:slug`: actualiza metadatos o `is_active` para activar/desactivar juegos en caliente.
5. **Bandeja de moderación de reseñas (`ModeratorOrAdmin`):**
   - `GET /api/v1/admin/reviews`: lista reseñas de todos los juegos ordenadas por `created_at DESC` y `review_id DESC`; acepta `game_id` positivo opcional y paginación (`limit` predeterminado `20`, rango `1..100`; `offset` predeterminado `0`). Responde `{ "reviews": [{ "review_id", "player_id", "game_id", "game_name", "game_slug", "display_name", "nickname", "avatar_path", "rating", "comment", "created_at" }], "total_count", "limit", "offset" }`. Parámetros inválidos responden `400 VALIDATION_ERROR`.
6. **Protección contra envíos repetitivos:**
   - El middleware de rate limit en memoria limita por conexión remota y, cuando existe, sujeto autenticado. Se aplica a registro, login, invitados, puntuaciones, inicio de sesión de partida, reseñas, reportes y compras. Responde `429 RATE_LIMITED` con `Retry-After`.
   - Es un control básico para una instancia; no reemplaza un rate limiter compartido entre réplicas ni una verificación autoritativa del estado interno del juego. Los tokens firmados y límites de score reducen abuso simple, pero no prueban que el cliente ejecutó honestamente la partida.

---

## 13. Almacenamiento de Archivos (`BlobStorage`) y Subida de Avatares (Sub-fase 6.1)

1. **Abstracción de Storage (`internal/shared/storage/`):**
   - `BlobStorage` define `Put`, `Get`, `Stat`, `Delete` y `SignedURL`.
   - Driver `local` (`internal/shared/storage/local`): almacena en `STORAGE_LOCAL_DIR` (por defecto `uploads/`) y el router sirve estáticamente `/uploads`.
   - Driver `upstash` (`internal/shared/storage/upstash.go`): usa `github.com/upstash/blob-go` con `UPSTASH_BLOB_TOKEN`.
2. **Subida de Avatar (`POST /api/v1/users/me/avatar`, `PlayerOnly`):**
   - Recibe `multipart/form-data` con campo `file` (máximo `2 MB`).
   - Valida el MIME real mediante *magic bytes* (`image/png`, `image/jpeg`, `image/webp`).
   - Guarda en `avatars/<player_id>-<timestamp>.<ext>`, actualiza `players.avatar_path` y elimina el avatar anterior si aplica.
3. **Miniaturas y Paquetes de Minijuegos (`AdminOnly` — Etapa 7 / `HT-03`):**
   - `POST /api/v1/admin/games/:slug/thumbnail`: sube miniatura (`<= 2 MB`, `png`/`jpeg`/`webp`) bajo `games/<slug>/thumbnail-<ts>.<ext>` y actualiza `thumbnail_slug` en caliente.
   - `POST /api/v1/admin/games/:slug/bundle`: sube paquete `.zip` (`<= 5 MB` comprimido, `<= 20 MB` descomprimido, `<= 200` archivos, sin Zip Slip/symlinks/rutas duplicadas y con *whitelist* de extensiones web estáticas). Requiere `index.html` y `game.js` en la raíz; `game.js` exporta `mount(container, sdk)`.
   - Los bundles se sirven por `GET /game-bundles/games/<slug>/v-<ts>/<archivo>`, también cuando el almacenamiento es externo. El proxy aplica `nosniff`, CSP y CORS solo para recursos públicos; no se usa directamente el URL del proveedor.
   - El frontend ejecuta `game.js` en un `iframe sandbox` de origen opaco. Solo expone el SDK de mensajes validado; nunca entrega JWT o `match_token`.

## 14. Usuarios locales de prueba

`go run ./cmd/seed-local` crea, en una base local de desarrollo con las migraciones aplicadas, tres cuentas para probar permisos:

| Rol | Correo |
| :--- | :--- |
| `player` | `local-seed-player@toby.test` |
| `moderator` | `local-seed-moderator@toby.test` |
| `admin` | `local-seed-admin@toby.test` |

El comando exige `ENVIRONMENT=development`, genera contraseñas aleatorias al crear las cuentas y las muestra una sola vez en la terminal. Si las cuentas ya existen, conserva sus contraseñas; usa `go run ./cmd/seed-local --reset-passwords` para rotarlas e invalidar sus sesiones. No ejecutes esta utilidad contra bases compartidas o productivas. Desde el directorio `server/`, configura `.env` con el `DATABASE_URL` local y ejecuta el comando; no aplica migraciones automáticamente.

El servicio Compose usa `migrate/migrate` para aplicar `server/migrations/` antes de iniciar la API. El entrypoint de la API ejecuta `cmd/seed-games` antes del servidor; esta carga idempotente usa el driver configurado y provisiona los ZIP versionados y assets predeterminados del catálogo/tienda.
