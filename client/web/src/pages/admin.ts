import { adminApi, gamesApi } from "../api";
import type { Report, ReportStatus } from "../api";
import { assetUrl, emptyState, escapeHtml, errorText, formatDate } from "../lib/view";
import { isPlayer } from "../session";
import type { SessionIdentity } from "../session";

const reportStatusLabels: Record<ReportStatus, string> = {
  pending: "Pendiente",
  in_review: "En revisión",
  reviewed: "Revisado",
  resolved: "Resuelto",
  dismissed: "Descartado",
};

const reportStatuses = Object.keys(reportStatusLabels) as ReportStatus[];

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

function reportsSection(reports: Report[] | null, error: unknown): string {
  if (!reports) return `<div class="notice notice-error" role="alert"><p>No se pudieron cargar los reportes: ${escapeHtml(errorText(error))}</p></div>`;
  return reports.length
    ? `<div class="admin-report-list">${reports.map(reportRow).join("")}</div>`
    : emptyState("No hay reportes para revisar", "Los reportes nuevos aparecerán aquí.");
}

export async function renderAdmin(identity: SessionIdentity | null, status?: ReportStatus): Promise<string> {
  if (!isPlayer(identity) || !["admin", "moderator"].includes(identity.role)) {
    return `
      <section class="page-section narrow-page">
        <header class="page-heading"><p class="section-kicker">Área de equipo</p><h1>Administración</h1></header>
        ${emptyState("Acceso restringido", "Esta sección está disponible para moderadores y administradores.")}
      </section>
    `;
  }

  const [reportsResult, gamesResult] = await Promise.allSettled([
    adminApi.listReports(status),
    gamesApi.list(),
  ]);
  const reports = reportsResult.status === "fulfilled" ? reportsResult.value.reports ?? [] : null;
  const games = gamesResult.status === "fulfilled" ? gamesResult.value.games ?? [] : [];
  const canManageGames = identity.role === "admin";
  const statuses: ReportStatus[] = ["pending", "in_review", "reviewed", "resolved", "dismissed"];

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
              <option value="" ${!status ? "selected" : ""}>Todos</option>
              ${statuses.map((value) => `<option value="${value}" ${status === value ? "selected" : ""}>${reportStatusLabels[value]}</option>`).join("")}
            </select>
          </label>
        </div>
        ${reportsSection(reports, reportsResult.status === "rejected" ? reportsResult.reason : null)}
      </section>
      ${!canManageGames ? "" : `
        <section class="content-panel">
          <div class="section-heading-row"><div><p class="section-kicker">Catálogo</p><h2>Registrar un minijuego</h2></div></div>
          <form class="admin-game-form" data-form="admin-create-game">
            <label>Nombre<input name="name" required /></label>
            <label>Slug<input name="name_slug" required pattern="[a-z0-9-]+" placeholder="mi-minijuego" /></label>
            <label class="span-two">Descripción<textarea name="description" rows="2" required></textarea></label>
            <label class="span-two">Ruta o URL de miniatura<input name="thumbnail_slug" required placeholder="Debe corresponder a un recurso disponible" /></label>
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

        <section class="content-panel">
          <div class="section-heading-row"><div><p class="section-kicker">Control de acceso</p><h2>Actualizar rol</h2></div></div>
          <form class="role-form" data-form="admin-role">
            <label>ID del jugador<input name="player_id" required placeholder="UUID del jugador" /></label>
            <label>Nuevo rol
              <select name="role"><option value="player">Jugador</option><option value="moderator">Moderador</option><option value="admin">Administrador</option></select>
            </label>
            <p class="form-message span-two" role="status"></p>
            <button class="button button-outline" type="submit">Actualizar rol</button>
          </form>
        </section>
      `}
    </section>
  `;
}
