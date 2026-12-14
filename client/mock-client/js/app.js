function updateTokenPreview() {
  const preview = document.getElementById("token-preview");
  const token = getToken();
  preview.textContent = token ? `${token.slice(0, 28)}...` : "Ninguno";
}

function renderResponse(result) {
  const statusEl = document.getElementById("response-status");
  const endpointEl = document.getElementById("response-endpoint");
  const bodyEl = document.getElementById("response-body");

  statusEl.textContent = result.status === 0 ? "NETWORK_ERR" : `HTTP ${result.status}`;
  statusEl.className = `badge ${result.ok ? "ok" : "err"}`;
  endpointEl.textContent = result.endpoint;
  bodyEl.textContent = JSON.stringify(result.data, null, 2);

  if (result.ok && result.data?.data?.token) {
    setToken(result.data.data.token);
    updateTokenPreview();
  }

  const d = result.data?.data;
  if (result.ok && d) {
    if (d.player) {
      updateIdentityDisplay(d.player);
    } else if (d.guest) {
      updateIdentityDisplay(d.guest);
    } else if (d.nickname && d.role) {
      updateIdentityDisplay(d);
    }

    if (typeof d.tobycoin === "number") {
      updateBalanceDisplay(d.tobycoin);
    } else if (typeof d.total_tobycoin === "number") {
      updateBalanceDisplay(d.total_tobycoin);
    } else if (typeof d.remaining_tobycoin === "number") {
      updateBalanceDisplay(d.remaining_tobycoin);
    } else if (d.player && typeof d.player.tobycoin === "number") {
      updateBalanceDisplay(d.player.tobycoin);
    }
  }
}

function updateIdentityDisplay(identity) {
  const el = document.getElementById("identity-preview");
  if (!el) return;
  if (!identity) {
    el.textContent = "Ninguna";
    return;
  }
  const display = identity.display_name || identity.nickname || "—";
  const handle = identity.nickname ? `@${identity.nickname}` : "";
  const role = identity.role ? `[${identity.role}]` : "";
  el.textContent = `${display} ${handle} ${role}`.trim();
}

function renderRankingsPreview(entries) {
  const container = document.getElementById("rankings-preview");
  if (!container) return;
  container.innerHTML = "";
  if (!Array.isArray(entries) || entries.length === 0) {
    container.innerHTML = "<p class=\"muted\">Sin entradas en el ranking.</p>";
    return;
  }
  entries.forEach((entry) => {
    const card = document.createElement("div");
    card.className = "game-card";
    const display = entry.display_name || entry.nickname;
    card.innerHTML = `
      <strong>#${entry.rank} — ${display}</strong>
      <small>@${entry.nickname} | Score: ${entry.score}</small>
    `;
    container.appendChild(card);
  });
}

function updateBalanceDisplay(amount) {
  const el = document.getElementById("store-balance");
  if (el) {
    el.textContent = typeof amount === "number" ? String(amount) : "—";
  }
}

document.getElementById("btn-clear-token").addEventListener("click", () => {
  setToken("");
  updateTokenPreview();
  updateIdentityDisplay(null);
});

document.getElementById("btn-health").addEventListener("click", async () => {
  const rootUrl = getBaseUrl().replace(/\/api\/v1$/, "");
  const res = await apiRequest("GET", "/health", null, false, rootUrl);
  renderResponse(res);
});

document.getElementById("form-register").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const res = await apiRequest("POST", "/auth/register", {
    email: fd.get("email"),
    password: fd.get("password"),
    nickname: fd.get("nickname"),
  });
  renderResponse(res);
});

document.getElementById("form-login").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const res = await apiRequest("POST", "/auth/login", {
    email: fd.get("email"),
    password: fd.get("password"),
  });
  renderResponse(res);
});

document.getElementById("form-guest").addEventListener("submit", async (e) => {
  e.preventDefault();
  const nickname = new FormData(e.target).get("nickname")?.toString().trim();
  const payload = nickname ? { nickname } : {};
  const res = await apiRequest("POST", "/auth/guest", payload);
  renderResponse(res);
});

document.getElementById("btn-get-me").addEventListener("click", async () => {
  const res = await apiRequest("GET", "/users/me", null, true);
  renderResponse(res);
});

document.getElementById("form-patch-me").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const payload = {};
  for (const field of ["nickname", "bio", "avatar_path"]) {
    const val = fd.get(field)?.toString().trim();
    if (val) payload[field] = val;
  }
  const res = await apiRequest("PATCH", "/users/me", payload, true);
  renderResponse(res);
});

