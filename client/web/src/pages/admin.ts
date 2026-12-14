import { adminApi, gamesApi } from "../api";
import type { AdminPlayer, AdminReview, PlayerRole, Report, ReportStatus } from "../api";
import { assetUrl, emptyState, escapeHtml, errorText, formatDate } from "../lib/view";
import { isPlayer } from "../session";
import type { SessionIdentity } from "../session";

const pageSize = 20;

export interface AdminPageFilters {
  status?: ReportStatus;
  reportOffset: number;
  playerSearch?: string;
  playerRole?: PlayerRole;
  playerOffset: number;
  reviewGameId?: number;
  reviewOffset: number;
}

const reportStatusLabels: Record<ReportStatus, string> = {
  pending: "Pendiente",
  in_review: "En revisión",
  reviewed: "Revisado",
  resolved: "Resuelto",
  dismissed: "Descartado",
};

const reportStatuses = Object.keys(reportStatusLabels) as ReportStatus[];
const playerRoleLabels: Record<PlayerRole, string> = {
  player: "Jugador",
  moderator: "Moderador",
  admin: "Administrador",
};
const playerRoles = Object.keys(playerRoleLabels) as PlayerRole[];

function reportRow(report: Report): string {
  return `
    <article class="admin-report">
      <div class="admin-report-copy">
        <span class="report-status status-${escapeHtml(report.status)}">${escapeHtml(reportStatusLabels[report.status])}</span>
        <p>${escapeHtml(report.description)}</p>
        <time>${escapeHtml(formatDate(report.created_at))}</time>
      </div>
      <form class="admin-status-form" data-form="admin-report-status">
        <input type="hidden" name="report_id" value="${escapeHtml(report.report_id)}" />
        <label class="visually-hidden" for="status-${escapeHtml(report.report_id)}">Cambiar estado del reporte</label>
        <select id="status-${escapeHtml(report.report_id)}" name="status">
          ${reportStatuses.map((status) => `<option value="${status}" ${status === report.status ? "selected" : ""}>${reportStatusLabels[status]}</option>`).join("")}
        </select>
        <button class="button button-quiet" type="submit">Actualizar</button>
      </form>
    </article>
  `;
}

function reportsSection(reports: Report[] | null, error: unknown, offset: number): string {
  if (!reports) return `<div class="notice notice-error" role="alert"><p>No se pudieron cargar los reportes: ${escapeHtml(errorText(error))}</p></div>`;
  if (!reports.length && offset === 0) return emptyState("No hay reportes para revisar", "Los reportes nuevos aparecerán aquí.");
  return `
    ${reports.length ? `<div class="admin-report-list">${reports.map(reportRow).join("")}</div>` : emptyState("No hay más reportes", "No quedan reportes en esta página.")}
    <nav class="admin-pagination" aria-label="Paginación de reportes">
      <button class="button button-quiet" type="button" data-action="admin-page" data-list="reports" data-offset="${Math.max(0, offset - pageSize)}" ${offset === 0 ? "disabled" : ""}>Anterior</button>
      <span>Reportes ${reports.length ? offset + 1 : 0}–${offset + reports.length}</span>
      <button class="button button-quiet" type="button" data-action="admin-page" data-list="reports" data-offset="${offset + pageSize}" ${reports.length < pageSize ? "disabled" : ""}>Siguiente</button>
    </nav>
  `;
}

function pageControls(list: "players" | "reviews", offset: number, total: number): string {
  const previous = Math.max(0, offset - pageSize);
  const next = offset + pageSize;
  return `
    <nav class="admin-pagination" aria-label="Paginación">
      <button class="button button-quiet" type="button" data-action="admin-page" data-list="${list}" data-offset="${previous}" ${offset === 0 ? "disabled" : ""}>Anterior</button>
      <span>Mostrando ${total === 0 ? 0 : offset + 1}–${Math.min(next, total)} de ${total}</span>
      <button class="button button-quiet" type="button" data-action="admin-page" data-list="${list}" data-offset="${next}" ${next >= total ? "disabled" : ""}>Siguiente</button>
    </nav>
  `;
}

function playerRow(player: AdminPlayer): string {
  const roleOptions = playerRoles
    .map((role) => `<option value="${role}" ${role === player.role ? "selected" : ""}>${playerRoleLabels[role]}</option>`)
    .join("");
  return `
    <article class="admin-player-row">
      <div class="admin-player-copy">
        <strong>${escapeHtml(player.display_name)}</strong>
        <span>@${escapeHtml(player.nickname)}</span>
        <small>${escapeHtml(player.player_id)}</small>
      </div>
      <form class="admin-player-role-form" data-form="admin-role">
        <input type="hidden" name="player_id" value="${escapeHtml(player.player_id)}" />
        <label>
          <span class="visually-hidden">Rol de ${escapeHtml(player.display_name)}</span>
          <select name="role">${roleOptions}</select>
        </label>
        <button class="button button-quiet" type="submit">Guardar rol</button>
      </form>
    </article>
  `;
}

