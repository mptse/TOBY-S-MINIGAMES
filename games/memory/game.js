import { createSoundEngine } from "./sound.js";

const MODES = {
  easy: { label: "Fácil (4x3)", pairs: 6, timeLimitBonus: 240, multiplier: 0.85 },
  standard: { label: "Estándar (4x4)", pairs: 8, timeLimitBonus: 320, multiplier: 1 },
  hard: { label: "Difícil (5x4)", pairs: 10, timeLimitBonus: 420, multiplier: 1.35 },
};

const SYMBOLS = [
  {
    id: "star",
    label: "Estrella",
    svg: `<svg viewBox="0 0 64 64" fill="none"><path d="M32 6l7.7 15.6 17.3 2.5-12.5 12.2 3 17.2L32 45.4 16.5 53.5l3-17.2L7 24.1l17.3-2.5L32 6z" fill="#fbbf24" stroke="#fde68a" stroke-width="3" stroke-linejoin="round"/></svg>`,
  },
  {
    id: "rocket",
    label: "Cohete",
    svg: `<svg viewBox="0 0 64 64" fill="none"><path d="M32 8c10 8 14 20 12 32l-12 6-12-6c-2-12 2-24 12-32z" fill="#38bdf8" stroke="#bae6fd" stroke-width="3"/><circle cx="32" cy="25" r="5" fill="#0f172a"/><path d="M20 34l-8 8 8 2M44 34l8 8-8 2M28 46l4 10 4-10" fill="#f97316"/></svg>`,
  },
  {
    id: "gem",
    label: "Gema",
    svg: `<svg viewBox="0 0 64 64" fill="none"><polygon points="20,10 44,10 56,24 32,54 8,24" fill="#a855f7" stroke="#e9d5ff" stroke-width="3" stroke-linejoin="round"/><polyline points="8,24 56,24" stroke="#e9d5ff" stroke-width="2"/><polyline points="20,10 26,24 32,54 38,24 44,10" stroke="#e9d5ff" stroke-width="2"/></svg>`,
  },
  {
    id: "trophy",
    label: "Trofeo",
    svg: `<svg viewBox="0 0 64 64" fill="none"><path d="M18 12h28v14c0 9-6 15-14 15s-14-6-14-15V12z" fill="#f59e0b" stroke="#fef3c7" stroke-width="3"/><path d="M18 16h-7c0 8 3 12 7 12M46 16h7c0 8-3 12-7 12" stroke="#fef3c7" stroke-width="3" stroke-linecap="round"/><path d="M32 41v9M22 52h20" stroke="#fef3c7" stroke-width="4" stroke-linecap="round"/></svg>`,
  },
  {
    id: "bolt",
    label: "Rayo",
    svg: `<svg viewBox="0 0 64 64" fill="none"><polygon points="36,6 14,36 30,36 26,58 50,26 34,26" fill="#eab308" stroke="#fef08a" stroke-width="3" stroke-linejoin="round"/></svg>`,
  },
  {
    id: "crown",
    label: "Corona",
    svg: `<svg viewBox="0 0 64 64" fill="none"><path d="M8 46L12 18l12 12 8-16 8 16 12-12 4 28H8z" fill="#f43f5e" stroke="#fecdd3" stroke-width="3" stroke-linejoin="round"/><rect x="10" y="46" width="44" height="6" rx="3" fill="#fda4af"/></svg>`,
  },
  {
    id: "gamepad",
    label: "Control",
    svg: `<svg viewBox="0 0 64 64" fill="none"><rect x="8" y="20" width="48" height="26" rx="13" fill="#10b981" stroke="#a7f3d0" stroke-width="3"/><path d="M22 28v10M17 33h10" stroke="#064e3b" stroke-width="4" stroke-linecap="round"/><circle cx="43" cy="30" r="2.5" fill="#064e3b"/><circle cx="48" cy="35" r="2.5" fill="#064e3b"/></svg>`,
  },
  {
    id: "coin",
    label: "Tobycoin",
    svg: `<svg viewBox="0 0 64 64" fill="none"><circle cx="32" cy="32" r="22" fill="#f59e0b" stroke="#fde68a" stroke-width="3"/><circle cx="32" cy="32" r="15" stroke="#fef3c7" stroke-width="2" stroke-dasharray="4 3"/><path d="M26 24h12M32 24v16" stroke="#fffbeb" stroke-width="4" stroke-linecap="round"/></svg>`,
  },
  {
    id: "heart",
    label: "Corazón",
    svg: `<svg viewBox="0 0 64 64" fill="none"><path d="M32 54S10 40 10 23a12 12 0 0 1 22-6.7A12 12 0 0 1 54 23c0 17-22 31-22 31z" fill="#ec4899" stroke="#fbcfe8" stroke-width="3" stroke-linejoin="round"/></svg>`,
  },
  {
    id: "shield",
    label: "Escudo",
    svg: `<svg viewBox="0 0 64 64" fill="none"><path d="M32 8L12 16v15c0 13 8.5 22.5 20 26 11.5-3.5 20-13 20-26V16L32 8z" fill="#06b6d4" stroke="#cffafe" stroke-width="3" stroke-linejoin="round"/><path d="M24 32l6 6 11-12" stroke="#ecfeff" stroke-width="4" stroke-linecap="round" stroke-linejoin="round"/></svg>`,
  },
];

