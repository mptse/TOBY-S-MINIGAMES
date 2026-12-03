import { gamesApi, httpClient, rankingsApi } from "../api";
import type { RankingEntry } from "../api";
import { assetUrl, emptyState, escapeHtml, formatNumber } from "../lib/view";

export type RankingPeriod = "all" | "daily" | "weekly";

function rankingRow(entry: RankingEntry): string {
  const place = entry.position <= 3 ? ["🥇", "🥈", "🥉"][entry.position - 1] : `#${entry.position}`;
  return `
    <tr>
      <td class="rank-position">${place}</td>
      <td>
        <div class="ranking-player">
          <img src="${escapeHtml(assetUrl(entry.avatar_path))}" data-fallback="/assets/mascot_toby.png" alt="" loading="lazy" />
          <span>${escapeHtml(entry.display_name || entry.nickname)}</span>
        </div>
      </td>
      <td class="rank-score">${formatNumber(entry.score)}</td>
    </tr>
  `;
}

export async function renderRankings(gameSlug: string, period: RankingPeriod): Promise<string> {
  const gamesResponse = await gamesApi.list();
  const games = gamesResponse.games ?? [];
  const selectedGame = games.find((game) => game.name_slug === gameSlug);

  let rankings: RankingEntry[];
  if (gameSlug && selectedGame) {
    const response = await rankingsApi.getByGame(gameSlug, period, 20);
    rankings = response.rankings ?? [];
  } else {
    const params = new URLSearchParams({ period, limit: "20" });
    // The existing global wrapper targets /rankings/global; the backend route is /rankings.
    const response = await httpClient.request<{ rankings: RankingEntry[] }>(`/rankings?${params}`);
    rankings = response.rankings ?? [];
  }

  const tabs = [
    ["all", "Histórico"],
    ["daily", "Hoy"],
    ["weekly", "Esta semana"],
  ] as const;
  const gameOptions = [
    `<a class="filter-chip ${gameSlug ? "" : "is-selected"}" href="#/rankings?period=${period}">Clasificación general</a>`,
    ...games.map((game) => `
      <a class="filter-chip ${gameSlug === game.name_slug ? "is-selected" : ""}"
        href="#/rankings?game=${encodeURIComponent(game.name_slug)}&period=${period}">
        ${escapeHtml(game.name)}
      </a>
    `),
  ].join("");

  return `
    <section class="page-section">
      <header class="page-heading">
        <p class="section-kicker">La manada en acción</p>
        <h1>Clasificación</h1>
        <p>Récords registrados por la plataforma. Los puestos se actualizan con los resultados aceptados por el servidor.</p>
      </header>
      <div class="filter-row ranking-game-filters">${gameOptions}</div>
      <div class="period-tabs" role="group" aria-label="Periodo de clasificación">
        ${tabs.map(([value, label]) => `
          <a class="period-tab ${period === value ? "is-selected" : ""}"
            href="#/rankings?${gameSlug ? `game=${encodeURIComponent(gameSlug)}&` : ""}period=${value}">
            ${label}
          </a>
        `).join("")}
      </div>
      <section class="ranking-board" aria-label="Resultados de clasificación">
        ${rankings.length ? `
          <div class="table-scroll">
            <table class="data-table">
              <thead><tr><th scope="col">Puesto</th><th scope="col">Jugador</th><th class="align-right" scope="col">Puntuación</th></tr></thead>
              <tbody>${rankings.map(rankingRow).join("")}</tbody>
            </table>
          </div>
        ` : emptyState("Aún no hay posiciones", "Juega una partida para que aparezcan resultados en esta clasificación.")}
      </section>
    </section>
  `;
}
