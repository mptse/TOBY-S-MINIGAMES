# Plan de cierre del MVP — Toby's Minigames

**Base:** [analisis-mvp.md](./analisis-mvp.md), contrastado con `docker-compose.yml`, `README.md`, `server/BACKEND.md`, `client/UI.md`, `games/GAMES.md` y los checklists actuales.

**Objetivo:** que una persona pueda clonar el repositorio, arrancarlo sin preparación manual oculta y completar un recorrido jugable y verificable.

> **Estado al 14-12-2026:** implementación de arranque, assets, sesiones firmadas, controles básicos de abuso y documentación en curso de cierre. La prueba Compose desde volúmenes limpios no se pudo ejecutar porque el daemon de Docker Desktop no está disponible. Se dejan sin marcar los criterios que requieren esa evidencia.

## Resultado esperado

Dar por listo el MVP cuando, desde un entorno limpio:

- el arranque levanta PostgreSQL, aplica migraciones y deja accesible la interfaz documentada;
- el catálogo y los dos juegos tienen bundles y miniaturas disponibles sin que un administrador los cargue a mano;
- un jugador puede registrarse, jugar, guardar puntuación/progreso/recompensas, aparecer en rankings y hacer una compra;
- un invitado puede jugar sin escribir puntuaciones o contaminar rankings;
- cada puntuación persistida requiere una sesión de partida válida y está sujeta a límites del servidor;
- el flujo tiene una prueba automatizada y la documentación coincide con el producto.

## Prioridad y orden de ejecución

### Fase 0 — Congelar alcance y criterios

- [x] Confirmar que el MVP de demostración incluye Trivia, Memory, tienda, invitado y panel administrativo básico.
- [x] Definir qué se acepta como protección de puntuaciones: el token de partida y los límites reducen envíos arbitrarios y repetición, pero no prueban por sí solos que el cliente ejecutó honestamente el juego.
- [x] Registrar en el checklist qué se considera fuera del MVP (por ejemplo, refresh tokens o pruebas de carga extensas) para no confundirlo con bloqueantes.

**Salida:** alcance y criterios de aceptación acordados; contrato de `match_token` y sesión de juego definido entre API, host y SDK.

### Fase 1 — Arranque reproducible (**P0**, bloqueante)

**Dependencia:** ninguna.

- [x] Añadir al Compose un paso de migración que espere a PostgreSQL saludable y termine con error si una migración falla. Reutilizar el formato SQL existente y evitar `AutoMigrate`.
- [x] Hacer que la API espere a que la migración termine correctamente.
- [x] Elegir y documentar una sola forma soportada de servir `client/web` en desarrollo (servicio Compose); no dejar el mock-client como única interfaz arrancada por defecto.
- [x] Revisar la configuración local de `JWT_SECRET`: documentar un valor de desarrollo y aclarar que no es apto para despliegue.
- [x] Añadir un quickstart con requisitos, variables, comando de arranque, URLs, apagado y reinicio local.

**Aceptación:** con los volúmenes iniciales vacíos, el comando documentado crea el esquema, la API responde a `/health` y a `GET /api/v1/games`, y la interfaz elegida carga. Un fallo de migración impide declarar el stack listo.

### Fase 2 — Juegos y assets disponibles al primer arranque (**P0**, bloqueante)

**Dependencia:** Fase 1 para garantizar que ya existe la base y el almacenamiento local.

- [x] Implementar una carga seed idempotente usando las validaciones y abstracción de storage existentes.
- [x] Provisionar `trivia.zip` y `memory.zip` y asociar sus rutas a los registros del catálogo.
- [x] Provisionar miniaturas válidas y corregir las rutas de los assets seed.
- [x] Hacer idempotente el provisionamiento y conservar el flujo administrativo de publicación en caliente.

**Aceptación:** en una instalación limpia, ambos juegos aparecen con miniatura y se pueden abrir sin pasos manuales ni intervención del panel admin. La publicación posterior de un ZIP desde el panel sigue funcionando sin reiniciar la API.

### Fase 3 — Sesión de partida y puntuación confiable (**P0**, bloqueante)

**Dependencia:** contrato definido en Fase 0; integración en paralelo con el bootstrap.

- [x] Conectar la creación de sesión firmada desde el host antes de iniciar la partida; mantener `match_token` y JWT privados.
- [x] Enviar `match_token`, `client_match_id` y `duration_seconds` en `POST /scores`.
- [x] Validar sujeto, juego, modo, score y duración; enlazar la sesión a la idempotencia de la persistencia.
- [x] Exigir token de partida por defecto en Compose y aceptar partidas invitadas sin persistirlas.
- [x] Aplicar rate limits de servidor y máximos por modo para Trivia y Memory.
- [x] Añadir cobertura unitaria para token ausente/inválido/cruzado, modo no coincidente, score/duración fuera de límite y repetición.

**Aceptación:** un jugador sin sesión válida no puede persistir una puntuación; un envío válido persiste una sola partida y sus recompensas según la política definida; los invitados no persisten; la repetición no duplica recompensas. La documentación no debe presentar este mecanismo como prueba absoluta contra trampas ejecutadas en el cliente.

