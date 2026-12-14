# Tobi's Minigames - Especificaciones de Minijuegos

Documento técnico que detalla el desarrollo, estándares e integración de los minijuegos web independientes de **TOBY'S MINI GAMES** dentro del directorio `games/`.

---

## 1. Contexto del Área `games/`

El directorio `games/` contiene las aplicaciones web interactivas jugables que se ejecutan directamente en el navegador del usuario.

> [!IMPORTANT]
> **Distinción fundamental de responsabilidades:**
> - `games/` alberga las **aplicaciones cliente jugables** (código frontend del juego, renderizado, canvas, bucles de juego).
> - `server/internal/modules/games/` administra los **metadatos en backend** (catálogo, registro de juegos en base de datos, umbrales y reglas de puntuación).
> - No se debe mezclar el código del backend con el de los minijuegos.

---

## 2. Tecnologías Previstas

Cada minijuego se ejecuta en el entorno del navegador y puede utilizar:

| Tecnología | Uso / Ámbito |
| :--- | :--- |
| **HTML5 Canvas / DOM** | Contenedor principal de renderizado y estructura del juego. |
| **CSS3** | Estilos visuales del juego, diseño responsive y adaptabilidad de pantalla. |
| **JavaScript / TypeScript** | Lógica de estados, reglas del juego, bucle principal y cálculo de puntuación. |
| **Phaser 3** | Motor 2D permitido **únicamente cuando las características del juego lo justifiquen** (físicas complejas, colisiones avanzadas o manejo intensivo de sprites). Para juegos sencillos (como trivia, tarjetas o memoria), priorizar soluciones ligeras en Canvas/DOM. |

---

## 3. Estructura del Directorio `games/`

Cada minijuego es un proyecto independiente con su propia organización interna:

```text
games/
├── GAMES.md         # Este documento de especificaciones
├── trivia/          # Minijuego de preguntas y respuestas
│   └── ...
├── memory/          # Minijuego de emparejamiento de cartas / memoria
│   └── ...
└── ...              # Futuros minijuegos independientes
```

---

## 4. Principios de Diseño para los Minijuegos

1. **Aislamiento Total:** Cada minijuego debe poder ejecutarse y probarse de forma local y autónoma en el navegador.
2. **Cero Lógica de Backend:** Los minijuegos no contienen lógica de base de datos ni credenciales secretas del servidor.
3. **Ligereza y Rendimiento:** Optimizar assets gráficos y de audio para garantizar carga inmediata sin descargas pesadas.
4. **Diseño Responsive:** Los juegos deben adaptarse correctamente a diferentes resoluciones de pantalla y dispositivos.

---

## 5. Integración con la Plataforma: `PlatformSDK`

El contrato **`PlatformSDK`** (`games/platform-sdk.js`) estandariza la comunicación entre el contenedor de la plataforma (Host) y cada minijuego **sin usar `window.postMessage`** ni exponer eventos globales en `window`:

1. **Aislamiento DOM y de Credenciales:**
   - El Host monta el minijuego como módulo ES (`mount(container, sdk)`) dentro de un **Shadow DOM (`mode: "closed"`)**.
   - El Host crea una instancia sellada (`Object.freeze`) mediante `createHostSDK(...)` donde el JWT y el cliente HTTP permanecen encerrados en *closures* privados. El minijuego nunca recibe tokens ni acceso a `sessionStorage`.
2. **Métodos disponibles en `sdk`:**
   - `sdk.getSession()` (`platform_init`): retorna una copia congelada `{ gameSlug, sessionId, mode, player: { displayName, avatarPath, isGuest } }`. `sessionId` identifica la sesión firmada creada por el Host; el JWT y `match_token` no se entregan al minijuego.
   - `sdk.start(gameMode)` (`game_start`): notifica al Host el inicio real de la partida.
   - `sdk.gameOver({ score, durationSeconds, gameMode, gameData })` (`game_over`): envía el resultado al Host; este ejecuta `POST /api/v1/scores` con su JWT y `match_token` privados y resuelve la `Promise` con `{ accepted, xpEarned, tobycoinsEarned }`.
   - `sdk.requestFullscreen(enter)` (`fullscreen_request`): solicita al Host entrar o salir de pantalla completa.
   - `sdk.on(event, handler)` / `sdk.off(event, handler)`: suscripción a eventos internos del canal privado (`platform_init`, `platform_score_result`, `game_pause`).

### Flujo de Comunicación Encapsulado

```mermaid
sequenceDiagram
    autonumber
    actor Jugador
    participant Host as Plataforma Host (Closure JWT)
    participant SDK as PlatformSDK (Object.freeze + EventTarget)
    participant Minijuego as Minijuego (Shadow DOM closed)
    participant Backend as Backend API (server/)

    Host->>Minijuego: mount(shadowContainer, sdk)
    Minijuego->>SDK: getSession() [platform_init]
    Jugador->>Minijuego: Inicia partida
    Minijuego->>SDK: start(gameMode) [game_start]
    Jugador->>Minijuego: Game Over
    Minijuego->>SDK: gameOver({ score, durationSeconds, gameData })
    SDK->>Backend: POST /api/v1/scores (JWT privado del Host)
    Backend-->>SDK: 201 Created (xp_earned, tobycoins_earned)
    SDK-->>Minijuego: Promise<{ accepted, xpEarned, tobycoinsEarned }>
```

---

## 6. Reglas de Desarrollo para Minijuegos

1. **Minijuegos actuales:** Trivia y Memory implementan el contrato del `PlatformSDK`; los nuevos juegos deben documentar sus modos y límites de score y añadir cobertura del contrato antes de publicarse.
2. **Consultar siempre `games/GAMES.md`:** Toda adición o modificación en este directorio debe alinearse con las especificaciones aquí establecidas.
