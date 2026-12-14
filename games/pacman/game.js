const MAZE = [
  "###########",
  "#...#.....#",
  "#.#.#.###.#",
  "#.#...#...#",
  "#.###.#.#.#",
  "#.....#.#.#",
  "###.#...#.#",
  "#...###...#",
  "#.#.....#.#",
  "#.........#",
  "###########",
];

const CELL = 32;
const PLAYER_START = { x: 1, y: 1 };
const SENTINEL_STARTS = [
  { x: 9, y: 1, color: "#ff668c" },
  { x: 9, y: 9, color: "#a78bfa" },
  { x: 5, y: 5, color: "#fb923c" },
];
const DIRECTIONS = {
  up: { x: 0, y: -1 },
  down: { x: 0, y: 1 },
  left: { x: -1, y: 0 },
  right: { x: 1, y: 0 },
};

function isOpen(x, y) {
  return MAZE[y]?.[x] === ".";
}

function createCollectibles() {
  const sentinels = new Set(SENTINEL_STARTS.map(({ x, y }) => `${x},${y}`));
  const items = new Map();
  for (let y = 0; y < MAZE.length; y += 1) {
    for (let x = 0; x < MAZE[y].length; x += 1) {
      if (!isOpen(x, y) || (x === PLAYER_START.x && y === PLAYER_START.y) || sentinels.has(`${x},${y}`)) continue;
      items.set(`${x},${y}`, { x, y, kind: x === 5 && y === 9 ? "core" : "shard" });
    }
  }
  return items;
}

function cellKey(x, y) {
  return `${x},${y}`;
}

function findPathStep(from, target) {
  const queue = [{ ...from, first: null }];
  const visited = new Set([cellKey(from.x, from.y)]);
  const directions = Object.values(DIRECTIONS);

  for (let cursor = 0; cursor < queue.length; cursor += 1) {
    const current = queue[cursor];
    if (current.x === target.x && current.y === target.y) return current.first;
    for (const direction of directions) {
      const x = current.x + direction.x;
      const y = current.y + direction.y;
      const key = cellKey(x, y);
      if (!isOpen(x, y) || visited.has(key)) continue;
      visited.add(key);
      queue.push({ x, y, first: current.first ?? { x: direction.x, y: direction.y } });
    }
  }
  return null;
}

