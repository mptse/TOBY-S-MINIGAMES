import { scoresApi } from "../api";
import type { SessionIdentity } from "../session";
import { isPlayer } from "../session";

interface HostGameModule {
  mount(container: HTMLElement, sdk: PlatformSDK): (() => void) | void;
}

interface PlatformSession {
  gameSlug: string;
  sessionId: string;
  mode: string;
  player: {
    displayName: string;
    avatarPath: string;
    isGuest: boolean;
  };
}

interface MatchSession {
  session_id: string;
  match_token: string;
  game_slug: string;
  game_mode: string;
}

interface PlatformScore {
  score: number;
  durationSeconds: number;
  gameMode: string;
  gameData?: Record<string, unknown>;
}

type PlatformEventName = "platform_init" | "platform_score_result" | "game_pause";

interface PlatformSDK {
  getSession(): PlatformSession;
  start(gameMode?: string): Promise<void>;
  gameOver(payload: PlatformScore): Promise<Record<string, unknown>>;
  requestFullscreen(enter?: boolean): Promise<void> | void;
  on(eventName: PlatformEventName, handler: (detail: unknown) => void): void;
  off(eventName: PlatformEventName, handler: (detail: unknown) => void): void;
}

let activeCleanup: (() => void) | null = null;

function createHostSDK(
  session: PlatformSession,
  shell: HTMLElement,
  status: HTMLElement,
  gameSlug: string,
  matchSession: MatchSession
): PlatformSDK {
  const bus = new EventTarget();
  const listeners = new Map<(detail: unknown) => void, EventListener>();
  let started = false;
  let submitting = false;
  let sessionConsumed = false;
  let activeMatchSession = matchSession;
  let pendingStart: Promise<void> | null = null;

  const emit = (eventName: string, detail: unknown) => {
    bus.dispatchEvent(new CustomEvent(eventName, { detail: Object.freeze(detail ?? {}) }));
  };

  const frozenSession = Object.freeze({
    ...session,
    player: Object.freeze({ ...session.player }),
  });

  return Object.freeze({
    getSession() {
      return frozenSession;
    },
    start(gameMode = session.mode) {
      if (pendingStart) return pendingStart;
      const requestedMode = gameMode.trim() || session.mode;
      const needsNewSession = sessionConsumed || requestedMode !== activeMatchSession.game_mode;
      sessionConsumed = true;
      status.textContent = "Preparando partida…";
      pendingStart = (needsNewSession
        ? scoresApi.startSession({ game_slug: gameSlug, game_mode: requestedMode })
        : Promise.resolve(activeMatchSession)
      ).then((nextSession) => {
        activeMatchSession = nextSession;
        started = true;
        status.textContent = `Partida iniciada · ${requestedMode}`;
      }).catch((error: unknown) => {
        started = false;
        status.textContent = "No se pudo preparar la sesión de partida.";
        throw error;
      }).finally(() => {
        pendingStart = null;
      });
      return pendingStart;
    },
    async gameOver(payload: PlatformScore) {
      if (submitting) throw new Error("El resultado ya se está enviando.");
      if (pendingStart) await pendingStart;
      if (!started) throw new Error("Inicia la partida antes de enviar el resultado.");
      if (!payload || typeof payload.score !== "number" || !Number.isFinite(payload.score)) {
        throw new TypeError("El puntaje debe ser numérico.");
      }
      if (typeof payload.durationSeconds !== "number" || !Number.isFinite(payload.durationSeconds) || payload.durationSeconds < 0) {
        throw new TypeError("La duración de la partida no es válida.");
      }

      submitting = true;
      status.textContent = "Registrando resultado…";
      try {
        const result = await scoresApi.record({
          game_slug: gameSlug,
          game_mode: activeMatchSession.game_mode,
          score: Math.trunc(payload.score),
          duration_seconds: payload.durationSeconds,
          game_data: payload.gameData,
          match_token: activeMatchSession.match_token,
          client_match_id: activeMatchSession.session_id,
        });
        const normalized = {
          accepted: true,
          persisted: result.persisted,
          xpEarned: result.xp_earned,
          tobycoinsEarned: result.tobycoins_earned,
          xp_earned: result.xp_earned,
          tobycoins_earned: result.tobycoins_earned,
        };
        status.textContent = !result.persisted
          ? "Partida completada · Invitado"
          : `Resultado registrado · +${result.xp_earned} EXP · +${result.tobycoins_earned} TobyCoins`;
        started = false;
        emit("platform_score_result", normalized);
        return Object.freeze(normalized);
      } catch (error) {
        status.textContent = "No se pudo registrar el resultado. La partida terminó.";
        throw error;
      } finally {
        submitting = false;
      }
    },
    requestFullscreen(enter = true) {
      if (enter) {
        if (shell.requestFullscreen) return shell.requestFullscreen();
      } else if (document.fullscreenElement && document.exitFullscreen) {
        return document.exitFullscreen();
      }
      return undefined;
    },
    on(eventName: PlatformEventName, handler: (detail: unknown) => void) {
      const wrapped = (event: Event) => handler((event as CustomEvent).detail);
      listeners.set(handler, wrapped);
      bus.addEventListener(eventName, wrapped);
    },
    off(eventName: PlatformEventName, handler: (detail: unknown) => void) {
      const wrapped = listeners.get(handler);
      if (!wrapped) return;
      bus.removeEventListener(eventName, wrapped);
      listeners.delete(handler);
    },
  });
}