document.getElementById("form-upload-avatar").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const res = await apiRequest("POST", "/users/me/avatar", fd, true);
  renderResponse(res);
  const avatarPath = res?.data?.data?.avatar_path;
  const preview = document.getElementById("avatar-preview");
  if (res.ok && avatarPath && preview) {
    const rootUrl = getBaseUrl().replace(/\/api\/v1$/, "");
    preview.src = avatarPath.startsWith("http") ? avatarPath : `${rootUrl}${avatarPath.startsWith("/") ? "" : "/"}${avatarPath}`;
    preview.style.display = "block";
  }
});

document.getElementById("form-get-subprofile").addEventListener("submit", async (e) => {
  e.preventDefault();
  const slug = encodeURIComponent(new FormData(e.target).get("slug").toString().trim());
  const res = await apiRequest("GET", `/users/me/games/${slug}`, null, true);
  renderResponse(res);
});

document.getElementById("form-list-games").addEventListener("submit", async (e) => {
  e.preventDefault();
  const cat = new FormData(e.target).get("category")?.toString().trim();
  const query = cat ? `?category=${encodeURIComponent(cat)}` : "";
  const res = await apiRequest("GET", `/games${query}`);
  renderResponse(res);
});

document.getElementById("form-get-game").addEventListener("submit", async (e) => {
  e.preventDefault();
  const slug = encodeURIComponent(new FormData(e.target).get("slug").toString().trim());
  const res = await apiRequest("GET", `/games/${slug}`);
  renderResponse(res);
});

function renderGamesGrid(games) {
  const grid = document.getElementById("games-grid");
  if (!games || games.length === 0) {
    grid.innerHTML = `<span class="endpoint-label">Sin juegos para esta categoría.</span>`;
    return;
  }

  grid.innerHTML = games
    .map(
      (g) => `
      <div class="game-tile">
        <strong>${g.name} (<code>${g.name_slug}</code>)</strong>
        <p>${g.description}</p>
        <small>Thumb: <code>${g.thumbnail_slug}</code></small>
      </div>`
    )
    .join("");
}

async function filterCatalogByCategory(slug, activeBtn) {
  document.querySelectorAll("#category-tabs .tab-btn").forEach((b) => b.classList.remove("active"));
  if (activeBtn) activeBtn.classList.add("active");

  const query = slug ? `?category=${encodeURIComponent(slug)}` : "";
  const res = await apiRequest("GET", `/games${query}`);
  renderResponse(res);
  if (res.ok && res.data?.data?.games) {
    renderGamesGrid(res.data.data.games);
  }
}

async function loadCatalogCategories() {
  const tabsEl = document.getElementById("category-tabs");
  const res = await apiRequest("GET", "/categories");
  if (!res.ok || !res.data?.data?.categories) {
    tabsEl.innerHTML = `<span class="endpoint-label">API desconectada o sin categorías.</span>`;
    return;
  }

  tabsEl.innerHTML = "";
  const allBtn = document.createElement("button");
  allBtn.type = "button";
  allBtn.className = "tab-btn active";
  allBtn.textContent = "Todas";
  allBtn.addEventListener("click", () => filterCatalogByCategory("", allBtn));
  tabsEl.appendChild(allBtn);

  for (const cat of res.data.data.categories) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "tab-btn";
    btn.textContent = cat.name_category;
    btn.addEventListener("click", () => filterCatalogByCategory(cat.category_slug, btn));
    tabsEl.appendChild(btn);
  }

  await filterCatalogByCategory("", allBtn);
}

document.getElementById("btn-reload-catalog").addEventListener("click", loadCatalogCategories);

document.getElementById("btn-start-match-session").addEventListener("click", async () => {
  const form = document.getElementById("form-record-score");
  const gameSlug = form.elements.game_slug.value.trim();
  const gameMode = form.elements.game_mode.value.trim() || "standard";
  const res = await apiRequest("POST", "/scores/sessions", {
    game_slug: gameSlug,
    game_mode: gameMode,
  }, true);
  renderResponse(res);
  if (res.ok && res.data?.data) {
    form.elements.match_token.value = res.data.data.match_token || "";
    form.elements.client_match_id.value = res.data.data.session_id || "";
  }
});

