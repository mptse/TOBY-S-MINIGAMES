import { gamesApi, usersApi } from "../api";
import type { GameProfile, InventoryItem, MatchRecord, Player, Report } from "../api";
import { assetUrl, emptyState, escapeHtml, errorText, formatDate, formatNumber } from "../lib/view";
import type { SessionIdentity } from "../session";
import { isPlayer } from "../session";

const reportStatusNames: Record<string, string> = {
  pending: "Pendiente",
  in_review: "En revisión",
  reviewed: "Revisado",
  resolved: "Resuelto",
  dismissed: "Descartado",
};

function gameProfileCards(
  games: Awaited<ReturnType<typeof gamesApi.list>>["games"],
  results: PromiseSettledResult<GameProfile>[],
  gamesError: unknown
): string {
  if (gamesError) return `<p class="inline-note" role="status">No se pudo cargar el catálogo para mostrar tus perfiles: ${escapeHtml(errorText(gamesError))}</p>`;
  if (!games.length) return emptyState("Aún no hay minijuegos", "Tus perfiles de juego aparecerán aquí cuando haya juegos publicados.");
  return `
    <div class="profile-game-grid">
      ${games.map((game, index) => {
        const result = results[index];
        if (!result || result.status === "rejected") {
          return `
            <article class="profile-game-card">
              <span class="profile-game-icon">🐾</span>
              <div><h3>${escapeHtml(game.name)}</h3><p class="muted-copy">${result?.status === "rejected" ? `No se pudo cargar: ${escapeHtml(errorText(result.reason))}` : "Perfil no disponible."}</p></div>
            </article>
          `;
        }
        return `
          <article class="profile-game-card">
            <img class="profile-game-icon" src="${escapeHtml(assetUrl(game.thumbnail_slug, "/assets/mascot_cyan.png"))}" data-fallback="/assets/mascot_cyan.png" alt="" loading="lazy" />
            <div class="profile-game-heading"><h3>${escapeHtml(game.name)}</h3><a href="#/game/${encodeURIComponent(game.name_slug)}" aria-label="Ver ${escapeHtml(game.name)}">↗</a></div>
            <p>Récord personal <strong>${formatNumber(result.value.highest_score)}</strong></p>
            <p>Partidas jugadas <strong>${formatNumber(result.value.matches_played)}</strong></p>
          </article>
        `;
      }).join("")}
    </div>
  `;
}

function recentMatches(matches: MatchRecord[] | null, error: unknown): string {
  if (!matches) return `<p class="inline-note" role="status">No se pudo cargar tu historial: ${escapeHtml(errorText(error))}</p>`;
  if (!matches.length) return emptyState("Todavía no hay partidas guardadas", "Cuando juegues un minijuego integrado, tus resultados aparecerán aquí.");
  return `
    <div class="table-scroll">
      <table class="data-table">
        <thead><tr><th scope="col">Fecha</th><th scope="col">Modo</th><th class="align-right" scope="col">Puntaje</th><th class="align-right" scope="col">TobyCoins</th></tr></thead>
        <tbody>
          ${matches.slice(0, 8).map((match) => `
            <tr>
              <td>${escapeHtml(formatDate(match.played_at))}</td>
              <td>${escapeHtml(match.game_mode)}</td>
              <td class="align-right">${formatNumber(match.score_obtained)}</td>
              <td class="align-right">🪙 ${formatNumber(match.tobycoins_earned)}</td>
            </tr>
          `).join("")}
        </tbody>
      </table>
    </div>
  `;
}

function inventoryItems(items: InventoryItem[] | null, error: unknown): string {
  if (!items) return `<p class="inline-note" role="status">No se pudo cargar el inventario: ${escapeHtml(errorText(error))}</p>`;
  if (!items.length) return emptyState("Tu inventario está vacío", "Visita la tienda cuando quieras encontrar un nuevo artículo.");
  return `
    <div class="inventory-list">
      ${items.map((item) => `
        <div class="inventory-row">
          <span aria-hidden="true">${item.categoria_slug === "avatar" ? "🐶" : "✨"}</span>
          <div><strong>${escapeHtml(item.item_name)}</strong><small>${escapeHtml(item.desc_item)}</small></div>
          ${item.is_equiped
            ? `<span class="equipped-label">En uso</span>`
            : item.categoria_slug === "avatar"
              ? `<button class="button button-quiet" type="button" data-action="equip-item" data-item-id="${escapeHtml(item.item_id)}">Equipar</button>`
              : `<button class="button button-quiet" type="button" disabled>Próximamente</button>`
          }
        </div>
      `).join("")}
    </div>
  `;
}

function reportsList(reports: Report[] | null, error: unknown): string {
  if (!reports) return `<p class="inline-note" role="status">No se pudieron cargar tus reportes: ${escapeHtml(errorText(error))}</p>`;
  if (!reports.length) return emptyState("No has enviado reportes", "Si encuentras un problema, cuéntanos para poder revisarlo.", `<a class="button button-outline" href="#/report">Informar un problema</a>`);
  return `
    <div class="inventory-list">
      ${reports.slice(0, 5).map((report) => `
        <div class="inventory-row">
          <span aria-hidden="true">📝</span>
          <div><strong>${escapeHtml(reportStatusNames[report.status] ?? report.status)}</strong><small>${escapeHtml(report.description)}</small></div>
          <time>${escapeHtml(formatDate(report.created_at))}</time>
        </div>
      `).join("")}
    </div>
  `;
}

