import { scoresApi } from "../api";
import { API_ORIGIN } from "../config";
import type { SessionIdentity } from "../session";
import { isPlayer } from "../session";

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

interface PlatformSDK {
  getSession(): PlatformSession;
  start(gameMode?: string): Promise<void>;
  gameOver(payload: PlatformScore): Promise<Record<string, unknown>>;
  requestFullscreen(enter?: boolean): Promise<void> | void;
}

const GAME_BRIDGE_CHANNEL = "tobys-game-sdk-v1";
let activeCleanup: (() => void) | null = null;

function createHostSDK(
  session: PlatformSession,
  shell: HTMLElement,
  status: HTMLElement,
  gameSlug: string,
  matchSession: MatchSession
): PlatformSDK {
  let started = false;
  let submitting = false;
  let sessionConsumed = false;
  let activeMatchSession = matchSession;
  let pendingStart: Promise<void> | null = null;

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
  });
}

function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === "object" && value !== null && !Array.isArray(value);
}

function platformScore(value: Record<string, unknown>, fallbackMode: string): PlatformScore {
  const gameData = value.gameData;
  if (
    typeof value.score !== "number" ||
    !Number.isFinite(value.score) ||
    typeof value.durationSeconds !== "number" ||
    !Number.isFinite(value.durationSeconds) ||
    value.durationSeconds < 0 ||
    (gameData !== undefined && !isRecord(gameData))
  ) {
    throw new Error("El resultado enviado por el minijuego no es válido.");
  }
  if (typeof value.gameMode === "string" && value.gameMode.length > 100) {
    throw new Error("El modo de juego excede el límite permitido.");
  }

  const serialized = JSON.stringify(value);
  if (typeof serialized !== "string") {
    throw new Error("Los datos del resultado no se pudieron validar.");
  }
  if (new TextEncoder().encode(serialized).length > 16 * 1024) {
    throw new Error("Los datos del resultado exceden el límite permitido.");
  }

  return {
    score: value.score,
    durationSeconds: value.durationSeconds,
    gameMode: typeof value.gameMode === "string" ? value.gameMode : fallbackMode,
    gameData: gameData === undefined ? undefined : gameData,
  };
}

function escapeAttribute(value: string): string {
  return value.replace(/[&<>"']/g, (character) => {
    const entities: Record<string, string> = {
      "&": "&amp;",
      "<": "&lt;",
      ">": "&gt;",
      "\"": "&quot;",
      "'": "&#39;",
    };
    return entities[character] ?? character;
  });
}

function sandboxDocument(gameBaseUrl: string, channelId: string): string {
  const appOrigin = window.location.origin;
  const apiOrigin = new URL(API_ORIGIN).origin;
  const policy = [
    "default-src 'none'",
    `script-src ${appOrigin} ${apiOrigin}`,
    `style-src ${apiOrigin} 'unsafe-inline'`,
    `img-src ${apiOrigin} data: blob:`,
    `media-src ${apiOrigin} data: blob:`,
    `font-src ${apiOrigin} data:`,
    `connect-src ${apiOrigin}`,
    "object-src 'none'",
    `base-uri ${apiOrigin}`,
    "form-action 'none'",
  ].join("; ");

  return `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width, initial-scale=1">
  <meta http-equiv="Content-Security-Policy" content="${escapeAttribute(policy)}">
  <meta name="referrer" content="no-referrer">
  <style>html,body{margin:0;min-height:100%;}body{min-height:100vh;display:flex;justify-content:center;align-items:center;padding:16px;box-sizing:border-box;}</style>
</head>
<body>
  <script src="${escapeAttribute(`${appOrigin}/game-frame.js`)}" data-game-base="${escapeAttribute(gameBaseUrl)}" data-channel="${escapeAttribute(channelId)}" data-parent-origin="${escapeAttribute(appOrigin)}"></script>
</body>
</html>`;
}

function createChannelId(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  return Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
}

