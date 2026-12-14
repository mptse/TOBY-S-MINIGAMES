import { gamesApi, reviewsApi } from "../api";
import type { GameDetail, Review } from "../api";
import { assetUrl, emptyState, escapeHtml, errorText, formatDate, formatNumber, gameBundleProxyUrl } from "../lib/view";
import type { SessionIdentity } from "../session";
import { isPlayer } from "../session";

function reviewList(reviews: Review[], identity: SessionIdentity | null): string {
  if (!reviews.length) return emptyState("Sé la primera persona en opinar", "Tu reseña ayudará a otros jugadores a elegir.");
  return `
    <div class="review-list">
      ${reviews.map((review) => `
        <article class="review-entry">
          <div class="review-entry-heading">
            <div class="review-entry-author">
              <img src="${escapeHtml(assetUrl(review.avatar_path))}" data-fallback="/assets/mascot_toby.png" alt="" loading="lazy" />
              <strong>${escapeHtml(review.display_name)}</strong>
            </div>
            <span class="rating-stars" aria-label="${review.rating} de 5 estrellas">${"★".repeat(Math.max(0, Math.min(5, review.rating)))}</span>
          </div>
          <p>${escapeHtml(review.comment)}</p>
          <time datetime="${escapeHtml(review.created_at)}">${escapeHtml(formatDate(review.created_at))}</time>
          ${isPlayer(identity) && (identity.player_id === review.player_id || identity.role === "admin" || identity.role === "moderator")
            ? `<button class="button button-quiet review-delete-button" type="button" data-action="${identity.role === "admin" || identity.role === "moderator" ? "moderate-delete-review" : "delete-own-review"}" data-review-id="${escapeHtml(review.review_id)}">Eliminar reseña</button>`
            : ""}
        </article>
      `).join("")}
    </div>
  `;
}

function reviewForm(identity: SessionIdentity | null, slug: string, ownReview?: Review): string {
  if (!isPlayer(identity)) {
    return `<p class="inline-note">Inicia sesión con una cuenta para publicar una reseña. <a href="#/access">Entrar</a></p>`;
  }
  return `
    <form class="review-form" data-form="review" data-slug="${escapeHtml(slug)}" data-review-id="${escapeHtml(ownReview?.review_id ?? "")}">
      <label>Tu calificación
        <select name="rating" required>
          <option value="5" ${ownReview?.rating === 5 ? "selected" : ""}>5 — Me encantó</option>
          <option value="4" ${ownReview?.rating === 4 ? "selected" : ""}>4 — Me gustó</option>
          <option value="3" ${ownReview?.rating === 3 ? "selected" : ""}>3 — Estuvo bien</option>
          <option value="2" ${ownReview?.rating === 2 ? "selected" : ""}>2 — No fue para mí</option>
          <option value="1" ${ownReview?.rating === 1 ? "selected" : ""}>1 — No me gustó</option>
        </select>
      </label>
      <label>Tu reseña
        <textarea name="comment" rows="3" required maxlength="2000" placeholder="¿Qué te pareció este minijuego?">${escapeHtml(ownReview?.comment ?? "")}</textarea>
      </label>
      <p class="form-message" role="status"></p>
      <button class="button button-gold" type="submit">${ownReview ? "Guardar cambios" : "Publicar reseña"}</button>
    </form>
  `;
}

export async function renderGameDetail(
  slug: string,
  identity: SessionIdentity | null
): Promise<string> {
  const game = await gamesApi.getBySlug(slug);
  const reviewsResult = await Promise.allSettled([reviewsApi.listByGame(slug)]);
  const reviewsResponse = reviewsResult[0];
  const reviews = reviewsResponse.status === "fulfilled" ? reviewsResponse.value : null;
  const ownReview = isPlayer(identity)
    ? reviews?.reviews.find((review) => review.player_id === identity.player_id)
    : undefined;
  const safeBundle = gameBundleProxyUrl(game.bundle_url, game.name_slug);
  const bundleIsSafe = safeBundle.startsWith("http://") || safeBundle.startsWith("https://");

  return `
    <section class="page-section game-detail-page">
      <a class="text-back-link" href="#/games">← Volver a los minijuegos</a>
      <article class="detail-hero">
        <div class="detail-art">
          <img src="${escapeHtml(assetUrl(game.thumbnail_slug))}" data-fallback="/assets/mascot_toby.png" alt="" />
        </div>
        <div class="detail-copy">
          <p class="section-kicker">${game.is_active ? "Juego disponible" : "No disponible por ahora"}</p>
          <h1>${escapeHtml(game.name)}</h1>
          <p>${escapeHtml(game.description)}</p>
          <div class="detail-categories">
            ${(game.categories ?? []).map((category) => `<span class="filter-chip">${escapeHtml(category.name_category)}</span>`).join("")}
          </div>
          ${game.is_active && bundleIsSafe ? `
            <button class="button button-gold" type="button" data-action="launch-game" data-bundle-url="${escapeHtml(safeBundle)}" data-game-slug="${escapeHtml(game.name_slug)}">
              Jugar ahora <span aria-hidden="true">▶</span>
            </button>
            <p class="fine-print">La partida se ejecutará dentro de la plataforma y el puntaje se enviará de forma segura al servidor.</p>
          ` : `
            <button class="button button-disabled" type="button" disabled>${game.is_active ? "Juego aún no publicado" : "Juego no disponible"}</button>
          `}
        </div>
      </article>
      <section class="game-host-shell" id="game-host" aria-label="Minijuego" hidden>
        <div class="game-host-toolbar">
          <span id="game-host-status" role="status">Listo</span>
          <button class="button button-quiet" type="button" data-action="close-game">Cerrar juego</button>
        </div>
      </section>
      <section class="content-panel review-panel" aria-labelledby="reviews-title">
        <div class="section-heading-row">
          <div><p class="section-kicker">Opiniones de jugadores</p><h2 id="reviews-title">Reseñas</h2></div>
          ${reviews ? `<span class="review-summary"><b>${reviews.average_rating.toFixed(1)}</b> / 5 · ${formatNumber(reviews.total_count)} reseñas</span>` : ""}
        </div>
        ${reviews ? reviewForm(identity, game.name_slug, ownReview) + reviewList(reviews.reviews ?? [], identity) : `
          <div class="notice notice-error" role="status"><p>No se pudieron cargar las reseñas: ${escapeHtml(errorText(reviewsResult[0].status === "rejected" ? reviewsResult[0].reason : "Error desconocido"))}</p></div>
          <button class="button button-secondary" type="button" data-action="retry-page">Intentar de nuevo</button>
        `}
      </section>
    </section>
  `;
}
