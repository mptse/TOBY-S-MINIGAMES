import { createSoundEngine } from "./sound.js";

const QUESTIONS_PER_ROUND = 8;
const MODES = {
  standard: { label: "Estándar", seconds: 15, multiplier: 1 },
  blitz: { label: "Contrarreloj", seconds: 8, multiplier: 1.5 },
};

const FALLBACK_QUESTIONS = [
  {
    category: "Videojuegos",
    question: "¿Cuál es el nombre del hermano menor de Mario en la saga Super Mario?",
    options: ["Toad", "Luigi", "Wario", "Yoshi"],
    answerIndex: 1,
    fact: "Luigi debutó en el arcade Mario Bros. de 1983.",
  },
  {
    category: "Ciencia",
    question: "¿Cuál es el planeta más grande del sistema solar?",
    options: ["Saturno", "Neptuno", "Júpiter", "Urano"],
    answerIndex: 2,
    fact: "Júpiter tiene un diámetro más de 11 veces mayor que el de la Tierra.",
  },
  {
    category: "Tecnología",
    question: "¿Qué significan las siglas HTTP en la web?",
    options: [
      "HyperText Transfer Protocol",
      "High Transmission Text Process",
      "Hyperlink Terminal Transport Path",
      "Host Transfer Tracking Protocol",
    ],
    answerIndex: 0,
    fact: "HTTP es el protocolo base de comunicación de la World Wide Web.",
  },
  {
    category: "Cultura General",
    question: "¿En qué continente se encuentra el desierto del Sahara?",
    options: ["Asia", "América", "África", "Oceanía"],
    answerIndex: 2,
    fact: "Es el desierto cálido más grande del mundo.",
  },
  {
    category: "Videojuegos",
    question: "¿Qué bloque es indispensable recolectar primero al iniciar una partida clásica de Minecraft?",
    options: ["Obsidiana", "Madera", "Diamante", "Redstone"],
    answerIndex: 1,
    fact: "Con madera fabricas la mesa de crafteo y las primeras herramientas.",
  },
  {
    category: "Ciencia",
    question: "¿Cuál es el símbolo químico del oro en la tabla periódica?",
    options: ["Ag", "Or", "Au", "Fe"],
    answerIndex: 2,
    fact: "Proviene del latín 'aurum'.",
  },
  {
    category: "Tecnología",
    question: "¿Cuántos bits conforman un byte?",
    options: ["4", "8", "16", "32"],
    answerIndex: 1,
    fact: "Un byte equivale a 8 bits, permitiendo representar 256 valores distintos.",
  },
  {
    category: "Cultura General",
    question: "¿Cuál es el océano más extenso de la Tierra?",
    options: ["Atlántico", "Índico", "Pacífico", "Ártico"],
    answerIndex: 2,
    fact: "El océano Pacífico cubre aproximadamente un tercio de la superficie terrestre.",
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

async function loadQuestionBank() {
  try {
    const url = new URL("./questions.json", import.meta.url).href;
    const res = await fetch(url);
    if (!res.ok) throw new Error("Failed loading questions.json");
    const data = await res.json();
    if (Array.isArray(data) && data.length > 0) return data;
  } catch {
    // Fallback para entornos sin fetch local
  }
  return FALLBACK_QUESTIONS;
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
  shell.className = "trv-shell";
  shell.innerHTML = `
    <header class="trv-header">
      <div class="trv-title-group">
        <h1>Trivia</h1>
        <div class="trv-player">Jugador: <strong data-player="name"></strong></div>
      </div>
      <div class="trv-controls">
        <button type="button" class="trv-btn" data-action="sound" aria-pressed="false">Sonido: ON</button>
        <button type="button" class="trv-btn" data-action="fullscreen">Pantalla completa</button>
        <button type="button" class="trv-btn trv-btn-primary" data-action="restart">Reiniciar</button>
      </div>
    </header>

    <section class="trv-hud">
      <div class="trv-stat"><span class="trv-stat-label">Progreso</span><span class="trv-stat-value" data-hud="progress">0/0</span></div>
      <div class="trv-stat"><span class="trv-stat-label">Puntos</span><span class="trv-stat-value" data-hud="score">0</span></div>
      <div class="trv-stat"><span class="trv-stat-label">Racha</span><span class="trv-stat-value" data-hud="streak">0</span></div>
    </section>

    <div class="trv-timer-row">
      <div class="trv-timer-track"><div class="trv-timer-fill" data-hud="timer-bar"></div></div>
      <span class="trv-timer-text" data-hud="timer-text">15s</span>
    </div>

    <article class="trv-card">
      <div class="trv-card-top">
        <span class="trv-category" data-q="category">Listo</span>
        <span class="trv-streak-badge" data-hud="streak-badge" hidden></span>
      </div>
      <h2 class="trv-question" data-q="text">Cargando banco de preguntas...</h2>
      <div class="trv-options" data-q="options"></div>
      <div class="trv-feedback-row">
        <div class="trv-feedback" data-q="feedback" aria-live="polite"></div>
        <button type="button" class="trv-btn trv-btn-primary trv-btn-sm trv-next-btn" data-action="next" hidden>Siguiente →</button>
      </div>
    </article>

    <div class="trv-overlay" data-overlay="start">
      <div class="trv-modal">
        <h2>¡Trivia de Toby!</h2>
        <p>Responde ${QUESTIONS_PER_ROUND} preguntas lo más rápido posible. Mantén tu racha para multiplicar puntos.</p>
        <div class="trv-mode-list" role="radiogroup" aria-label="Modo de juego">
          <button type="button" class="trv-mode-btn" data-mode="standard">
            <strong>Estándar</strong>
            <span>15s por pregunta · x1.0</span>
          </button>
          <button type="button" class="trv-mode-btn" data-mode="blitz">
            <strong>Contrarreloj</strong>
            <span>8s por pregunta · x1.5</span>
          </button>
        </div>
        <button type="button" class="trv-btn trv-btn-primary" data-action="begin" disabled>Cargando...</button>
        <p class="trv-hint">Atajos: teclas 1–4 o A–D para responder</p>
      </div>
    </div>

    <div class="trv-overlay" data-overlay="pause" hidden>
      <div class="trv-modal">
        <h2>Juego en pausa</h2>
        <p>El temporizador está detenido. Reanuda desde la plataforma cuando estés listo.</p>
      </div>
    </div>

    <div class="trv-overlay" data-overlay="win" hidden>
      <div class="trv-modal">
        <svg width="52" height="52" viewBox="0 0 64 64" fill="none" aria-hidden="true">
          <path d="M18 12h28v14c0 9-6 15-14 15s-14-6-14-15V12z" fill="#f59e0b" stroke="#fef3c7" stroke-width="3"/>
          <path d="M32 41v9M22 52h20" stroke="#fef3c7" stroke-width="4" stroke-linecap="round"/>
        </svg>
        <h2>¡Ronda finalizada!</h2>
        <div class="trv-summary-grid">
          <div class="trv-summary-item"><span>Puntaje</span><strong data-summary="score">0</strong></div>
          <div class="trv-summary-item"><span>Aciertos</span><strong data-summary="accuracy">0/0</strong></div>
          <div class="trv-summary-item"><span>Mejor racha</span><strong data-summary="streak">0</strong></div>
        </div>
        <p class="trv-rewards" data-summary="rewards"></p>
        <button type="button" class="trv-btn trv-btn-primary" data-action="restart">Jugar otra ronda</button>
      </div>
    </div>
  `;

  container.append(link, shell);

  const playerNameEl = shell.querySelector('[data-player="name"]');
  playerNameEl.textContent = session.player.displayName;

  const progressEl = shell.querySelector('[data-hud="progress"]');
  const scoreEl = shell.querySelector('[data-hud="score"]');
  const streakEl = shell.querySelector('[data-hud="streak"]');
  const streakBadgeEl = shell.querySelector('[data-hud="streak-badge"]');
  const timerBarEl = shell.querySelector('[data-hud="timer-bar"]');
  const timerTextEl = shell.querySelector('[data-hud="timer-text"]');
  const categoryEl = shell.querySelector('[data-q="category"]');
  const questionEl = shell.querySelector('[data-q="text"]');
  const optionsEl = shell.querySelector('[data-q="options"]');
  const feedbackEl = shell.querySelector('[data-q="feedback"]');
  const nextBtn = shell.querySelector('[data-action="next"]');
  const soundBtn = shell.querySelector('[data-action="sound"]');
  const fullscreenBtn = shell.querySelector('[data-action="fullscreen"]');
  const beginBtn = shell.querySelector('[data-action="begin"]');
  const modeButtons = [...shell.querySelectorAll("[data-mode]")];
  const startOverlay = shell.querySelector('[data-overlay="start"]');
  const pauseOverlay = shell.querySelector('[data-overlay="pause"]');
  const winOverlay = shell.querySelector('[data-overlay="win"]');
  const summaryScoreEl = shell.querySelector('[data-summary="score"]');
  const summaryAccuracyEl = shell.querySelector('[data-summary="accuracy"]');
  const summaryStreakEl = shell.querySelector('[data-summary="streak"]');
  const summaryRewardsEl = shell.querySelector('[data-summary="rewards"]');

  let bank = [];
  let selectedMode = initialMode;
  let roundQuestions = [];
  let currentIndex = 0;
  let score = 0;
  let streak = 0;
  let bestStreak = 0;
  let correctCount = 0;
  let secondsPerQuestion = MODES[selectedMode].seconds;
  let secondsLeft = secondsPerQuestion;
  let activeMs = 0;
  let lastTickAt = null;
  let answered = false;
  let inRound = false;
  let paused = false;
  let disposed = false;
  let timerId = null;
  let advanceTimeoutId = null;
  let isFullscreen = false;

  function selectMode(modeKey) {
    selectedMode = MODES[modeKey] ? modeKey : "standard";
    secondsPerQuestion = MODES[selectedMode].seconds;
    modeButtons.forEach((btn) => {
      const active = btn.getAttribute("data-mode") === selectedMode;
      btn.classList.toggle("is-selected", active);
      btn.setAttribute("aria-checked", String(active));
    });
  }
  selectMode(initialMode);

  function clearTimers() {
    if (timerId !== null) {
      clearInterval(timerId);
      timerId = null;
    }
    if (advanceTimeoutId !== null) {
      clearTimeout(advanceTimeoutId);
      advanceTimeoutId = null;
    }
  }

  function updateHUD() {
    const total = roundQuestions.length;
    progressEl.textContent = total > 0 ? `${Math.min(currentIndex + 1, total)}/${total}` : "0/0";
    scoreEl.textContent = String(score);
    streakEl.textContent = String(streak);
    if (streak >= 2) {
      streakBadgeEl.textContent = `Racha x${streak}`;
      streakBadgeEl.hidden = false;
    } else {
      streakBadgeEl.hidden = true;
    }
    const pct = Math.max(0, (secondsLeft / secondsPerQuestion) * 100);
    timerBarEl.style.width = `${pct}%`;
    timerBarEl.classList.toggle("is-danger", secondsLeft <= 4);
    timerTextEl.textContent = `${Math.max(0, secondsLeft)}s`;
  }

  function startQuestionTimer() {
    clearTimers();
    secondsLeft = secondsPerQuestion;
    lastTickAt = Date.now();
    updateHUD();

    timerId = setInterval(() => {
      if (disposed || paused || answered) {
        lastTickAt = Date.now();
        return;
      }
      const now = Date.now();
      if (lastTickAt !== null) {
        activeMs += Math.max(0, now - lastTickAt);
      }
      lastTickAt = now;
      secondsLeft -= 1;
      if (secondsLeft > 0 && secondsLeft <= 3) {
        sound.playTick();
      }
      updateHUD();
      if (secondsLeft <= 0) {
        handleAnswer(-1);
      }
    }, 1000);
  }

  function goToNextQuestion() {
    if (disposed || !inRound || paused) return;
    if (advanceTimeoutId !== null) {
      clearTimeout(advanceTimeoutId);
      advanceTimeoutId = null;
    }
    currentIndex += 1;
    renderQuestion();
  }

  function renderQuestion() {
    if (disposed) return;
    if (currentIndex >= roundQuestions.length) {
      finishRound();
      return;
    }

    answered = false;
    nextBtn.hidden = true;
    const item = roundQuestions[currentIndex];
    categoryEl.textContent = item.category;
    questionEl.textContent = item.question;
    feedbackEl.textContent = "";
    optionsEl.innerHTML = "";

    item.options.forEach((optText, idx) => {
      const btn = document.createElement("button");
      btn.type = "button";
      btn.className = "trv-option";

      const keyBadge = document.createElement("span");
      keyBadge.className = "trv-option-key";
      keyBadge.textContent = String.fromCharCode(65 + idx);

      const label = document.createElement("span");
      label.textContent = optText;

      btn.append(keyBadge, label);
      btn.addEventListener("click", () => handleAnswer(idx));
      optionsEl.appendChild(btn);
    });

    startQuestionTimer();
  }

  function handleAnswer(selectedIndex) {
    if (disposed || !inRound || answered || paused) return;
    answered = true;
    if (lastTickAt !== null) {
      activeMs += Math.max(0, Date.now() - lastTickAt);
      lastTickAt = null;
    }
    clearTimers();

    const item = roundQuestions[currentIndex];
    const buttons = [...optionsEl.querySelectorAll(".trv-option")];
    buttons.forEach((btn, idx) => {
      btn.disabled = true;
      if (idx === item.answerIndex) btn.classList.add("is-correct");
      else if (idx === selectedIndex) btn.classList.add("is-wrong");
    });

    if (selectedIndex === item.answerIndex) {
      streak += 1;
      bestStreak = Math.max(bestStreak, streak);
      correctCount += 1;
      const mult = MODES[selectedMode].multiplier;
      const earned = Math.round((100 + secondsLeft * 10 + (streak - 1) * 25) * mult);
      score += earned;
      sound.playSuccess(streak);
      feedbackEl.textContent = `¡Correcto! (+${earned} pts) ${item.fact}`;
    } else {
      streak = 0;
      sound.playError();
      feedbackEl.textContent =
        selectedIndex === -1
          ? `Se acabó el tiempo. ${item.fact}`
          : `Respuesta incorrecta. ${item.fact}`;
    }

    nextBtn.hidden = false;
    updateHUD();
    advanceTimeoutId = setTimeout(() => {
      if (!paused && !disposed) {
        goToNextQuestion();
      }
    }, 2200);
  }

  async function finishRound() {
    clearTimers();
    inRound = false;
    nextBtn.hidden = true;
    sound.playWin();

    const total = roundQuestions.length;
    const accuracyPct = total > 0 ? Math.round((correctCount / total) * 100) : 0;
    summaryScoreEl.textContent = String(score);
    summaryAccuracyEl.textContent = `${correctCount}/${total} (${accuracyPct}%)`;
    summaryStreakEl.textContent = String(bestStreak);
    summaryRewardsEl.textContent = "Registrando resultado...";
    winOverlay.hidden = false;

    const durationSeconds = Math.max(1, Math.round(activeMs / 1000));
    try {
      const res = await sdk.gameOver({
        score,
        durationSeconds,
        gameMode: selectedMode,
        gameData: {
          correctCount,
          totalQuestions: total,
          bestStreak,
          accuracyPct,
        },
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

  async function startRound() {
    if (disposed || bank.length === 0) return;
    beginBtn.disabled = true;
    modeButtons.forEach((button) => { button.disabled = true; });
    try {
      await sdk.start(selectedMode);
    } catch {
      if (!disposed) feedbackEl.textContent = "No se pudo iniciar la partida. Revisa tu conexión e inténtalo de nuevo.";
      beginBtn.disabled = false;
      modeButtons.forEach((button) => { button.disabled = false; });
      return;
    }
    if (disposed) return;
    clearTimers();
    secondsPerQuestion = MODES[selectedMode].seconds;
    roundQuestions = shuffle(bank).slice(0, Math.min(QUESTIONS_PER_ROUND, bank.length));
    currentIndex = 0;
    score = 0;
    streak = 0;
    bestStreak = 0;
    correctCount = 0;
    activeMs = 0;
    lastTickAt = null;
    inRound = true;
    startOverlay.hidden = true;
    winOverlay.hidden = true;
    beginBtn.disabled = false;
    modeButtons.forEach((button) => { button.disabled = false; });
    renderQuestion();
  }

  shell.addEventListener("click", (e) => {
    const modeBtn = e.target.closest("[data-mode]");
    if (modeBtn) {
      selectMode(modeBtn.getAttribute("data-mode"));
      return;
    }

    const actionBtn = e.target.closest("[data-action]");
    if (!actionBtn) return;
    const action = actionBtn.getAttribute("data-action");

    if (action === "begin" || action === "restart") startRound();
    if (action === "next") goToNextQuestion();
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

  const onKeyDown = (e) => {
    if (disposed || paused || !inRound) return;
    if (e.target && e.target.tagName === "INPUT") return;

    const key = e.key.toLowerCase();
    const map = { "1": 0, "2": 1, "3": 2, "4": 3, a: 0, b: 1, c: 2, d: 3 };
    if (!answered && key in map) {
      const idx = map[key];
      if (idx < (roundQuestions[currentIndex]?.options?.length ?? 0)) {
        e.preventDefault();
        handleAnswer(idx);
      }
      return;
    }

    if (answered && (key === "enter" || key === " " || key === "arrowright")) {
      e.preventDefault();
      goToNextQuestion();
    }
  };
  document.addEventListener("keydown", onKeyDown);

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
      if (answered && inRound && advanceTimeoutId === null) {
        goToNextQuestion();
      }
    }
  };
  sdk.on("game_pause", onPause);

  loadQuestionBank().then((loaded) => {
    if (disposed) return;
    bank = loaded;
    beginBtn.disabled = false;
    beginBtn.textContent = "Comenzar ronda";
    questionEl.textContent = "Selecciona un modo para iniciar.";
    updateHUD();
  });

  return () => {
    disposed = true;
    clearTimers();
    sound.close();
    sdk.off("game_pause", onPause);
    document.removeEventListener("keydown", onKeyDown);
    document.removeEventListener("fullscreenchange", onFullscreenChange);
  };
}