export async function renderProfile(identity: SessionIdentity | null): Promise<string> {
  if (!identity) {
    return `
      <section class="page-section narrow-page">
        <header class="page-heading"><p class="section-kicker">Tu espacio en la manada</p><h1>Mi perfil</h1></header>
        ${emptyState("Inicia sesión para ver tu perfil", "Tu experiencia, tus monedas y las partidas guardadas estarán aquí.", `<a class="button button-gold" href="#/access">Iniciar sesión</a>`)}
      </section>
    `;
  }
  if (!isPlayer(identity)) {
    return `
      <section class="page-section narrow-page">
        <header class="page-heading"><p class="section-kicker">Tu espacio en la manada</p><h1>Mi perfil</h1></header>
        ${emptyState("El perfil se guarda con una cuenta", "Las partidas de invitado no se conservan. Crea una cuenta para guardar tus récords.", `<a class="button button-gold" href="#/access?mode=register">Crear cuenta</a>`)}
      </section>
    `;
  }

  const [matchesResult, inventoryResult, reportsResult, gamesResult] = await Promise.allSettled([
    usersApi.getMyMatches(),
    usersApi.getMyInventory(),
    usersApi.getMyReports(),
    gamesApi.list(),
  ]);
  const matches = matchesResult.status === "fulfilled" ? matchesResult.value.matches ?? [] : null;
  const inventory = inventoryResult.status === "fulfilled" ? inventoryResult.value.items ?? [] : null;
  const reports = reportsResult.status === "fulfilled" ? reportsResult.value.reports ?? [] : null;
  const games = gamesResult.status === "fulfilled" ? gamesResult.value.games ?? [] : [];
  const profilesResults = isPlayer(identity) && games.length
    ? await Promise.allSettled(games.map((game) => usersApi.getMyGameProfile(game.name_slug)))
    : [];
  const currentPlayer: Player = identity;

  return `
    <section class="page-section profile-page">
      <header class="profile-banner">
        <div class="profile-identity">
          <div class="profile-avatar-wrap">
            <img src="${escapeHtml(assetUrl(currentPlayer.avatar_path))}" data-fallback="/assets/mascot_toby.png" alt="Avatar de ${escapeHtml(currentPlayer.display_name)}" />
          </div>
          <div class="profile-name">
            <p class="section-kicker">Tu rincón de la manada</p>
            <h1>${escapeHtml(currentPlayer.display_name)}</h1>
            <span class="role-badge">${escapeHtml(currentPlayer.role === "admin" ? "Administrador" : currentPlayer.role === "moderator" ? "Moderador" : "Jugador")}</span>
          </div>
        </div>
        <div class="profile-stats">
          <div><span>Experiencia</span><strong>${formatNumber(currentPlayer.exp)} <small>EXP</small></strong></div>
          <div><span>TobyCoins</span><strong>🪙 ${formatNumber(currentPlayer.tobycoin)}</strong></div>
        </div>
      </header>

      <section class="profile-section" aria-labelledby="game-profiles-title">
        <div class="section-heading-row"><div><p class="section-kicker">Tu progreso</p><h2 id="game-profiles-title">Perfiles de minijuego</h2></div></div>
        ${gameProfileCards(games, profilesResults, gamesResult.status === "rejected" ? gamesResult.reason : null)}
      </section>

      <div class="profile-columns">
        <section class="content-panel" aria-labelledby="profile-edit-title">
          <div class="section-heading-row"><div><p class="section-kicker">Tu cuenta</p><h2 id="profile-edit-title">Editar perfil</h2></div></div>
          <form class="stack-form" data-form="profile">
            <label>Nombre de jugador
              <input name="nickname" value="${escapeHtml(currentPlayer.display_name)}" required autocomplete="nickname" />
            </label>
            <label>Acerca de ti
              <textarea name="bio" rows="3" maxlength="500" placeholder="Cuéntale algo a la manada">${escapeHtml(currentPlayer.bio ?? "")}</textarea>
            </label>
            <p class="form-message" role="status"></p>
            <button class="button button-outline" type="submit">Guardar cambios</button>
          </form>
          <form class="avatar-upload-form" data-form="avatar">
            <label>Foto de perfil
              <input name="file" type="file" accept="image/png,image/jpeg,image/webp" required />
            </label>
            <small>PNG, JPG o WebP; máximo 2 MB.</small>
            <p class="form-message" role="status"></p>
            <button class="button button-quiet" type="submit">Subir imagen</button>
          </form>
        </section>
        <section class="content-panel" aria-labelledby="inventory-title">
          <div class="section-heading-row"><div><p class="section-kicker">Lo que has reunido</p><h2 id="inventory-title">Inventario</h2></div><a class="text-link" href="#/shop">Ir a la tienda ↗</a></div>
          ${inventoryItems(inventory, inventoryResult.status === "rejected" ? inventoryResult.reason : null)}
        </section>
      </div>

      <section class="content-panel" aria-labelledby="matches-title">
        <div class="section-heading-row"><div><p class="section-kicker">Tus últimas aventuras</p><h2 id="matches-title">Partidas recientes</h2></div></div>
        ${recentMatches(matches, matchesResult.status === "rejected" ? matchesResult.reason : null)}
      </section>

      <section class="content-panel" aria-labelledby="reports-title">
        <div class="section-heading-row"><div><p class="section-kicker">Seguimiento</p><h2 id="reports-title">Mis reportes</h2></div><a class="text-link" href="#/report">Informar un problema ↗</a></div>
        ${reportsList(reports, reportsResult.status === "rejected" ? reportsResult.reason : null)}
      </section>
    </section>
  `;
}
