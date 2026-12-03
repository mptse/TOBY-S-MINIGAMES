import { gamesApi } from "../api";
import { emptyState, escapeHtml } from "../lib/view";
import type { SessionIdentity } from "../session";
import { isPlayer } from "../session";

export async function renderReport(identity: SessionIdentity | null): Promise<string> {
  if (!isPlayer(identity)) {
    return `
      <section class="page-section narrow-page">
        <header class="page-heading"><p class="section-kicker">Ayúdanos a mejorar</p><h1>Informar un problema</h1></header>
        ${emptyState("Necesitas una cuenta", "Inicia sesión para enviar un reporte y consultar su estado.", `<a class="button button-gold" href="#/access">Iniciar sesión</a>`)}
      </section>
    `;
  }
  const { games } = await gamesApi.list();
  return `
    <section class="page-section narrow-page">
      <header class="page-heading"><p class="section-kicker">Ayúdanos a mejorar</p><h1>Informar un problema</h1><p>Cuéntanos qué ocurrió. El equipo podrá revisar tu reporte.</p></header>
      <form class="content-panel stack-form" data-form="report">
        <label>Minijuego relacionado
          <select name="game_slug">
            <option value="">Plataforma en general</option>
            ${(games ?? []).map((game) => `<option value="${escapeHtml(game.name_slug)}">${escapeHtml(game.name)}</option>`).join("")}
          </select>
        </label>
        <label>¿Qué pasó?
          <textarea name="description" rows="6" required maxlength="4000" placeholder="Describe el problema con el mayor detalle posible."></textarea>
        </label>
        <p class="form-message" role="status"></p>
        <button class="button button-gold" type="submit">Enviar reporte</button>
      </form>
    </section>
  `;
}