export function mount(container, sdk) {
  const session = sdk.getSession();
  const css = document.createElement("link");
  css.rel = "stylesheet";
  css.href = new URL("./styles.css", import.meta.url).href;

  container.innerHTML = "";
  const shell = document.createElement("main");
  shell.className = "pr-shell";
  shell.innerHTML = `
    <header class="pr-header">
      <div>
        <p class="pr-eyebrow">ARCADE · EXPLORACIÓN</p>
        <h1>Prisma: Laberinto</h1>
        <p class="pr-player">Piloto: <strong data-player></strong></p>
      </div>
      <div class="pr-actions">
        <button class="pr-button pr-button-quiet" type="button" data-action="fullscreen">Pantalla completa</button>
        <button class="pr-button pr-button-quiet" type="button" data-action="restart">Reiniciar</button>
      </div>
    </header>

    <section class="pr-hud" aria-label="Estado de la partida">
      <div class="pr-stat"><span>Fragmentos</span><strong data-hud="score">0</strong></div>
      <div class="pr-stat"><span>Restantes</span><strong data-hud="remaining">0</strong></div>
      <div class="pr-stat"><span>Intentos</span><strong data-hud="lives">3</strong></div>
      <div class="pr-stat"><span>Tiempo</span><strong data-hud="time">00:00</strong></div>
    </section>

    <div class="pr-board-wrap">
      <canvas class="pr-board" data-board width="352" height="352" aria-label="Laberinto de Prisma"></canvas>
      <div class="pr-overlay" data-overlay="start">
        <div class="pr-card">
          <div class="pr-mark" aria-hidden="true">✦</div>
          <p class="pr-eyebrow">SEÑAL DETECTADA</p>
          <h2>Recupera los fragmentos</h2>
          <p>Recorre el laberinto, recoge la energía y evita a los centinelas.</p>
          <button class="pr-button pr-button-primary" type="button" data-action="start">Iniciar partida</button>
          <small>Muévete con las flechas o WASD.</small>
        </div>
      </div>
      <div class="pr-overlay" data-overlay="pause" hidden>
        <div class="pr-card"><p class="pr-eyebrow">PAUSA</p><h2>Partida detenida</h2><p>Vuelve a la plataforma para continuar.</p></div>
      </div>
      <div class="pr-overlay" data-overlay="end" hidden>
        <div class="pr-card">
          <div class="pr-mark" data-end-mark aria-hidden="true">✦</div>
          <p class="pr-eyebrow" data-end-label>SEÑAL COMPLETADA</p>
          <h2 data-end-title>¡Laberinto despejado!</h2>
          <p data-end-score></p>
          <p class="pr-rewards" data-end-rewards></p>
          <button class="pr-button pr-button-primary" type="button" data-action="restart">Jugar otra vez</button>
        </div>
      </div>
    </div>

    <nav class="pr-pad" aria-label="Controles táctiles">
      <button type="button" data-direction="up" aria-label="Arriba">↑</button>
      <button type="button" data-direction="left" aria-label="Izquierda">←</button>
      <button type="button" data-direction="down" aria-label="Abajo">↓</button>
      <button type="button" data-direction="right" aria-label="Derecha">→</button>
    </nav>
    <p class="pr-help">Recoge todos los fragmentos. El núcleo brillante vale más puntos.</p>
  `;
  container.append(css, shell);

  const canvas = shell.querySelector("[data-board]");
  const context = canvas.getContext("2d");
  const scoreEl = shell.querySelector('[data-hud="score"]');
  const remainingEl = shell.querySelector('[data-hud="remaining"]');
  const livesEl = shell.querySelector('[data-hud="lives"]');
  const timeEl = shell.querySelector('[data-hud="time"]');
  const startOverlay = shell.querySelector('[data-overlay="start"]');
  const pauseOverlay = shell.querySelector('[data-overlay="pause"]');
  const endOverlay = shell.querySelector('[data-overlay="end"]');
  const endLabel = shell.querySelector("[data-end-label]");
  const endTitle = shell.querySelector("[data-end-title]");
  const endScore = shell.querySelector("[data-end-score]");
  const endRewards = shell.querySelector("[data-end-rewards]");
  const fullscreenButton = shell.querySelector('[data-action="fullscreen"]');
  const playerName = shell.querySelector("[data-player]");
  playerName.textContent = session.player.displayName || "Explorador";

  let items = new Map();
  let sentinels = [];
  let player = { ...PLAYER_START };
  let score = 0;
  let lives = 3;
  let started = false;
  let finished = false;
  let paused = false;
  let disposed = false;
  let direction = null;
  let animationId = 0;
  let startedAt = 0;
  let elapsedBeforePause = 0;
  let lastPlayerStep = 0;
  let lastSentinelStep = 0;
  let invulnerableUntil = 0;
  let submitted = false;
  let currentMode = session.mode || "standard";

  function formatTime(totalSeconds) {
    const minutes = String(Math.floor(totalSeconds / 60)).padStart(2, "0");
    const seconds = String(totalSeconds % 60).padStart(2, "0");
    return `${minutes}:${seconds}`;
  }

  function elapsedSeconds(now = performance.now()) {
    const elapsed = started && !paused ? now - startedAt : elapsedBeforePause;
    return Math.max(0, Math.floor(elapsed / 1000));
  }

  function updateHUD(now) {
    scoreEl.textContent = String(score);
    remainingEl.textContent = String(items.size);
    livesEl.textContent = String(lives);
    timeEl.textContent = formatTime(elapsedSeconds(now));
  }

  function resetBoard() {
    items = createCollectibles();
    player = { ...PLAYER_START };
    sentinels = SENTINEL_STARTS.map((sentinel) => ({ ...sentinel }));
    direction = null;
    invulnerableUntil = 0;
    score = 0;
    lives = 3;
    elapsedBeforePause = 0;
    submitted = false;
    updateHUD(performance.now());
  }

  function draw(now) {
    const scale = Math.min(window.devicePixelRatio || 1, 2);
    const width = MAZE[0].length * CELL;
    const height = MAZE.length * CELL;
    if (canvas.width !== Math.round(width * scale) || canvas.height !== Math.round(height * scale)) {
      canvas.width = Math.round(width * scale);
      canvas.height = Math.round(height * scale);
    }
    context.setTransform(scale, 0, 0, scale, 0, 0);
    context.clearRect(0, 0, width, height);
    context.fillStyle = "#07111f";
    context.fillRect(0, 0, width, height);

    for (let y = 0; y < MAZE.length; y += 1) {
      for (let x = 0; x < MAZE[y].length; x += 1) {
        const px = x * CELL;
        const py = y * CELL;
        if (MAZE[y][x] === "#") {
          context.fillStyle = "#132b48";
          context.fillRect(px + 1, py + 1, CELL - 2, CELL - 2);
          context.strokeStyle = "#24517a";
          context.lineWidth = 1;
          context.strokeRect(px + 4, py + 4, CELL - 8, CELL - 8);
        } else {
          context.fillStyle = "#0a192a";
          context.fillRect(px, py, CELL, CELL);
        }
      }
    }

    for (const item of items.values()) {
      const cx = item.x * CELL + CELL / 2;
      const cy = item.y * CELL + CELL / 2;
      const core = item.kind === "core";
      context.beginPath();
      context.fillStyle = core ? "#f5b942" : "#71e5d1";
      context.shadowColor = context.fillStyle;
      context.shadowBlur = core ? 12 : 5;
      context.arc(cx, cy, core ? 6 + Math.sin(now / 170) * 1.2 : 3.2, 0, Math.PI * 2);
      context.fill();
      context.shadowBlur = 0;
    }

    for (const sentinel of sentinels) {
      const cx = sentinel.x * CELL + CELL / 2;
      const cy = sentinel.y * CELL + CELL / 2;
      context.fillStyle = sentinel.color;
      context.shadowColor = sentinel.color;
      context.shadowBlur = 9;
      context.beginPath();
      context.roundRect(cx - 9, cy - 9, 18, 18, 6);
      context.fill();
      context.shadowBlur = 0;
      context.fillStyle = "#102033";
      context.beginPath();
      context.arc(cx - 3, cy - 1, 1.7, 0, Math.PI * 2);
      context.arc(cx + 3, cy - 1, 1.7, 0, Math.PI * 2);
      context.fill();
    }

    const playerX = player.x * CELL + CELL / 2;
    const playerY = player.y * CELL + CELL / 2;
    if (now >= invulnerableUntil || Math.floor(now / 90) % 2 === 0) {
      context.save();
      context.translate(playerX, playerY);
      context.rotate(Math.PI / 4);
      context.fillStyle = "#68d9ff";
      context.shadowColor = "#32c9ff";
      context.shadowBlur = 15;
      context.beginPath();
      context.roundRect(-8, -8, 16, 16, 4);
      context.fill();
      context.shadowBlur = 0;
      context.restore();
      context.fillStyle = "#f4fcff";
      context.beginPath();
      context.arc(playerX, playerY, 2.2, 0, Math.PI * 2);
      context.fill();
    }
  }

  function finishGame(won) {
    if (finished || disposed) return;
    finished = true;
    started = false;
    direction = null;
    elapsedBeforePause = Math.max(elapsedBeforePause, performance.now() - startedAt);
    startOverlay.hidden = true;
    pauseOverlay.hidden = true;
    endOverlay.hidden = false;
    endLabel.textContent = won ? "SEÑAL COMPLETADA" : "SEÑAL PERDIDA";
    endTitle.textContent = won ? "¡Laberinto despejado!" : "Los centinelas te alcanzaron";
    endScore.textContent = `Puntaje: ${score} · Tiempo: ${formatTime(elapsedSeconds())}`;
    endRewards.textContent = "Registrando resultado…";
    updateHUD(performance.now());

    if (submitted) return;
    submitted = true;
    const durationSeconds = elapsedSeconds();
    sdk.gameOver({
      score,
      durationSeconds,
      gameMode: currentMode,
      gameData: { collected: createCollectibles().size - items.size, remaining: items.size, lives, completed: won },
    }).then((result) => {
      if (disposed) return;
      const xp = result?.xpEarned ?? result?.xp_earned ?? 0;
      const coins = result?.tobycoinsEarned ?? result?.tobycoins_earned ?? 0;
      endRewards.textContent = `Recompensas: +${xp} XP · +${coins} Tobycoins`;
    }).catch(() => {
      if (!disposed) endRewards.textContent = "No se pudo registrar el resultado. Inténtalo más tarde.";
    });
  }

  function checkCollision(now) {
    if (now < invulnerableUntil) return;
    const touched = sentinels.some((sentinel) => sentinel.x === player.x && sentinel.y === player.y);
    if (!touched) return;

    lives -= 1;
    if (lives <= 0) {
      updateHUD(now);
      finishGame(false);
      return;
    }
    player = { ...PLAYER_START };
    sentinels = SENTINEL_STARTS.map((sentinel) => ({ ...sentinel }));
    invulnerableUntil = now + 1100;
    updateHUD(now);
  }

  function movePlayer(now) {
    if (!direction) return;
    const step = DIRECTIONS[direction];
    const x = player.x + step.x;
    const y = player.y + step.y;
    if (!isOpen(x, y)) return;
    player = { x, y };

    const item = items.get(cellKey(x, y));
    if (item) {
      items.delete(cellKey(x, y));
      score += item.kind === "core" ? 50 : 10;
      updateHUD(now);
      if (items.size === 0) {
        finishGame(true);
        return;
      }
    }
    checkCollision(now);
  }

  function moveSentinels(now) {
    for (const sentinel of sentinels) {
      const next = findPathStep(sentinel, player);
      if (next) {
        sentinel.x += next.x;
        sentinel.y += next.y;
      }
    }
    checkCollision(now);
  }

  function frame(now) {
    if (disposed) return;
    if (started && !paused && !finished) {
      if (now - lastPlayerStep >= 125) {
        lastPlayerStep = now;
        movePlayer(now);
      }
      if (now - lastSentinelStep >= 390) {
        lastSentinelStep = now;
        moveSentinels(now);
      }
      updateHUD(now);
    }
    draw(now);
    animationId = window.requestAnimationFrame(frame);
  }

  async function beginGame() {
    if (disposed || (started && !finished)) return;
    const startButton = shell.querySelector('[data-action="start"]');
    startButton.disabled = true;
    try {
      await sdk.start(currentMode);
    } catch {
      startButton.disabled = false;
      startButton.textContent = "No se pudo iniciar · Reintentar";
      return;
    }
    if (disposed) return;
    resetBoard();
    finished = false;
    paused = false;
    started = true;
    startedAt = performance.now();
    lastPlayerStep = startedAt;
    lastSentinelStep = startedAt;
    startOverlay.hidden = true;
    endOverlay.hidden = true;
    startButton.disabled = false;
  }

  function resetGame() {
    if (disposed) return;
    finished = false;
    started = false;
    paused = false;
    startOverlay.hidden = false;
    endOverlay.hidden = true;
    resetBoard();
    const startButton = shell.querySelector('[data-action="start"]');
    startButton.textContent = "Iniciar partida";
  }

  const keyDirections = {
    ArrowUp: "up", w: "up", W: "up",
    ArrowDown: "down", s: "down", S: "down",
    ArrowLeft: "left", a: "left", A: "left",
    ArrowRight: "right", d: "right", D: "right",
  };
  const onKeyDown = (event) => {
    const nextDirection = keyDirections[event.key];
    if (!nextDirection || !started || paused) return;
    event.preventDefault();
    direction = nextDirection;
  };
  const onKeyUp = (event) => {
    if (keyDirections[event.key] === direction) direction = null;
  };
  const onFullscreenChange = () => {
    fullscreenButton.textContent = document.fullscreenElement ? "Salir de pantalla completa" : "Pantalla completa";
  };
  const onPause = (detail) => {
    if (!started) return;
    const shouldPause = Boolean(detail?.paused);
    if (shouldPause === paused) return;
    paused = shouldPause;
    if (paused) {
      elapsedBeforePause = performance.now() - startedAt;
      pauseOverlay.hidden = false;
    } else {
      startedAt = performance.now() - elapsedBeforePause;
      lastPlayerStep = startedAt;
      lastSentinelStep = startedAt;
      pauseOverlay.hidden = true;
    }
  };

  shell.addEventListener("click", (event) => {
    const action = event.target.closest("[data-action]")?.getAttribute("data-action");
    if (action === "start") void beginGame();
    if (action === "restart") resetGame();
    if (action === "fullscreen") {
      void sdk.requestFullscreen(!document.fullscreenElement);
    }
  });
  shell.addEventListener("pointerdown", (event) => {
    const button = event.target.closest("[data-direction]");
    if (!button || !started || paused) return;
    direction = button.getAttribute("data-direction");
    button.setPointerCapture?.(event.pointerId);
  });
  shell.addEventListener("pointerup", (event) => {
    const button = event.target.closest("[data-direction]");
    if (button && direction === button.getAttribute("data-direction")) direction = null;
  });
  shell.addEventListener("pointercancel", () => { direction = null; });
  document.addEventListener("keydown", onKeyDown);
  document.addEventListener("keyup", onKeyUp);
  document.addEventListener("fullscreenchange", onFullscreenChange);
  sdk.on("game_pause", onPause);
  resetBoard();
  animationId = window.requestAnimationFrame(frame);

  return () => {
    disposed = true;
    window.cancelAnimationFrame(animationId);
    document.removeEventListener("keydown", onKeyDown);
    document.removeEventListener("keyup", onKeyUp);
    document.removeEventListener("fullscreenchange", onFullscreenChange);
    sdk.off("game_pause", onPause);
    css.remove();
  };
}