function playersSection(
  players: AdminPlayer[] | null,
  total: number,
  offset: number,
  error: unknown,
  search: string,
  role?: PlayerRole
): string {
  return `
    <section class="content-panel">
      <div class="section-heading-row">
        <div><p class="section-kicker">Cuentas y permisos</p><h2>Jugadores</h2></div>
      </div>
      <form class="admin-filter-form" data-form="admin-player-filter">
        <label>Buscar por nombre o nickname
          <input type="search" name="search" maxlength="100" value="${escapeHtml(search)}" />
        </label>
        <label>Rol
          <select name="role">
            <option value="">Todos</option>
            ${playerRoles.map((value) => `<option value="${value}" ${role === value ? "selected" : ""}>${playerRoleLabels[value]}</option>`).join("")}
          </select>
        </label>
        <button class="button button-outline" type="submit">Filtrar</button>
      </form>
      ${players === null
        ? `<div class="notice notice-error" role="alert"><p>No se pudieron cargar los jugadores: ${escapeHtml(errorText(error))}</p></div>`
        : players.length
          ? `<div class="admin-player-list">${players.map(playerRow).join("")}</div>${pageControls("players", offset, total)}`
          : `${emptyState("No se encontraron jugadores", "Prueba con otros filtros.")}${offset > 0 ? pageControls("players", offset, total) : ""}`
      }
    </section>
  `;
}

function reviewRow(review: AdminReview): string {
  return `
    <article class="admin-review">
      <div class="admin-review-copy">
        <div class="admin-review-heading">
          <strong>${escapeHtml(review.game_name)}</strong>
          <span class="rating-stars" aria-label="${review.rating} de 5 estrellas">${"★".repeat(review.rating)}${"☆".repeat(5 - review.rating)}</span>
        </div>
        <p>${escapeHtml(review.comment || "Sin comentario")}</p>
        <small>Por ${escapeHtml(review.display_name)} (@${escapeHtml(review.nickname)}) · ${escapeHtml(formatDate(review.created_at))}</small>
        <small>Juego: ${escapeHtml(review.game_slug)} · ID ${review.game_id}</small>
        <small>ID de reseña: ${escapeHtml(review.review_id)}</small>
      </div>
      <button class="button button-danger" type="button" data-action="moderate-delete-review" data-review-id="${escapeHtml(review.review_id)}">Eliminar reseña</button>
    </article>
  `;
}

function reviewsSection(
  reviews: AdminReview[] | null,
  total: number,
  offset: number,
  error: unknown,
  gameId?: number
): string {
  return `
    <section class="content-panel">
      <div class="section-heading-row">
        <div><p class="section-kicker">Contenido de la comunidad</p><h2>Reseñas</h2></div>
      </div>
      <form class="admin-filter-form" data-form="admin-review-filter">
        <label>Filtrar por ID de juego
          <input type="number" name="game_id" min="1" step="1" value="${gameId ?? ""}" placeholder="Todos los juegos" />
        </label>
        <button class="button button-outline" type="submit">Filtrar</button>
      </form>
      ${reviews === null
        ? `<div class="notice notice-error" role="alert"><p>No se pudieron cargar las reseñas: ${escapeHtml(errorText(error))}</p></div>`
        : reviews.length
          ? `<div class="admin-review-list">${reviews.map(reviewRow).join("")}</div>${pageControls("reviews", offset, total)}`
          : `${emptyState("No hay reseñas para mostrar", "Las reseñas disponibles aparecerán aquí.")}${offset > 0 ? pageControls("reviews", offset, total) : ""}`
      }
    </section>
  `;
}

