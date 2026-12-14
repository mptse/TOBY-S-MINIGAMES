(() => {
  const script = document.currentScript;
  if (!(script instanceof HTMLScriptElement)) throw new Error("Missing game frame bootstrap configuration.");

  const gameBase = script.dataset.gameBase;
  const channelId = script.dataset.channel;
  const parentOrigin = script.dataset.parentOrigin;
  const parentWindow = window.parent;
  const allowedEvents = new Set(["platform_init", "platform_score_result", "game_pause"]);
  const listeners = new Map();
  const pendingRequests = new Map();
  let requestId = 0;
  let disposed = false;
  let initialized = false;
  let cleanup;

  function send(message) {
    parentWindow.postMessage({ ...message, channelId }, parentOrigin);
  }

  function freezeSession(value) {
    const player = value?.player ?? {};
    return Object.freeze({
      gameSlug: String(value?.gameSlug ?? ""),
      sessionId: String(value?.sessionId ?? ""),
      mode: String(value?.mode ?? "standard"),
      player: Object.freeze({
        displayName: String(player.displayName ?? "Invitado"),
        avatarPath: String(player.avatarPath ?? "default_avatar.png"),
        isGuest: Boolean(player.isGuest),
      }),
    });
  }

  function emit(eventName, detail) {
    if (!allowedEvents.has(eventName)) return;
    for (const handler of listeners.get(eventName) ?? []) handler(detail);
  }

  function request(method, payload = {}) {
    if (disposed) return Promise.reject(new Error("El juego ya se cerró."));
    const id = ++requestId;
    return new Promise((resolve, reject) => {
      pendingRequests.set(id, { resolve, reject });
      send({ type: "request", id, method, payload });
    });
  }

  function createSDK(session) {
    return Object.freeze({
      getSession() {
        return session;
      },
      start(gameMode = session.mode) {
        return request("start", { gameMode });
      },
      async gameOver(payload) {
        const result = await request("gameOver", payload);
        emit("platform_score_result", result);
        return result;
      },
      requestFullscreen(enter = true) {
        return request("requestFullscreen", { enter });
      },
      on(eventName, handler) {
        if (!allowedEvents.has(eventName) || typeof handler !== "function") return;
        const eventListeners = listeners.get(eventName) ?? new Set();
        eventListeners.add(handler);
        listeners.set(eventName, eventListeners);
      },
      off(eventName, handler) {
        listeners.get(eventName)?.delete(handler);
      },
    });
  }

  async function mountGame(sessionData) {
    try {
      const session = freezeSession(sessionData);
      const gameModuleUrl = new URL("game.js", gameBase);
      const gameModule = await import(gameModuleUrl.href);
      if (typeof gameModule.mount !== "function") {
        throw new Error("El paquete no expone una función mount.");
      }

      const container = document.createElement("div");
      document.body.append(container);
      cleanup = await gameModule.mount(container, createSDK(session));
      window.setTimeout(() => emit("platform_init", session), 0);
      send({ type: "mounted" });
    } catch (error) {
      send({
        type: "failed",
        message: error instanceof Error ? error.message.slice(0, 200) : "No se pudo iniciar el minijuego.",
      });
    }
  }

  function onMessage(event) {
    if (event.source !== parentWindow || event.origin !== parentOrigin) return;
    const message = event.data;
    if (!message || typeof message !== "object" || message.channelId !== channelId) return;

    if (message.type === "init" && message.session && !initialized) {
      initialized = true;
      void mountGame(message.session);
    } else if (message.type === "response" && Number.isSafeInteger(message.id)) {
      const pending = pendingRequests.get(message.id);
      if (!pending) return;
      pendingRequests.delete(message.id);
      if (message.ok) pending.resolve(message.result);
      else pending.reject(new Error(String(message.message ?? "La plataforma no pudo completar la acción.")));
    } else if (message.type === "event" && allowedEvents.has(message.eventName)) {
      emit(message.eventName, message.detail);
    } else if (message.type === "dispose") {
      disposed = true;
      if (typeof cleanup === "function") cleanup();
      for (const pending of pendingRequests.values()) pending.reject(new Error("El juego ya se cerró."));
      pendingRequests.clear();
      window.removeEventListener("message", onMessage);
    }
  }

  if (!gameBase || !channelId || !parentOrigin) {
    throw new Error("Invalid game frame bootstrap configuration.");
  }
  window.addEventListener("message", onMessage);
  send({ type: "ready" });
})();