### Fase 4 — Validación del recorrido completo (**P0**, bloqueante)

**Dependencias:** Fases 1–3.

- [x] Crear `scripts/smoke-test.mjs` para ejecutar un recorrido HTTP reproducible contra una aplicación arrancada.
- [ ] Cubrir registro/login, catálogo, apertura y finalización de Trivia y Memory, resultado persistido, ranking, saldo y compra/inventario.
- [ ] Cubrir el caso de invitado y comprobar que no aparece en rankings ni modifica saldo/progreso persistido.
- [ ] Cubrir un caso de publicación administrativa de bundle o, si automatizar la UI no es estable, una prueba de integración del endpoint y un criterio manual explícito para el panel.
- [ ] Ejecutar pruebas backend con PostgreSQL real además de las unitarias; dejar claro en el resultado cuándo una integración se omitió por falta de base.

**Aceptación:** una sola instrucción documentada ejecuta el smoke test y falla con diagnóstico accionable si un paso del recorrido no funciona.

### Fase 5 — Cerrar brechas de producto y abuso (**P1**, antes de una demo pública)

**Dependencia:** no bloquea la primera ejecución local; priorizar según exposición del MVP.

- [x] Completar los artículos de tienda: añadir assets/renderizado para avatares, o deshabilitar/etiquetar explícitamente marcos y temas no implementados.
- [x] Añadir rate limiting por conexión/sujeto para login/registro, scores, reviews, reports y compras, con pruebas.
- [x] Limitar una reseña por jugador/juego mediante índice único, limpiar duplicados previos y permitir editar la propia reseña en UI.
- [x] Conectar paginación a la bandeja de reportes (el backend ya aceptaba `limit/offset`) y añadir controles en cliente.
- [x] Unificar registro/UI en mínimo de 8 caracteres y alinear validación del backend.
- [x] Acordar que cerrar sesión elimina la sesión del navegador; no se ofrece revocación/refresh token y el JWT vence por expiración.

**Aceptación:** no se muestran como canjeables recompensas sin efecto; los límites y reglas de abuso relevantes están aplicados en servidor y probados; las pantallas reflejan con precisión el comportamiento de API.

### Fase 6 — Documentación, automatización y salida (**P0 para cerrar el MVP**)

**Dependencias:** actualizar contratos después de cerrar las Fases 1–5.

- [x] Sincronizar `README.md`, `server/BACKEND.md`, `client/UI.md` y `games/GAMES.md` con capacidades, arranque y contratos actuales.
- [x] Actualizar checklists y retirar instrucciones obsoletas que describían el frontend/juegos como futuros.
- [x] Añadir workflow CI para Go, typecheck/build frontend, stack limpio y smoke test.
- [ ] Hacer una prueba final desde clon/volúmenes limpios siguiendo únicamente el quickstart y guardar el resultado de cada criterio de aceptación.
- [x] Preservar los cambios locales preexistentes de configuración; no reemplazarlos ni descartarlos.

**Aceptación:** CI pasa; quickstart y pruebas coinciden; todos los criterios del apartado “Resultado esperado” tienen evidencia reproducible.

## Dependencias resumidas

```text
Fase 0 ───────────────> Fase 3 ──┐
Fase 1 ──> Fase 2 ──────────────┼──> Fase 4 ──> Fase 6
             Fase 5 (en paralelo, priorizada por exposición)
```

La Fase 6 debe cerrar después de acordar los contratos de las fases anteriores, para evitar volver a documentar comportamientos provisionales.

## Fuera del bloqueo para una demo local

El análisis también identifica mejoras que conviene registrar, pero que no deberían retrasar el MVP local salvo que cambie el alcance: refresh tokens/revocación completa, optimización del N+1 del perfil y pruebas de carga extensas. Antes de publicar el servicio, se deben reevaluar junto con rate limiting, secretos, monitoreo y política de despliegue.

## Definition of Done

- [ ] Arranque limpio y quickstart reproducibles.
- [ ] Trivia y Memory publicados de forma automática con sus miniaturas.
- [ ] Sesión de partida exigida y puntuaciones/recompensas protegidas contra envío arbitrario simple y repetición.
- [ ] Flujo jugador e invitado validado de extremo a extremo.
- [ ] Compra e inventario verificados.
- [ ] Smoke test y CI ejecutados correctamente.
- [ ] Documentación y checklists actualizados; ningún criterio se marca completo sin evidencia.

## Evidencia pendiente para cerrar

- [ ] Arrancar Docker Desktop y ejecutar `docker compose up --build --wait --wait-timeout 240 -d` desde volúmenes limpios.
- [ ] Ejecutar `npm run smoke` desde `client/web/` contra el stack y comprobar migraciones, bundles, scores, ranking, compra y flujo guest.
- [ ] Validar visualmente desde navegador iniciar y terminar Trivia y Memory, incluyendo cambio de modo, reinicio y error de sesión.
- [ ] Confirmar que la migración `000007` y la carga seed funcionan con PostgreSQL real; luego detener el stack con `docker compose down`.
