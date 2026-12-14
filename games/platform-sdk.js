/**
 * PlatformSDK — Puente encapsulado sin window.postMessage entre el Host y cada minijuego.
 * El JWT y las llamadas HTTP permanecen privados en los closures del Host.
 */

const ALLOWED_EVENTS = new Set([
  "platform_init",
  "platform_score_result",
  "game_pause",
]);

function freezeSession(session) {
  const player = session?.player ?? {};
  return Object.freeze({
    gameSlug: String(session?.gameSlug ?? ""),
    sessionId: String(session?.sessionId ?? ""),
    mode: String(session?.mode ?? "standard"),
    player: Object.freeze({
      displayName: String(player.displayName ?? "Invitado"),
      avatarPath: String(player.avatarPath ?? "default_avatar.png"),
      isGuest: Boolean(player.isGuest),
    }),
  });
}

/**
 * Crea una instancia sellada de PlatformSDK para entregar a `mount(container, sdk)`.
 * @param {object} options
 * @param {object} options.session - Datos públicos de sesión (sin JWT).
 * @param {(gameMode: string) => Promise<void>|void} [options.onStart]
 * @param {(result: { score: number, durationSeconds: number, gameMode: string, gameData?: object }) => Promise<object>} options.onGameOver
 * @param {(enter: boolean) => Promise<void>|void} [options.onFullscreen]
 */
export function createHostSDK({ session, onStart, onGameOver, onFullscreen }) {
  if (typeof onGameOver !== "function") {
    throw new TypeError("PlatformSDK: onGameOver handler is required");
  }

  const bus = new EventTarget();
  const frozenSession = freezeSession(session);
  const listeners = new Map();
  let started = false;
  let submitting = false;

  function emitInternal(eventName, detail) {
    if (!ALLOWED_EVENTS.has(eventName)) return;
    bus.dispatchEvent(new CustomEvent(eventName, { detail: Object.freeze(detail ?? {}) }));
  }

  const sdk = Object.freeze({
    getSession() {
      return frozenSession;
    },

    async start(gameMode = frozenSession.mode) {
      if (typeof onStart === "function") {
        await onStart(String(gameMode || "standard"));
      }
      started = true;
    },

    async gameOver(payload) {
      if (submitting) {
        throw new Error("PlatformSDK: score submission already in progress");
      }
      if (!payload || typeof payload.score !== "number" || !Number.isFinite(payload.score)) {
        throw new TypeError("PlatformSDK: valid numeric score is required");
      }

      const normalized = {
        score: Math.trunc(payload.score),
        durationSeconds: Math.max(0, Number(payload.durationSeconds ?? 0)),
        gameMode: String(payload.gameMode || frozenSession.mode || "standard"),
        gameData: payload.gameData && typeof payload.gameData === "object" ? payload.gameData : {},
        started,
      };

      submitting = true;
      try {
        const result = await onGameOver(normalized);
        emitInternal("platform_score_result", result);
        return Object.freeze({ ...result });
      } finally {
        submitting = false;
      }
    },

    requestFullscreen(enter = true) {
      if (typeof onFullscreen === "function") {
        return onFullscreen(Boolean(enter));
      }
      return undefined;
    },

    on(eventName, handler) {
      if (!ALLOWED_EVENTS.has(eventName) || typeof handler !== "function") return;
      const wrapped = (ev) => handler(ev.detail);
      listeners.set(handler, wrapped);
      bus.addEventListener(eventName, wrapped);
    },

    off(eventName, handler) {
      const wrapped = listeners.get(handler);
      if (!wrapped) return;
      bus.removeEventListener(eventName, wrapped);
      listeners.delete(handler);
    },
  });

  const controller = Object.freeze({
    emitPause(paused = true) {
      emitInternal("game_pause", { paused: Boolean(paused) });
    },
    emitInit() {
      emitInternal("platform_init", frozenSession);
    },
  });

  return { sdk, controller };
}