function mountSandboxedGame(
  shell: HTMLElement,
  status: HTMLElement,
  gameUrl: URL,
  session: PlatformSession,
  sdk: PlatformSDK
): Promise<void> {
  const host = document.createElement("div");
  host.className = "closed-game-host";
  const frame = document.createElement("iframe");
  frame.className = "game-sandbox-frame";
  frame.title = `${session.gameSlug} minigame`;
  frame.setAttribute("sandbox", "allow-scripts");
  frame.referrerPolicy = "no-referrer";
  host.append(frame);
  shell.append(host);

  const channelId = createChannelId();
  let resolveReady: (() => void) | null = null;
  let rejectReady: ((error: Error) => void) | null = null;
  let isMounted = false;
  let initSent = false;
  let settled = false;
  const ready = new Promise<void>((resolve, reject) => {
    resolveReady = resolve;
    rejectReady = reject;
  });
  const timeoutId = window.setTimeout(() => {
    rejectReady?.(new Error("El minijuego no respondió a tiempo."));
  }, 20_000);
  const send = (message: Record<string, unknown>) => {
    frame.contentWindow?.postMessage({ ...message, channelId }, "*");
  };

  const sendResponse = (id: number, ok: boolean, result?: unknown, message?: string) => {
    send({ type: "response", id, ok, result, message });
  };

  const handleRequest = async (message: Record<string, unknown>) => {
    const id = message.id;
    if (typeof id !== "number" || !Number.isSafeInteger(id) || id < 1 || typeof message.method !== "string") return;
    const requestId = id;
    const payload = isRecord(message.payload) ? message.payload : {};

    try {
      let result: unknown;
      switch (message.method) {
        case "start": {
          const mode = payload.gameMode === undefined ? session.mode : payload.gameMode;
          if (typeof mode !== "string" || mode.length > 100) throw new Error("El modo de juego no es válido.");
          await sdk.start(mode);
          break;
        }
        case "gameOver": {
          result = await sdk.gameOver(platformScore(payload, session.mode));
          break;
        }
        case "requestFullscreen":
          result = await sdk.requestFullscreen(payload.enter !== false);
          break;
        default:
          throw new Error("El minijuego solicitó una acción no permitida.");
      }
      sendResponse(requestId, true, result);
    } catch (error) {
      sendResponse(requestId, false, undefined, error instanceof Error ? error.message : "La plataforma no pudo completar la acción.");
    }
  };

  const onMessage = (event: MessageEvent<unknown>) => {
    if (event.source !== frame.contentWindow || event.origin !== "null" || !isRecord(event.data)) return;
    const message = event.data;
    if (message.channelId !== channelId) return;

    if (message.type === "ready" && !initSent) {
      initSent = true;
      send({ type: "init", session });
    } else if (message.type === "mounted") {
      isMounted = true;
      status.textContent = "Juego listo";
      if (!settled) {
        settled = true;
        window.clearTimeout(timeoutId);
        resolveReady?.();
      }
    } else if (message.type === "failed") {
      const messageText = typeof message.message === "string" ? message.message.slice(0, 200) : "No se pudo cargar el minijuego.";
      if (!settled) {
        settled = true;
        window.clearTimeout(timeoutId);
        rejectReady?.(new Error(messageText));
      }
    } else if (message.type === "request") {
      void handleRequest(message);
    }
  };

  const onVisibilityChange = () => {
    if (isMounted) send({ type: "event", eventName: "game_pause", detail: { paused: document.hidden } });
  };

  const cleanup = () => {
    window.clearTimeout(timeoutId);
    window.removeEventListener("message", onMessage);
    document.removeEventListener("visibilitychange", onVisibilityChange);
    send({ type: "dispose" });
    if (!settled) {
      settled = true;
      rejectReady?.(new Error("Se cerró el minijuego antes de iniciar."));
    }
  };

  activeCleanup = cleanup;
  window.addEventListener("message", onMessage);
  document.addEventListener("visibilitychange", onVisibilityChange);
  frame.srcdoc = sandboxDocument(new URL("./", gameUrl).href, channelId);
  return ready;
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
  const apiOrigin = new URL(API_ORIGIN).origin;
  if (
    indexUrl.origin !== apiOrigin ||
    !/^[a-z0-9]+(?:-[a-z0-9]+)*$/.test(options.gameSlug) ||
    !indexUrl.pathname.startsWith(`/game-bundles/games/${options.gameSlug}/v-`) ||
    !indexUrl.pathname.endsWith("/index.html")
  ) {
    throw new Error("El paquete debe cargarse desde el almacenamiento seguro de la plataforma.");
  }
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

    const sdk = createHostSDK(session, shell, status, options.gameSlug, matchSession);
    await mountSandboxedGame(shell, status, indexUrl, session, sdk);
  } catch (error) {
    closeGameHost();
    throw error;
  }
}