export function closeGameHost(): void {
  activeCleanup?.();
  activeCleanup = null;
  const shell = document.querySelector<HTMLElement>("#game-host");
  if (shell) {
    shell.hidden = true;
    shell.querySelectorAll<HTMLElement>(".closed-game-host").forEach((host) => host.remove());
  }
  if (document.fullscreenElement && document.exitFullscreen) {
    void document.exitFullscreen();
  }
}

export async function launchGameHost(options: {
  bundleUrl: string;
  gameSlug: string;
  identity: SessionIdentity | null;
}): Promise<void> {
  const shell = document.querySelector<HTMLElement>("#game-host");
  const status = document.querySelector<HTMLElement>("#game-host-status");
  if (!shell || !status) throw new Error("No se encontró el contenedor del minijuego.");
  if (!options.identity) throw new Error("Inicia sesión o explora como invitado para jugar.");

  closeGameHost();
  shell.hidden = false;
  status.textContent = "Cargando minijuego…";

  let indexUrl: URL;
  try {
    indexUrl = new URL(options.bundleUrl);
  } catch {
    throw new Error("La ubicación del minijuego no es válida.");
  }

  const gameModuleUrl = new URL("game.js", indexUrl);
  const identity = options.identity;
  try {
    const matchSession = await scoresApi.startSession({
      game_slug: options.gameSlug,
      game_mode: "standard",
    });
    const session: PlatformSession = {
      gameSlug: options.gameSlug,
      sessionId: matchSession.session_id,
      mode: matchSession.game_mode,
      player: isPlayer(identity)
        ? {
            displayName: identity.display_name,
            avatarPath: identity.avatar_path,
            isGuest: false,
          }
        : {
            displayName: identity.display_name,
            avatarPath: "default_avatar.png",
            isGuest: true,
          },
    };

    const shadowHost = document.createElement("div");
    shadowHost.className = "closed-game-host";
    shell.append(shadowHost);
    const shadowRoot = shadowHost.attachShadow({ mode: "closed" });
    const gameContainer = document.createElement("div");
    shadowRoot.append(gameContainer);

    const gameModule = await import(/* @vite-ignore */ `${gameModuleUrl.href}?v=${Date.now()}`) as HostGameModule;
    if (typeof gameModule.mount !== "function") throw new Error("El paquete no expone una función mount.");
    const sdk = createHostSDK(session, shell, status, options.gameSlug, matchSession);
    activeCleanup = gameModule.mount(gameContainer, sdk) ?? null;
    status.textContent = "Juego listo";
  } catch (error) {
    closeGameHost();
    throw error;
  }
}