function shuffle(items) {
  const arr = [...items];
  for (let i = arr.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [arr[i], arr[j]] = [arr[j], arr[i]];
  }
  return arr;
}

function formatTime(seconds) {
  const mins = String(Math.floor(seconds / 60)).padStart(2, "0");
  const secs = String(seconds % 60).padStart(2, "0");
  return `${mins}:${secs}`;
}

export function mount(container, sdk) {
  const sound = createSoundEngine();
  const session = sdk.getSession();
  const cssHref = new URL("./styles.css", import.meta.url).href;
  const initialMode = MODES[session.mode] ? session.mode : "standard";

  container.innerHTML = "";
  const link = document.createElement("link");
  link.rel = "stylesheet";
  link.href = cssHref;

  const shell = document.createElement("div");
  shell.className = "mem-shell";
  shell.innerHTML = `
    <header class="mem-header">
      <div class="mem-title-group">
        <h1>Memory</h1>
        <div class="mem-player">Jugador: <strong data-player="name"></strong></div>
      </div>
      <div class="mem-controls">
        <button type="button" class="mem-btn" data-action="sound" aria-pressed="false">Sonido: ON</button>
        <button type="button" class="mem-btn" data-action="fullscreen">Pantalla completa</button>
        <button type="button" class="mem-btn mem-btn-primary" data-action="restart">Reiniciar</button>
      </div>
    </header>

    <div class="mem-toolbar">
      <div class="mem-modes" role="radiogroup" aria-label="Dificultad">
        <button type="button" class="mem-mode-btn" data-mode="easy">4x3</button>
        <button type="button" class="mem-mode-btn" data-mode="standard">4x4</button>
        <button type="button" class="mem-mode-btn" data-mode="hard">5x4</button>
      </div>
      <span data-session-status role="status"></span>
      <span class="mem-combo-badge" data-hud="combo-badge" hidden></span>
    </div>

    <section class="mem-hud">
      <div class="mem-stat"><span class="mem-stat-label">Puntos</span><span class="mem-stat-value" data-hud="score">0</span></div>
      <div class="mem-stat"><span class="mem-stat-label">Parejas</span><span class="mem-stat-value" data-hud="pairs">0/8</span></div>
      <div class="mem-stat"><span class="mem-stat-label">Movimientos</span><span class="mem-stat-value" data-hud="moves">0</span></div>
      <div class="mem-stat"><span class="mem-stat-label">Tiempo</span><span class="mem-stat-value" data-hud="time">00:00</span></div>
    </section>

    <section class="mem-grid" aria-label="Tablero de memoria"></section>

    <div class="mem-overlay" data-overlay="pause" hidden>
      <div class="mem-modal">
        <h2>Juego en pausa</h2>
        <p>El reloj está detenido. Reanuda desde la plataforma cuando estés listo.</p>
      </div>
    </div>

    <div class="mem-overlay" data-overlay="win" hidden>
      <div class="mem-modal">
        <h2>¡Tablero completado!</h2>
        <div class="mem-summary-grid">
          <div class="mem-summary-item"><span>Puntaje</span><strong data-summary="score">0</strong></div>
          <div class="mem-summary-item"><span>Tiempo</span><strong data-summary="time">00:00</strong></div>
          <div class="mem-summary-item"><span>Combo máx</span><strong data-summary="combo">0</strong></div>
        </div>
        <p data-summary="details"></p>
        <p class="mem-rewards" data-summary="rewards"></p>
        <button type="button" class="mem-btn mem-btn-primary" data-action="restart">Jugar de nuevo</button>
      </div>
    </div>
  `;

  container.append(link, shell);

  const playerNameEl = shell.querySelector('[data-player="name"]');
  playerNameEl.textContent = session.player.displayName;

  const gridEl = shell.querySelector(".mem-grid");
  const scoreEl = shell.querySelector('[data-hud="score"]');
  const pairsEl = shell.querySelector('[data-hud="pairs"]');
  const movesEl = shell.querySelector('[data-hud="moves"]');
  const timeEl = shell.querySelector('[data-hud="time"]');
  const comboBadgeEl = shell.querySelector('[data-hud="combo-badge"]');
  const soundBtn = shell.querySelector('[data-action="sound"]');
  const fullscreenBtn = shell.querySelector('[data-action="fullscreen"]');
  const modeButtons = [...shell.querySelectorAll("[data-mode]")];
  const sessionStatusEl = shell.querySelector("[data-session-status]");
  const pauseOverlay = shell.querySelector('[data-overlay="pause"]');
  const winOverlay = shell.querySelector('[data-overlay="win"]');
  const summaryScoreEl = shell.querySelector('[data-summary="score"]');
  const summaryTimeEl = shell.querySelector('[data-summary="time"]');
  const summaryComboEl = shell.querySelector('[data-summary="combo"]');
  const summaryDetailsEl = shell.querySelector('[data-summary="details"]');
  const summaryRewardsEl = shell.querySelector('[data-summary="rewards"]');

  let selectedMode = initialMode;
  let cards = [];
  let flipped = [];
  let lockBoard = false;
  let started = false;
  let finished = false;
  let paused = false;
  let disposed = false;
  let moves = 0;
  let pairs = 0;
  let combo = 0;
  let maxCombo = 0;
  let score = 0;
  let activeMs = 0;
  let lastTickAt = null;
  let timerId = null;
  let flipBackTimeoutId = null;
  let isFullscreen = false;

  function getTargetPairs() {
    return MODES[selectedMode].pairs;
  }

  function getElapsedSeconds() {
    return Math.floor(activeMs / 1000);
  }

  function clearTimers() {
    if (timerId !== null) {
      clearInterval(timerId);
      timerId = null;
    }
    if (flipBackTimeoutId !== null) {
      clearTimeout(flipBackTimeoutId);
      flipBackTimeoutId = null;
    }
  }

  function updateModeButtons() {
    modeButtons.forEach((btn) => {
      const active = btn.getAttribute("data-mode") === selectedMode;
      btn.classList.toggle("is-active", active);
      btn.setAttribute("aria-checked", String(active));
    });
    gridEl.classList.toggle("is-hard", selectedMode === "hard");
  }

  function updateHUD() {
    scoreEl.textContent = String(score);
    pairsEl.textContent = `${pairs}/${getTargetPairs()}`;
    movesEl.textContent = String(moves);
    timeEl.textContent = formatTime(getElapsedSeconds());
    if (combo >= 2) {
      comboBadgeEl.textContent = `Combo x${combo}`;
      comboBadgeEl.hidden = false;
    } else {
      comboBadgeEl.hidden = true;
    }
  }

  function startTimer() {
    if (timerId !== null) clearInterval(timerId);
    lastTickAt = Date.now();
    timerId = setInterval(() => {
      if (disposed || paused || finished) {
        lastTickAt = Date.now();
        return;
      }
      const now = Date.now();
      if (lastTickAt !== null) {
        activeMs += Math.max(0, now - lastTickAt);
      }
      lastTickAt = now;
      timeEl.textContent = formatTime(getElapsedSeconds());
    }, 500);
  }

  function resetGame() {
    clearTimers();
    sessionStatusEl.textContent = "";
    flipped = [];
    lockBoard = false;
    started = false;
    finished = false;
    moves = 0;
    pairs = 0;
    combo = 0;
    maxCombo = 0;
    score = 0;
    activeMs = 0;
    lastTickAt = null;
    winOverlay.hidden = true;
    updateModeButtons();
    updateHUD();

    const activeSymbols = SYMBOLS.slice(0, getTargetPairs());
    const deck = shuffle([...activeSymbols, ...activeSymbols]);
    gridEl.innerHTML = "";
    cards = deck.map((symbol, index) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "mem-card";
      btn.setAttribute("aria-label", `Carta ${index + 1}, oculta`);
      btn.setAttribute("aria-pressed", "false");
      btn.innerHTML = `
        <div class="mem-card-inner">
          <div class="mem-face mem-back"></div>
          <div class="mem-face mem-front">${symbol.svg}</div>
        </div>
      `;
      const card = { index, id: symbol.id, label: symbol.label, el: btn, matched: false };
      btn.addEventListener("click", () => handleFlip(card));
      gridEl.appendChild(btn);
      return card;
    });
  }

  async function finishGame() {
    if (disposed || finished) return;
    finished = true;
    if (lastTickAt !== null) {
      activeMs += Math.max(0, Date.now() - lastTickAt);
      lastTickAt = null;
    }
    clearTimers();

    const elapsedSeconds = Math.max(1, Math.round(activeMs / 1000));
    const modeCfg = MODES[selectedMode];
    const timeBonus = Math.max(0, Math.round((modeCfg.timeLimitBonus - elapsedSeconds * 3) * modeCfg.multiplier));
    score += timeBonus;
    updateHUD();
    sound.playWin();

    const precisionPct = moves > 0 ? Math.min(100, Math.round((pairs / moves) * 100)) : 100;
    summaryScoreEl.textContent = String(score);
    summaryTimeEl.textContent = formatTime(elapsedSeconds);
    summaryComboEl.textContent = `x${Math.max(1, maxCombo)}`;
    summaryDetailsEl.textContent = `${moves} movimientos · Precisión: ${precisionPct}% · Bonus tiempo: +${timeBonus}`;
    summaryRewardsEl.textContent = "Registrando resultado...";
    winOverlay.hidden = false;

    try {
      const res = await sdk.gameOver({
        score,
        durationSeconds: elapsedSeconds,
        gameMode: selectedMode,
        gameData: { moves, pairs, maxCombo, precisionPct },
      });
      if (disposed) return;
      const xp = res?.xp_earned ?? res?.xpEarned ?? 0;
      const coins = res?.tobycoins_earned ?? res?.tobycoinsEarned ?? 0;
      summaryRewardsEl.textContent = `Recompensas: +${xp} XP · +${coins} Tobycoins`;
    } catch {
      if (!disposed) {
        summaryRewardsEl.textContent = "No se pudo registrar el resultado. Inténtalo más tarde.";
      }
    }
  }

  async function handleFlip(card) {
    if (disposed || paused || finished || lockBoard || card.matched || flipped.includes(card)) return;

    if (!started) {
      lockBoard = true;
      sessionStatusEl.textContent = "Preparando la partida…";
      try {
        await sdk.start(selectedMode);
        started = true;
        sessionStatusEl.textContent = "";
      } catch {
        sessionStatusEl.textContent = "No se pudo iniciar. Revisa tu conexión e inténtalo de nuevo.";
        lockBoard = false;
        return;
      }
      if (disposed) return;
      startTimer();
      lockBoard = false;
    }

    sound.playFlip();
    card.el.classList.add("is-flipped");
    card.el.setAttribute("aria-pressed", "true");
    card.el.setAttribute("aria-label", `Carta ${card.index + 1}: ${card.label}`);
    flipped.push(card);

    if (flipped.length < 2) return;

    moves += 1;
    const [first, second] = flipped;
    if (first.id === second.id) {
      first.matched = true;
      second.matched = true;
      first.el.classList.add("is-matched");
      second.el.classList.add("is-matched");
      first.el.disabled = true;
      second.el.disabled = true;
      first.el.setAttribute("aria-label", `Carta ${first.index + 1}: ${first.label}, emparejada`);
      second.el.setAttribute("aria-label", `Carta ${second.index + 1}: ${second.label}, emparejada`);
      flipped = [];
      pairs += 1;
      combo += 1;
      maxCombo = Math.max(maxCombo, combo);
      const mult = MODES[selectedMode].multiplier;
      score += Math.round((150 + (combo - 1) * 50) * mult);
      sound.playMatch(combo);
      updateHUD();

      if (pairs === getTargetPairs()) {
        finishGame();
      }
      return;
    }

    combo = 0;
    lockBoard = true;
    first.el.classList.add("is-wrong");
    second.el.classList.add("is-wrong");
    updateHUD();
    sound.playError();

    flipBackTimeoutId = setTimeout(() => {
      flipBackTimeoutId = null;
      if (disposed) return;
      first.el.classList.remove("is-flipped", "is-wrong");
      second.el.classList.remove("is-flipped", "is-wrong");
      first.el.setAttribute("aria-pressed", "false");
      second.el.setAttribute("aria-pressed", "false");
      first.el.setAttribute("aria-label", `Carta ${first.index + 1}, oculta`);
      second.el.setAttribute("aria-label", `Carta ${second.index + 1}, oculta`);
      flipped = [];
      lockBoard = false;
    }, 700);
  }

  shell.addEventListener("click", (e) => {
    const modeBtn = e.target.closest("[data-mode]");
    if (modeBtn) {
      const nextMode = modeBtn.getAttribute("data-mode");
      if (MODES[nextMode] && nextMode !== selectedMode) {
        selectedMode = nextMode;
        resetGame();
      }
      return;
    }

    const actionBtn = e.target.closest("[data-action]");
    if (!actionBtn) return;
    const action = actionBtn.getAttribute("data-action");

    if (action === "restart") resetGame();
    if (action === "sound") {
      const muted = !sound.isMuted();
      sound.setMuted(muted);
      soundBtn.textContent = muted ? "Sonido: OFF" : "Sonido: ON";
      soundBtn.setAttribute("aria-pressed", String(muted));
    }
    if (action === "fullscreen") {
      isFullscreen = !isFullscreen;
      sdk.requestFullscreen(isFullscreen);
    }
  });

  const onFullscreenChange = () => {
    isFullscreen = Boolean(document.fullscreenElement);
    fullscreenBtn.textContent = isFullscreen ? "Salir pantalla" : "Pantalla completa";
  };
  document.addEventListener("fullscreenchange", onFullscreenChange);

  const onPause = (detail) => {
    paused = Boolean(detail?.paused);
    pauseOverlay.hidden = !paused;
    if (!paused) {
      lastTickAt = Date.now();
    }
  };
  sdk.on("game_pause", onPause);

  resetGame();

  return () => {
    disposed = true;
    clearTimers();
    sound.close();
    sdk.off("game_pause", onPause);
    document.removeEventListener("fullscreenchange", onFullscreenChange);
  };
}