export async function renderAdmin(identity: SessionIdentity | null, filters: AdminPageFilters): Promise<string> {
  if (!isPlayer(identity) || !["admin", "moderator"].includes(identity.role)) {
    return `
      <section class="page-section narrow-page">
        <header class="page-heading"><p class="section-kicker">Área de equipo</p><h1>Administración</h1></header>
        ${emptyState("Acceso restringido", "Esta sección está disponible para moderadores y administradores.")}
      </section>
    `;
  }

  const canManageGames = identity.role === "admin";
  const [reportsResult, playersResult, reviewsResult, gamesResult] = await Promise.allSettled([
    adminApi.listReports(filters.status, pageSize, filters.reportOffset),
    canManageGames
      ? adminApi.listPlayers({
          search: filters.playerSearch,
          role: filters.playerRole,
          limit: pageSize,
          offset: filters.playerOffset,
        })
      : Promise.resolve(null),
    adminApi.listReviews({
      gameId: filters.reviewGameId,
      limit: pageSize,
      offset: filters.reviewOffset,
    }),
    canManageGames ? gamesApi.list() : Promise.resolve({ games: [] }),
  ]);
  const reports = reportsResult.status === "fulfilled" ? reportsResult.value.reports ?? [] : null;
  const players = playersResult.status === "fulfilled" ? playersResult.value?.players ?? [] : null;
  const reviews = reviewsResult.status === "fulfilled" ? reviewsResult.value.reviews : null;
  const games = gamesResult.status === "fulfilled" ? gamesResult.value.games ?? [] : [];
  const reportStatuses: ReportStatus[] = ["pending", "in_review", "reviewed", "resolved", "dismissed"];

  return `
    <section class="page-section admin-page">
      <header class="page-heading">
        <p class="section-kicker">Herramientas de moderación</p>
        <h1>Administración</h1>
        <p>Las acciones se validan en el servidor según tu rol.</p>
      </header>
      <section class="content-panel">
        <div class="section-heading-row">
          <div><p class="section-kicker">Atención de la comunidad</p><h2>Reportes</h2></div>
          <label class="compact-filter">Estado
            <select id="report-status-filter" data-action="report-filter">
              <option value="" ${!filters.status ? "selected" : ""}>Todos</option>
              ${reportStatuses.map((value) => `<option value="${value}" ${filters.status === value ? "selected" : ""}>${reportStatusLabels[value]}</option>`).join("")}
            </select>
          </label>
        </div>
        ${reportsSection(reports, reportsResult.status === "rejected" ? reportsResult.reason : null, filters.reportOffset)}
      </section>
      ${!canManageGames ? "" : playersSection(
        players,
        playersResult.status === "fulfilled" ? playersResult.value?.total_count ?? 0 : 0,
        filters.playerOffset,
        playersResult.status === "rejected" ? playersResult.reason : null,
        filters.playerSearch ?? "",
        filters.playerRole
      )}
      ${reviewsSection(
        reviews,
        reviewsResult.status === "fulfilled" ? reviewsResult.value.total_count : 0,
        filters.reviewOffset,
        reviewsResult.status === "rejected" ? reviewsResult.reason : null,
        filters.reviewGameId
      )}
      ${!canManageGames ? "" : `
        <section class="content-panel">
          <div class="section-heading-row"><div><p class="section-kicker">Catálogo</p><h2>Registrar un minijuego</h2></div></div>
          <form class="admin-game-form" data-form="admin-create-game">
            <label>Nombre (máximo 150 caracteres)<input name="name" required maxlength="300" /></label>
            <label>Slug<input name="name_slug" required maxlength="150" pattern="[a-z0-9]+(-[a-z0-9]+)*" placeholder="mi-minijuego" /></label>
            <label class="span-two">Descripción (máximo 1000 caracteres)<textarea name="description" rows="2" required maxlength="2000"></textarea></label>
            <label class="span-two">Ruta o URL de miniatura<input name="thumbnail_slug" required data-max-bytes="500" placeholder="Debe corresponder a un recurso disponible (máximo 500 bytes)" /></label>
            <label class="checkbox-label"><input type="checkbox" name="is_active" checked /> Publicar como disponible</label>
            <p class="form-message span-two" role="status"></p>
            <button class="button button-gold" type="submit">Crear juego</button>
          </form>
          <p class="fine-print">La carga de archivos respeta los límites y formatos que aplica el backend. El frontend no activa permisos administrativos por sí mismo.</p>
        </section>

        <section class="content-panel">
          <div class="section-heading-row"><div><p class="section-kicker">Recursos publicados</p><h2>Juegos disponibles</h2></div></div>
          ${gamesResult.status === "rejected"
            ? `<div class="notice notice-error" role="alert"><p>No se pudo cargar el catálogo: ${escapeHtml(errorText(gamesResult.reason))}</p></div>`
            : games.length ? `
              <div class="admin-game-list">
                ${games.map((game) => `
                  <article class="admin-game-row">
                    <img src="${escapeHtml(assetUrl(game.thumbnail_slug))}" data-fallback="/assets/mascot_toby.png" alt="" />
                    <div class="admin-game-copy"><strong>${escapeHtml(game.name)}</strong><small>${escapeHtml(game.name_slug)}</small></div>
                    <span class="availability-label">${game.is_active ? "Disponible" : "Inactivo"}</span>
                    <form class="admin-upload-form" data-form="admin-thumbnail" data-slug="${escapeHtml(game.name_slug)}">
                      <label>Miniatura<input type="file" name="file" accept="image/png,image/jpeg,image/webp" required /></label>
                      <button class="button button-quiet" type="submit">Subir</button>
                      <p class="form-message" role="status"></p>
                    </form>
                    <form class="admin-upload-form" data-form="admin-bundle" data-slug="${escapeHtml(game.name_slug)}">
                      <label>Paquete ZIP<input type="file" name="file" accept=".zip,application/zip" required /></label>
                      <button class="button button-quiet" type="submit">Publicar</button>
                      <p class="form-message" role="status"></p>
                    </form>
                    <form class="admin-toggle-form" data-form="admin-game-state" data-slug="${escapeHtml(game.name_slug)}">
                      <label><input type="checkbox" name="is_active" ${game.is_active ? "checked" : ""} /> Disponible</label>
                      <button class="button button-quiet" type="submit">Guardar</button>
                    </form>
                  </article>
                `).join("")}
              </div>
            ` : emptyState("No hay juegos para administrar", "Cuando haya juegos activos en el catálogo, aparecerán aquí.")
          }
        </section>
      `}
    </section>
  `;
}
