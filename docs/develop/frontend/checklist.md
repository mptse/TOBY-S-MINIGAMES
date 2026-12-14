# Checklist de Desarrollo — Frontend

Seguimiento de las etapas para construir el frontend definitivo en `client/web/`. Cada etapa enlaza a su documento de alcance y criterios de aceptación.

Consulta [Arquitectura y maquetación](./arquitectura-y-maquetacion.md) para conocer la estructura y la interfaz implementadas actualmente.

## Etapas implementadas

- [x] **[Etapa 1 — Base visual y estructura](etapa-1-frontend.md)**
  - Estructura inicial, diseño adaptable, navegación común y componentes visuales reutilizables.
- [x] **[Etapa 2 — Acceso y sesión](etapa-2-frontend.md)**
  - Registro, inicio y cierre de sesión, manejo de sesión y vistas según autenticación.
- [x] **[Etapa 3 — Inicio, catálogo y categorías](etapa-3-frontend.md)**
  - Pantallas de inicio y catálogo conectadas a juegos, categorías y filtros.
- [x] **[Etapa 4 — Perfil, partidas y rankings](etapa-4-frontend.md)**
  - Perfil del jugador, historial de partidas, resultados y tablas de clasificación.
- [x] **[Etapa 5 — Nickname, economía y tienda](etapa-5-frontend.md)**
  - Nickname, saldo, compra de artículos, inventario y equipamiento de avatares.
- [x] **[Etapa 6 — Carga de imágenes](etapa-6-frontend.md)**
  - Carga y visualización de imágenes de perfil, con validación y estados de transferencia.
- [x] **[Etapa 7 — Reseñas, reportes y administración](etapa-7-frontend.md)**
  - Formularios de reseñas y reportes, y pantallas administrativas según el rol.
- [ ] **[Etapa 8 — Integración de minijuegos y validación final](etapa-8-frontend.md)** *(implementación lista; aceptación pendiente)*
  - Integración de `PlatformSDK`, tokens de partida, envío de puntuaciones y soporte de modos implementados.
  - Pendiente: ejecutar el smoke test con API/PostgreSQL y validar visualmente los recorridos completos en navegador.

## Criterios generales

- Avanzar cuando estén disponibles los contratos del backend requeridos por cada etapa.
- Reutilizar la estructura y el cliente HTTP TypeScript existentes en `client/web/`; no crear una segunda capa de llamadas a la API.
- No inventar endpoints, campos ni reglas de negocio. Consultar `server/BACKEND.md` y `games/GAMES.md` cuando corresponda.
- Cada pantalla debe contemplar carga, error y ausencia de datos, y ser usable en móvil, escritorio y con teclado.
- Marcar una etapa como completada solo después de cumplir sus criterios de aceptación y ejecutar las verificaciones disponibles.