document.getElementById("form-record-score").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const payload = {
    game_slug: fd.get("game_slug").toString().trim(),
    game_mode: fd.get("game_mode")?.toString().trim() || "standard",
    score: Number(fd.get("score")),
    duration_seconds: Number(fd.get("duration_seconds")),
    match_token: fd.get("match_token").toString().trim(),
    client_match_id: fd.get("client_match_id").toString().trim(),
  };
  const rawGameData = fd.get("game_data")?.toString().trim();
  if (rawGameData) {
    try {
      payload.game_data = JSON.parse(rawGameData);
    } catch {
      renderResponse({ status: 400, ok: false, data: { error: "Invalid JSON in game_data" }, endpoint: "POST /scores" });
      return;
    }
  }
  const res = await apiRequest("POST", "/scores", payload, true);
  renderResponse(res);
});

document.getElementById("form-my-matches").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const params = new URLSearchParams();
  const game = fd.get("game")?.toString().trim();
  const mode = fd.get("mode")?.toString().trim();
  if (game) params.set("game", game);
  if (mode) params.set("mode", mode);
  const qs = params.toString() ? `?${params.toString()}` : "";
  const res = await apiRequest("GET", `/users/me/matches${qs}`, null, true);
  renderResponse(res);
});

document.getElementById("form-global-rankings").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const period = fd.get("period") || "all";
  const limit = fd.get("limit") || "10";
  const res = await apiRequest("GET", `/rankings?period=${encodeURIComponent(period)}&limit=${encodeURIComponent(limit)}`);
  renderResponse(res);
  if (res.ok && res.data?.data?.rankings) {
    renderRankingsPreview(res.data.data.rankings);
  }
});

document.getElementById("form-game-rankings").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const slug = encodeURIComponent(fd.get("slug").toString().trim());
  const period = fd.get("period") || "all";
  const limit = fd.get("limit") || "10";
  const res = await apiRequest("GET", `/rankings/${slug}?period=${encodeURIComponent(period)}&limit=${encodeURIComponent(limit)}`);
  renderResponse(res);
  if (res.ok && res.data?.data?.rankings) {
    renderRankingsPreview(res.data.data.rankings);
  }
});

async function refreshBalance() {
  const res = await apiRequest("GET", "/users/me", null, true);
  renderResponse(res);
}

async function loadStoreItems(category = "") {
  const query = category ? `?category=${encodeURIComponent(category)}` : "";
  const res = await apiRequest("GET", `/store/items${query}`);
  renderResponse(res);

  const grid = document.getElementById("store-items-grid");
  const items = res.data?.data?.items;
  if (!res.ok || !items || items.length === 0) {
    grid.innerHTML = `<span class="endpoint-label">Sin ítems disponibles.</span>`;
    return;
  }

  grid.innerHTML = "";
  for (const item of items) {
    const tile = document.createElement("div");
    tile.className = "game-tile";
    tile.innerHTML = `
      <strong>${item.item_name}</strong>
      <p>${item.desc_item}</p>
      <small>Categoría: <code>${item.categoria_slug}</code> | Precio: <strong>${item.price}</strong> TC</small>
    `;
    const btn = document.createElement("button");
    btn.type = "button";
    btn.textContent = `Comprar (${item.price} TC)`;
    btn.addEventListener("click", async () => {
      const purchaseRes = await apiRequest("POST", "/store/purchase", { item_id: item.item_id }, true);
      renderResponse(purchaseRes);
      if (purchaseRes.ok) {
        await loadInventory();
      }
    });
    tile.appendChild(btn);
    grid.appendChild(tile);
  }
}

async function loadInventory() {
  const res = await apiRequest("GET", "/users/me/inventory", null, true);
  renderResponse(res);

  const grid = document.getElementById("inventory-grid");
  const items = res.data?.data?.items;
  if (!res.ok || !items || items.length === 0) {
    grid.innerHTML = `<span class="endpoint-label">Inventario vacío o sin sesión de jugador.</span>`;
    return;
  }

  grid.innerHTML = "";
  for (const item of items) {
    const tile = document.createElement("div");
    tile.className = "game-tile";
    tile.innerHTML = `
      <strong>${item.item_name} ${item.is_equiped ? "✅ (Equipado)" : ""}</strong>
      <p>${item.desc_item}</p>
      <small>Categoría: <code>${item.categoria_slug}</code></small>
    `;
    const btn = document.createElement("button");
    btn.type = "button";
    const nextState = !item.is_equiped;
    btn.textContent = nextState ? "Equipar" : "Desequipar";
    btn.addEventListener("click", async () => {
      const equipRes = await apiRequest(
        "PATCH",
        `/users/me/inventory/${encodeURIComponent(item.item_id)}/equip`,
        { equip: nextState },
        true
      );
      renderResponse(equipRes);
      if (equipRes.ok) {
        await loadInventory();
      }
    });
    tile.appendChild(btn);
    grid.appendChild(tile);
  }
}

