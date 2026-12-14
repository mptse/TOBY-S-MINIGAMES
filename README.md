# TOBY'S MINI GAMES

Plataforma web de entretenimiento interactivo diseñada para ofrecer una experiencia de juego directa, rápida y ligera desde cualquier navegador, sin descargas ni instalaciones.

El proyecto permite a los jugadores registrarse, personalizar perfiles, guardar su progreso en subperfiles por juego, competir en tablas de clasificación globales y periódicas, y canjear recompensas en una tienda virtual de puntos.

---

## Estructura del Monorepo

El repositorio está organizado en tres áreas claramente delimitadas para permitir un desarrollo progresivo y desacoplado:

```text
tobys-mini-games/
│
├── AGENTS.md                # Guía principal para agentes y desarrolladores
├── README.md                # Este documento general
├── .gitignore               # Reglas de exclusión de Git
├── docker-compose.yml       # Orquestación de servicios en desarrollo
│
├── server/                  # Backend: API REST en Go, Gin, GORM y PostgreSQL
├── client/                  # Cliente: Mock-client de pruebas y frontend web
└── games/                   # Minijuegos: aplicaciones web jugables independientes
```

---

## Contenido de las Áreas y Tecnologías

### 1. `server/` — Backend
Servidor central y API REST de la plataforma.
- **Tecnologías:** Go 1.24+, Gin Framework, GORM, PostgreSQL, Docker, JWT, bcrypt y migraciones SQL versionadas. (Redis previsto como integración futura justificada).
- **Arquitectura:** Monolito modular con Arquitectura Hexagonal Lite (`domain`, `application`, `infrastructure`, `handler`).

### 2. `client/` — Cliente de la Plataforma
Interfaces que interactúan con el backend.
- **`mock-client/`:** Cliente de prueba temporal en HTML5, CSS3 y JavaScript vanilla (Fetch API) para validar los endpoints del backend mientras se definen los diseños finales.
- **`web/`:** Frontend definitivo de la plataforma, construido con TypeScript y Vite.

### 3. `games/` — Minijuegos
Trivia y Memory son aplicaciones web interactivas que pueden ejecutarse de forma autónoma o montarse en la plataforma.
- **Tecnologías:** HTML5, CSS3 y JavaScript; sin motor gráfico pesado para estas mecánicas.
- **Integración:** `PlatformSDK` encapsula la sesión de partida y el envío del resultado al backend.

---

## Documentación del Proyecto

Cada área cuenta con su propio documento de especificaciones técnicas:

| Documento | Enfoque |
| :--- | :--- |
| [AGENTS.md](AGENTS.md) | **Guía Principal:** Reglas globales, principios de desarrollo y flujo de trabajo. |
| [server/BACKEND.md](server/BACKEND.md) | **Backend:** Arquitectura Hexagonal Lite, módulos funcionales y base de datos. |
| [client/UI.md](client/UI.md) | **Cliente:** Funcionamiento del `mock-client` y directrices de UI. |
| [games/GAMES.md](games/GAMES.md) | **Minijuegos:** Estándares de desarrollo de minijuegos y `PlatformSDK`. |

---

## Inicio rápido local

Requisitos: Docker Compose y, para reconstruir el frontend fuera de Docker, Node.js 22 o superior.

1. Copia `server/.env.example` a `.env` en la raíz del repositorio y conserva estos valores solo para desarrollo local.
2. Desde la raíz del repositorio ejecuta:

   ```powershell
   docker compose up --build
   ```

   Compose espera a PostgreSQL, aplica las migraciones versionadas y luego inicia la API y el frontend.
3. Abre el frontend en <http://localhost:5173>. La API está en <http://localhost:8080> y su verificación de salud en <http://localhost:8080/health>. El mock-client opcional está en <http://localhost:3000>.
4. Para detener los servicios, pulsa `Ctrl+C` y ejecuta `docker compose down`.

El arranque aplica las migraciones versionadas y provisiona idempotentemente bundles y miniaturas del catálogo en el storage local. Los datos de PostgreSQL y archivos subidos persisten en volúmenes Docker. Para borrar esos datos locales descartables, ejecuta `docker compose down --volumes`; no uses ese comando si necesitas conservarlos.

Para comprobar los recorridos principales contra el stack activo, ejecuta `npm run smoke` desde `client/web/`. Este smoke test valida la API, bundles, partidas firmadas, idempotencia, rankings, compras e invitado; no sustituye una prueba visual manual de los minijuegos en navegador.
