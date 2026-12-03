import { gamesApi } from "../api";
import type { GameSummary } from "../api";
import { assetUrl, emptyState, errorText, escapeHtml, formatNumber } from "../lib/view";
import type { SessionIdentity } from "../session";

type CatalogCategory = { category_slug: string; name_category: string };

function withRequestTimeout<T>(request: Promise<T>): Promise<T> {
  return new Promise((resolve, reject) => {
    const timer = window.setTimeout(
      () => reject(new Error("El servidor tardó demasiado en responder. Intenta de nuevo.")),
      8000
    );
    request.then(
      (value) => {
        window.clearTimeout(timer);
        resolve(value);
      },
      (error: unknown) => {
        window.clearTimeout(timer);
        reject(error);
      }
    );
  });
}

function gameCard(game: GameSummary): string {
  return `
    <article class="game-card" data-search="${escapeHtml(`${game.name} ${game.description}`.toLocaleLowerCase())}">
      <a class="game-art" href="#/game/${encodeURIComponent(game.name_slug)}" aria-label="Ver detalles de ${escapeHtml(game.name)}">
        <img src="${escapeHtml(assetUrl(game.thumbnail_slug, "/assets/mascot_toby.png"))}" data-fallback="/assets/mascot_toby.png" alt="" loading="lazy" />
        <span class="game-art-shine" aria-hidden="true"></span>
      </a>
      <div class="game-card-copy">
        <div class="game-card-heading">
          <h3><a href="#/game/${encodeURIComponent(game.name_slug)}">${escapeHtml(game.name)}</a></h3>
          <span class="availability-dot ${game.is_active ? "" : "is-off"}" aria-label="${game.is_active ? "Disponible" : "No disponible"}"></span>
        </div>
        <p>${escapeHtml(game.description)}</p>
        <div class="game-card-footer">
          <span>${game.is_active ? "Listo para descubrir" : "No disponible por ahora"}</span>
          <a class="text-link" href="#/game/${encodeURIComponent(game.name_slug)}">Ver juego <span aria-hidden="true">↗</span></a>
        </div>
      </div>
    </article>
  `;
}

export async function renderCatalog(
  identity: SessionIdentity | null,
  categorySlug = ""
): Promise<string> {
  const [gameResult, categoryResult] = await Promise.allSettled([
    withRequestTimeout(gamesApi.list(categorySlug || undefined)),
    withRequestTimeout(gamesApi.listCategories()),
  ]);
  const gamesAvailable = gameResult.status === "fulfilled";
  const categoriesAvailable = categoryResult.status === "fulfilled";
  const games = gamesAvailable ? gameResult.value.games ?? [] : [];
  const categories = categoriesAvailable ? categoryResult.value.categories ?? [] : [];
  const categoryButtons = [
    `<a class="filter-chip ${categorySlug ? "" : "is-selected"}" href="#/games">Todos</a>`,
    ...categories.map((category: CatalogCategory) => `
      <a class="filter-chip ${categorySlug === category.category_slug ? "is-selected" : ""}"
        href="#/games?category=${encodeURIComponent(category.category_slug)}">
        ${escapeHtml(category.name_category)}
      </a>
    `),
  ].join("");

  const cards = !gamesAvailable
    ? `<div class="notice notice-error catalog-load-error" role="alert"><span class="notice-icon" aria-hidden="true">!</span><div><h2>No pudimos cargar los minijuegos</h2><p>${escapeHtml(errorText(gameResult.status === "rejected" ? gameResult.reason : null))}</p><button class="button button-secondary" type="button" data-action="retry-page">Intentar de nuevo</button></div></div>`
    : games.length
      ? games.map(gameCard).join("")
      : emptyState(
        "El patio está tranquilo",
        categorySlug ? "Todavía no hay minijuegos en esta categoría." : "Aún no hay minijuegos publicados. Vuelve pronto para conocer a la manada."
      );

  return `
    <section class="home-page">
      <div class="hero-panel">
        <div class="hero-copy">
          <p class="hero-kicker"><span aria-hidden="true">✦</span> Un mundo pequeño, grandes aventuras</p>
          <h1>Encuentra tu próxima <em>partida favorita.</em></h1>
          <p class="hero-description">Minijuegos rápidos para compartir un buen rato con Toby y su manada.</p>
          <div class="hero-actions">
            <a class="button button-gold" href="#catalog">Explorar juegos <span aria-hidden="true">↓</span></a>
            ${identity ? `<a class="button button-outline" href="#/profile">Ver mi perfil</a>` : `<a class="button button-outline" href="#/access?mode=register">Crear cuenta</a>`}
          </div>
          <div class="hero-footnote"><span class="paw-mark" aria-hidden="true">🐾</span> Sin descargas. Solo elige y juega.</div>
        </div>
        <div class="hero-illustration">
          <div class="hero-orbit hero-orbit-one"></div>
          <div class="hero-orbit hero-orbit-two"></div>
          <img src="/assets/mascots_banner.png" alt="Toby, Luna y sus amigos en una aventura" />
          <span class="hero-sticker">¡Hola,<br />manada!</span>
        </div>
      </div>

      <section class="catalog-section" id="catalog" aria-labelledby="catalog-title">
        <div class="section-heading-row">
          <div>
            <p class="section-kicker">Elige tu aventura</p>
            <h2 id="catalog-title">Minijuegos <span class="heading-count">${gamesAvailable ? formatNumber(games.length) : "—"}</span></h2>
          </div>
          <label class="search-field">
            <span aria-hidden="true">⌕</span>
            <span class="visually-hidden">Buscar minijuego</span>
            <input id="game-search" type="search" placeholder="Buscar un juego…" autocomplete="off" />
            <kbd>/</kbd>
          </label>
        </div>
        <div class="filter-row" aria-label="Filtrar por categoría">${categoryButtons}</div>
        ${categoriesAvailable ? "" : `<p class="inline-note" role="status">No se pudieron cargar las categorías: ${escapeHtml(errorText(categoryResult.status === "rejected" ? categoryResult.reason : null))}</p>`}
        <p class="search-empty" id="search-empty" hidden>No encontramos juegos con ese nombre. Prueba otra búsqueda.</p>
        <div class="game-grid" id="game-grid">${cards}</div>
      </section>

      ${identity ? "" : `
        <aside class="join-strip">
          <img src="/assets/mascot_bubble.png" alt="" loading="lazy" />
          <div><h2>¿Quieres guardar tus récords?</h2><p>Crea una cuenta para conservar tu progreso y participar en las clasificaciones.</p></div>
          <a class="button button-outline" href="#/access?mode=register">Unirme a la manada</a>
        </aside>
      `}
    </section>
  `;
}