document.getElementById("btn-refresh-balance").addEventListener("click", refreshBalance);
document.getElementById("form-store-items").addEventListener("submit", async (e) => {
  e.preventDefault();
  const cat = new FormData(e.target).get("category")?.toString() || "";
  await loadStoreItems(cat);
});
document.getElementById("btn-load-inventory").addEventListener("click", loadInventory);

document.getElementById("form-list-reviews").addEventListener("submit", async (e) => {
  e.preventDefault();
  const slug = encodeURIComponent(new FormData(e.target).get("slug").toString().trim());
  const res = await apiRequest("GET", `/games/${slug}/reviews`);
  renderResponse(res);
});

document.getElementById("form-create-review").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const slug = encodeURIComponent(fd.get("slug").toString().trim());
  const res = await apiRequest(
    "POST",
    `/games/${slug}/reviews`,
    { rating: Number(fd.get("rating")), comment: fd.get("comment") },
    true
  );
  renderResponse(res);
});

document.getElementById("form-create-report").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const gameSlug = fd.get("game_slug")?.toString().trim();
  const payload = { description: fd.get("description") };
  if (gameSlug) payload.game_slug = gameSlug;
  const res = await apiRequest("POST", "/reports", payload, true);
  renderResponse(res);
});

document.getElementById("btn-my-reports").addEventListener("click", async () => {
  const res = await apiRequest("GET", "/users/me/reports", null, true);
  renderResponse(res);
});

document.getElementById("form-admin-players").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const params = new URLSearchParams();
  ["search", "role", "limit", "offset"].forEach((key) => {
    const value = fd.get(key)?.toString().trim();
    if (value) params.set(key, value);
  });
  const res = await apiRequest("GET", `/admin/players?${params.toString()}`, null, true);
  renderResponse(res);
});

document.getElementById("form-admin-reviews").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const params = new URLSearchParams();
  ["game_id", "limit", "offset"].forEach((key) => {
    const value = fd.get(key)?.toString().trim();
    if (value) params.set(key, value);
  });
  const res = await apiRequest("GET", `/admin/reviews?${params.toString()}`, null, true);
  renderResponse(res);
});

document.getElementById("form-admin-reports").addEventListener("submit", async (e) => {
  e.preventDefault();
  const status = new FormData(e.target).get("status")?.toString() || "";
  const qs = status ? `?status=${encodeURIComponent(status)}` : "";
  const res = await apiRequest("GET", `/admin/reports${qs}`, null, true);
  renderResponse(res);
});

document.getElementById("form-admin-report-status").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const id = encodeURIComponent(fd.get("report_id").toString().trim());
  const res = await apiRequest("PATCH", `/admin/reports/${id}/status`, { status: fd.get("status") }, true);
  renderResponse(res);
});

document.getElementById("form-admin-delete-review").addEventListener("submit", async (e) => {
  e.preventDefault();
  const id = encodeURIComponent(new FormData(e.target).get("review_id").toString().trim());
  const res = await apiRequest("DELETE", `/admin/reviews/${id}`, null, true);
  renderResponse(res);
});

document.getElementById("form-admin-player-role").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const id = encodeURIComponent(fd.get("player_id").toString().trim());
  const res = await apiRequest("PATCH", `/admin/players/${id}/role`, { role: fd.get("role") }, true);
  renderResponse(res);
});

document.getElementById("form-admin-create-game").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const res = await apiRequest(
    "POST",
    "/admin/games",
    {
      name: fd.get("name"),
      name_slug: fd.get("name_slug"),
      description: fd.get("description"),
      thumbnail_slug: fd.get("thumbnail_slug"),
    },
    true
  );
  renderResponse(res);
});

document.getElementById("form-admin-game-thumbnail").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const slug = encodeURIComponent(fd.get("slug").toString().trim());
  const body = new FormData();
  body.append("file", fd.get("file"));
  const res = await apiRequest("POST", `/admin/games/${slug}/thumbnail`, body, true);
  renderResponse(res);
});

document.getElementById("form-admin-game-bundle").addEventListener("submit", async (e) => {
  e.preventDefault();
  const fd = new FormData(e.target);
  const slug = encodeURIComponent(fd.get("slug").toString().trim());
  const body = new FormData();
  body.append("file", fd.get("file"));
  const res = await apiRequest("POST", `/admin/games/${slug}/bundle`, body, true);
  renderResponse(res);
});

updateTokenPreview();
loadCatalogCategories();
