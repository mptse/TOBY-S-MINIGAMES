import "./config";
import "./styles.css";
import { authApi, httpClient, adminApi, reportsApi, reviewsApi, storeApi, usersApi } from "./api";
import type { PlayerRole, ReportStatus } from "./api";
import { renderAccess } from "./pages/access";
import { renderAdmin } from "./pages/admin";
import type { AdminPageFilters } from "./pages/admin";
import { renderCatalog } from "./pages/catalog";
import { renderGameDetail } from "./pages/game-detail";
import { renderProfile } from "./pages/profile";
import { renderRankings, type RankingPeriod } from "./pages/rankings";
import { renderReport } from "./pages/report";
import { renderStore } from "./pages/store";
import { clearSession, getSession, isPlayer, restoreSession, setGuestSession, setPlayerSession } from "./session";
import type { GuestIdentity } from "./session";
import { assetUrl, errorText, formatNumber, imageFallbacks, pageError } from "./lib/view";
import {
  isMusicEnabled,
  isSoundEnabled,
  playClickSound,
  setMusicEnabled,
  setSoundEnabled,
  startBackgroundMusic,
  stopBackgroundMusic,
} from "./lib/sound";
import { API_BASE_URL } from "./config";
import { closeGameHost, launchGameHost } from "./lib/game-host";

function getAppRoot(): HTMLElement {
  const root = document.querySelector<HTMLElement>("#app");
  if (!root) throw new Error("Missing #app application root");
  return root;
}

const app = getAppRoot();

type Route = { page: string; slug: string; query: URLSearchParams };
const allowedReportStatuses: ReportStatus[] = ["pending", "in_review", "reviewed", "resolved", "dismissed"];
let toastTimer: number | undefined;

function routeFromHash(): Route {
  const hash = window.location.hash.replace(/^#\/?/, "");
  const [path = "games", query = ""] = hash.split("?");
  const parts = path.split("/").filter(Boolean);
  return {
    page: parts[0] || "games",
    slug: parts[1] ? decodeURIComponent(parts[1]) : "",
    query: new URLSearchParams(query),
  };
}

function navigate(path: string): void {
  const next = `#/${path.replace(/^\/+/, "")}`;
  if (window.location.hash === next) void renderRoute();
  else window.location.hash = next;
}

function navigateAdminQuery(updates: Record<string, string | null>): void {
  const query = routeFromHash().query;
  Object.entries(updates).forEach(([key, value]) => {
    if (value === null || value === "") query.delete(key);
    else query.set(key, value);
  });
  const serialized = query.toString();
  navigate(`admin${serialized ? `?${serialized}` : ""}`);
}

function parseNonNegativeInteger(value: string | null): number {
  if (!value || !/^\d+$/.test(value)) return 0;
  const parsed = Number(value);
  return Number.isSafeInteger(parsed) ? parsed : 0;
}

function updateHeader(): void {
  const identity = getSession();
  const name = document.querySelector<HTMLElement>("#header-account-name");
  const avatar = document.querySelector<HTMLImageElement>("#header-avatar");
  const coins = document.querySelector<HTMLElement>("#header-coins");
  const account = document.querySelector<HTMLAnchorElement>("#header-account");

  if (name) name.textContent = identity ? identity.display_name : "Entrar";
  if (account) account.href = identity ? "#/profile" : "#/access";
  if (avatar) avatar.src = identity && isPlayer(identity) ? assetUrl(identity.avatar_path) : "/assets/mascot_toby.png";
  if (coins) coins.textContent = identity && isPlayer(identity) ? formatNumber(identity.tobycoin) : "—";

  document.querySelectorAll<HTMLAnchorElement>("[data-nav]").forEach((link) => {
    const active = link.dataset.nav === routeFromHash().page;
    link.classList.toggle("is-current", active);
    if (active) link.setAttribute("aria-current", "page");
    else link.removeAttribute("aria-current");
  });

  const canModerate = isPlayer(identity) && (identity.role === "admin" || identity.role === "moderator");
  document.querySelectorAll<HTMLElement>(".admin-nav-link").forEach((link) => {
    link.hidden = !canModerate;
  });

  document.querySelectorAll<HTMLElement>(".logout-button, .mobile-logout-button").forEach((button) => {
    button.hidden = identity === null;
  });
}

function updateSoundControls(): void {
  const enabled = isSoundEnabled();
  document.querySelectorAll<HTMLButtonElement>('[data-action="toggle-sound"]').forEach((button) => {
    const icon = button.querySelector<HTMLElement>("[data-sound-icon]");
    const label = button.querySelector<HTMLElement>("[data-sound-label]");
    if (icon) icon.textContent = enabled ? "🔊" : "🔇";
    if (label) label.textContent = enabled ? "Sonido activado" : "Sonido desactivado";
    button.setAttribute("aria-label", enabled ? "Silenciar sonidos" : "Activar sonidos");
    button.setAttribute("aria-pressed", String(enabled));
  });
}

function updateMusicControls(): void {
  const enabled = isMusicEnabled();
  document.querySelectorAll<HTMLButtonElement>('[data-action="toggle-music"]').forEach((button) => {
    const icon = button.querySelector<HTMLElement>("[data-music-icon]");
    const label = button.querySelector<HTMLElement>("[data-music-label]");
    if (icon) icon.textContent = enabled ? "♫" : "♪";
    if (label) label.textContent = enabled ? "Música activada" : "Música desactivada";
    button.setAttribute("aria-label", enabled ? "Pausar música ambiental" : "Activar música ambiental");
    button.setAttribute("aria-pressed", String(enabled));
  });
}

function showToast(message: string, kind: "success" | "error" | "info" = "info"): void {
  const region = document.querySelector<HTMLElement>("#toast-region");
  if (!region) return;
  region.replaceChildren();
  const toast = document.createElement("div");
  toast.className = `toast toast-${kind}`;
  toast.setAttribute("role", kind === "error" ? "alert" : "status");
  toast.textContent = message;
  region.append(toast);
  if (toastTimer) window.clearTimeout(toastTimer);
  toastTimer = window.setTimeout(() => toast.remove(), 4800);
}

function setFormMessage(form: HTMLFormElement, message: string, isError = false): void {
  const target = form.querySelector<HTMLElement>(".form-message");
  if (!target) {
    showToast(message, isError ? "error" : "success");
    return;
  }
  target.textContent = message;
  target.classList.toggle("is-error", isError);
  target.classList.toggle("is-success", !isError && Boolean(message));
  target.setAttribute("role", isError ? "alert" : "status");
}

function setBusy(form: HTMLFormElement, busy: boolean): void {
  const button = form.querySelector<HTMLButtonElement>('button[type="submit"]');
  if (!button) return;
  if (busy) {
    button.dataset.originalText = button.textContent ?? "";
    button.textContent = "Guardando…";
    button.disabled = true;
  } else {
    button.textContent = button.dataset.originalText ?? button.textContent;
    button.disabled = false;
  }
}

function field(form: HTMLFormElement, name: string): string {
  return String(new FormData(form).get(name) ?? "").trim();
}

async function submitForm(form: HTMLFormElement): Promise<void> {
  const formType = form.dataset.form;
  setFormMessage(form, "");
  setBusy(form, true);

  try {
    if (formType === "access") {
      const email = field(form, "email");
      const password = String(new FormData(form).get("password") ?? "");
      if (form.dataset.mode === "register") {
        const result = await authApi.register({ email, password, nickname: field(form, "nickname") });
        setPlayerSession(result.player);
        showToast(`¡Bienvenido a la manada, ${result.player.display_name}!`, "success");
      } else {
        const result = await authApi.login({ email, password });
        setPlayerSession(result.player);
        showToast(`¡Qué bueno verte, ${result.player.display_name}!`, "success");
      }
      updateHeader();
      navigate("games");
      return;
    }

    if (formType === "profile") {
      const result = await usersApi.updateMe({
        nickname: field(form, "nickname"),
        bio: field(form, "bio"),
      });
      setPlayerSession(result);
      updateHeader();
      setFormMessage(form, "Perfil actualizado.");
      showToast("Guardamos los cambios de tu perfil.", "success");
      await renderRoute();
      return;
    }

    if (formType === "avatar") {
      const file = new FormData(form).get("file");
      if (!(file instanceof File)) throw new Error("Selecciona una imagen antes de continuar.");
      if (!["image/png", "image/jpeg", "image/webp"].includes(file.type)) {
        throw new Error("Elige una imagen PNG, JPG o WebP.");
      }
      if (file.size > 2 * 1024 * 1024) throw new Error("La imagen debe pesar 2 MB o menos.");
      const result = await usersApi.uploadAvatar(file);
      setPlayerSession(result);
      updateHeader();
      showToast("Actualizamos tu foto de perfil.", "success");
      await renderRoute();
      return;
    }

    if (formType === "review") {
      const slug = form.dataset.slug ?? "";
      const input = { rating: Number(field(form, "rating")), comment: field(form, "comment") };
      if (form.dataset.reviewId) {
        await reviewsApi.update(form.dataset.reviewId, input);
        showToast("Actualizamos tu reseña.", "success");
      } else {
        await reviewsApi.create(slug, input);
        showToast("Tu reseña ya está publicada.", "success");
      }
      await renderRoute();
      return;
    }

    if (formType === "report") {
      const gameSlug = field(form, "game_slug");
      await reportsApi.create({
        ...(gameSlug ? { game_slug: gameSlug } : {}),
        description: field(form, "description"),
      });
      showToast("Recibimos tu reporte. Gracias por ayudarnos.", "success");
      navigate("profile");
      return;
    }

    if (formType === "admin-player-filter") {
      navigateAdminQuery({
        player_search: field(form, "search"),
        player_role: field(form, "role"),
        player_offset: "0",
      });
      return;
    }

    if (formType === "admin-review-filter") {
      navigateAdminQuery({
        game_id: field(form, "game_id"),
        review_offset: "0",
      });
      return;
    }

    if (formType === "admin-create-game") {
      await adminApi.createGame({
        name: field(form, "name"),
        name_slug: field(form, "name_slug"),
        description: field(form, "description"),
        thumbnail_slug: field(form, "thumbnail_slug"),
        is_active: new FormData(form).has("is_active"),
      });
      showToast("Añadimos el juego al catálogo.", "success");
      await renderRoute();
      return;
    }

    if (formType === "admin-game-state") {
      await adminApi.updateGame(form.dataset.slug ?? "", { is_active: new FormData(form).has("is_active") });
      showToast("Actualizamos la disponibilidad del juego.", "success");
      await renderRoute();
      return;
    }

    if (formType === "admin-thumbnail" || formType === "admin-bundle") {
      const file = new FormData(form).get("file");
      if (!(file instanceof File)) throw new Error("Selecciona un archivo.");
      const slug = form.dataset.slug ?? "";
      if (formType === "admin-thumbnail") {
        if (file.size > 2 * 1024 * 1024) throw new Error("La miniatura debe pesar 2 MB o menos.");
        if (!["image/png", "image/jpeg", "image/webp"].includes(file.type)) {
          throw new Error("La miniatura debe ser PNG, JPG o WebP.");
        }
        await adminApi.uploadGameThumbnail(slug, file);
        showToast("Miniatura cargada correctamente.", "success");
      } else {
        if (file.size > 5 * 1024 * 1024) throw new Error("El paquete ZIP debe pesar 5 MB o menos.");
        if (!file.name.toLocaleLowerCase().endsWith(".zip")) throw new Error("Selecciona un archivo .zip.");
        await adminApi.uploadGameBundle(slug, file);
        showToast("Paquete del juego publicado.", "success");
      }
      await renderRoute();
      return;
    }

    if (formType === "admin-role") {
      const role = field(form, "role") as PlayerRole;
      await adminApi.updatePlayerRole(field(form, "player_id"), role);
      showToast("Actualizamos el rol del jugador.", "success");
      await renderRoute();
      return;
    }

    if (formType === "admin-report-status") {
      const status = field(form, "status") as ReportStatus;
      await adminApi.updateReportStatus(field(form, "report_id"), status);
      showToast("Actualizamos el estado del reporte.", "success");
      await renderRoute();
    }
  } catch (error) {
    const message = errorText(error);
    setFormMessage(form, message, true);
    showToast(message, "error");
  } finally {
    setBusy(form, false);
  }
}

async function handleClick(event: MouseEvent): Promise<void> {
  const target = event.target;
  if (!(target instanceof Element)) return;
  const clickable = target.closest<HTMLElement>("a, button, [role='button']");
  if (clickable && !clickable.matches(":disabled") && clickable.getAttribute("aria-disabled") !== "true") {
    playClickSound();
  }
  const control = target.closest<HTMLElement>("[data-action]");
  if (isMusicEnabled() && control?.dataset.action !== "toggle-music") startBackgroundMusic();
  if (!control) return;
  const action = control.dataset.action;

  if (action === "admin-page") {
    const list = control.dataset.list;
    const offset = control.dataset.offset;
    if ((list === "players" || list === "reviews" || list === "reports") && offset !== undefined) {
      navigateAdminQuery({ [`${list === "players" ? "player" : list === "reviews" ? "review" : "report"}_offset`]: offset });
    }
    return;
  }

  if (action === "toggle-music") {
    const enabled = !isMusicEnabled();
    setMusicEnabled(enabled);
    updateMusicControls();
    if (enabled) startBackgroundMusic();
    else stopBackgroundMusic();
    return;
  }

  if (action === "toggle-sound") {
    const enabled = !isSoundEnabled();
    setSoundEnabled(enabled);
    updateSoundControls();
    if (enabled) playClickSound();
    return;
  }

  if (action === "toggle-menu") {
    const menu = document.querySelector<HTMLElement>("#mobile-nav");
    const button = control as HTMLButtonElement;
    if (menu) {
      menu.hidden = !menu.hidden;
      button.setAttribute("aria-expanded", String(!menu.hidden));
      button.setAttribute("aria-label", menu.hidden ? "Abrir menú" : "Cerrar menú");
    }
    return;
  }

  if (action === "retry-page") {
    await renderRoute();
    return;
  }

  if (action === "launch-game") {
    if (!getSession()) {
      showToast("Inicia sesión o explora como invitado para jugar.", "info");
      navigate("access");
      return;
    }
    try {
      await launchGameHost({
        bundleUrl: control.dataset.bundleUrl ?? "",
        gameSlug: control.dataset.gameSlug ?? "",
        identity: getSession(),
      });
      document.querySelector<HTMLElement>("#game-host")?.scrollIntoView({ behavior: "smooth", block: "start" });
    } catch (error) {
      showToast(errorText(error), "error");
    }
    return;
  }

  if (action === "close-game") {
    closeGameHost();
    return;
  }

  if (action === "delete-own-review") {
    if (!window.confirm("¿Quieres eliminar tu reseña?")) return;
    try {
      await reviewsApi.remove(control.dataset.reviewId ?? "");
      showToast("Eliminamos tu reseña.", "success");
      await renderRoute();
    } catch (error) {
      showToast(errorText(error), "error");
    }
    return;
  }

  if (action === "moderate-delete-review") {
    if (!window.confirm("¿Quieres eliminar esta reseña por moderación?")) return;
    try {
      await adminApi.deleteReview(control.dataset.reviewId ?? "");
      showToast("Eliminamos la reseña.", "success");
      await renderRoute();
    } catch (error) {
      showToast(errorText(error), "error");
    }
    return;
  }

  if (action === "guest-login") {
    try {
      const result = await authApi.guest();
      setGuestSession(result.guest);
      updateHeader();
      showToast(`Puedes explorar como ${result.guest.display_name}.`, "info");
      navigate("games");
    } catch (error) {
      showToast(errorText(error), "error");
    }
    return;
  }

  if (action === "logout") {
    clearSession();
    updateHeader();
    showToast("Cerraste tu sesión.", "info");
    navigate("games");
    return;
  }

  if (action === "buy-item") {
    const identity = getSession();
    if (!isPlayer(identity)) {
      showToast("Inicia sesión con una cuenta para comprar artículos.", "info");
      navigate("access");
      return;
    }
    const itemId = control.dataset.itemId ?? "";
    const itemName = control.dataset.itemName ?? "este artículo";
    if (!window.confirm(`¿Quieres canjear ${itemName}? La compra se confirmará con el servidor.`)) return;
    control.setAttribute("aria-busy", "true");
    (control as HTMLButtonElement).disabled = true;
    try {
      const result = await storeApi.purchase(itemId);
      setPlayerSession({ ...identity, tobycoin: result.remaining_tobycoin });
      updateHeader();
      showToast(`Canjeaste ${result.item_name}.`, "success");
      await renderRoute();
    } catch (error) {
      showToast(errorText(error), "error");
      (control as HTMLButtonElement).disabled = false;
      control.removeAttribute("aria-busy");
    }
    return;
  }

  if (action === "equip-item") {
    const identity = getSession();
    if (!isPlayer(identity)) {
      showToast("Inicia sesión para equipar artículos.", "info");
      navigate("access");
      return;
    }
    (control as HTMLButtonElement).disabled = true;
    try {
      const result = await usersApi.equipItem(control.dataset.itemId ?? "", true);
      setPlayerSession({ ...identity, avatar_path: result.avatar_path ?? identity.avatar_path });
      updateHeader();
      showToast("Equipaste el artículo.", "success");
      await renderRoute();
    } catch (error) {
      showToast(errorText(error), "error");
      (control as HTMLButtonElement).disabled = false;
    }
  }
}

async function renderRoute(): Promise<void> {
  closeGameHost();
  const route = routeFromHash();
  const mobileNav = document.querySelector<HTMLElement>("#mobile-nav");
  if (mobileNav) mobileNav.hidden = true;
  const menuButton = document.querySelector<HTMLButtonElement>(".mobile-menu-button");
  menuButton?.setAttribute("aria-expanded", "false");
  updateHeader();
  app.innerHTML = `<div class="page-loading" role="status">Cargando…</div>`;

  try {
    let markup: string;
    switch (route.page) {
      case "games":
        markup = await renderCatalog(getSession(), route.query.get("category") ?? "");
        break;
      case "access":
        markup = renderAccess(route.query.get("mode") === "register" ? "register" : "login");
        break;
      case "game":
        markup = await renderGameDetail(route.slug, getSession());
        break;
      case "rankings": {
        const candidate = route.query.get("period");
        const period: RankingPeriod = candidate === "daily" || candidate === "weekly" ? candidate : "all";
        markup = await renderRankings(route.query.get("game") ?? "", period);
        break;
      }
      case "shop":
        markup = await renderStore(getSession(), route.query.get("category") ?? "");
        break;
      case "profile":
        markup = await renderProfile(getSession());
        break;
      case "report":
        markup = await renderReport(getSession());
        break;
      case "admin": {
        const candidate = route.query.get("status");
        const status = allowedReportStatuses.includes(candidate as ReportStatus) ? candidate as ReportStatus : undefined;
        const roleCandidate = route.query.get("player_role");
        const playerRole: PlayerRole | undefined = ["player", "moderator", "admin"].includes(roleCandidate ?? "")
          ? roleCandidate as PlayerRole
          : undefined;
        const rawGameId = route.query.get("game_id");
        const gameId = rawGameId && /^[1-9]\d*$/.test(rawGameId) ? Number(rawGameId) : undefined;
        const filters: AdminPageFilters = {
          status,
          reportOffset: parseNonNegativeInteger(route.query.get("report_offset")),
          playerSearch: route.query.get("player_search") ?? "",
          playerRole,
          playerOffset: parseNonNegativeInteger(route.query.get("player_offset")),
          reviewGameId: gameId,
          reviewOffset: parseNonNegativeInteger(route.query.get("review_offset")),
        };
        markup = await renderAdmin(getSession(), filters);
        break;
      }
      default:
        navigate("games");
        return;
    }
    app.innerHTML = markup;
    imageFallbacks(app);
    app.focus({ preventScroll: true });
  } catch (error) {
    app.innerHTML = pageError(errorText(error));
  }
}

function updateAdminGameFormValidity(form: HTMLFormElement): void {
  const name = form.elements.namedItem("name");
  if (name instanceof HTMLInputElement) {
    const length = Array.from(name.value.trim()).length;
    name.setCustomValidity(length === 0 ? "Escribe el nombre del minijuego." : length > 150 ? "El nombre admite máximo 150 caracteres." : "");
  }

  const description = form.elements.namedItem("description");
  if (description instanceof HTMLTextAreaElement) {
    const length = Array.from(description.value.trim()).length;
    description.setCustomValidity(length === 0 ? "Escribe una descripción." : length > 1000 ? "La descripción admite máximo 1000 caracteres." : "");
  }

  const thumbnail = form.elements.namedItem("thumbnail_slug");
  if (thumbnail instanceof HTMLInputElement) {
    const value = thumbnail.value.trim();
    const bytes = new TextEncoder().encode(value).length;
    const maxBytes = Number(thumbnail.dataset.maxBytes);
    thumbnail.setCustomValidity(
      value.length === 0
        ? "Escribe la ruta de la miniatura."
        : !Number.isSafeInteger(maxBytes) || maxBytes < 1 || bytes > maxBytes
          ? `La ruta de miniatura admite máximo ${maxBytes} bytes.`
          : ""
    );
  }
}

document.addEventListener("click", (event) => void handleClick(event));
document.addEventListener("submit", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLFormElement) || !target.dataset.form) return;
  if (target.dataset.form === "admin-create-game") {
    updateAdminGameFormValidity(target);
    if (!target.reportValidity()) {
      event.preventDefault();
      return;
    }
  }
  event.preventDefault();
  void submitForm(target);
});
document.addEventListener("input", (event) => {
  const target = event.target;
  if (!(target instanceof HTMLInputElement)) return;
  if (target.form?.dataset.form === "admin-create-game") {
    updateAdminGameFormValidity(target.form);
  }
  if (target.id !== "game-search") return;
  const query = target.value.trim().toLocaleLowerCase();
  const cards = [...document.querySelectorAll<HTMLElement>(".game-card")];
  let visibleCount = 0;
  cards.forEach((card) => {
    const visible = (card.dataset.search ?? "").includes(query);
    card.hidden = !visible;
    if (visible) visibleCount += 1;
  });
  const empty = document.querySelector<HTMLElement>("#search-empty");
  if (empty) empty.hidden = visibleCount > 0 || cards.length === 0;
});
document.addEventListener("change", (event) => {
  const target = event.target;
  if (target instanceof HTMLSelectElement && target.id === "report-status-filter") {
    navigateAdminQuery({ status: target.value, report_offset: "0" });
  }
});
window.addEventListener("hashchange", () => void renderRoute());
window.addEventListener("keydown", (event) => {
  if (event.key !== "/" || event.ctrlKey || event.metaKey || event.altKey) return;
  const target = event.target;
  if (target instanceof HTMLInputElement || target instanceof HTMLTextAreaElement) return;
  const search = document.querySelector<HTMLInputElement>("#game-search");
  if (search) {
    event.preventDefault();
    search.focus();
  }
});

httpClient.configure({
  baseUrl: API_BASE_URL,
  onUnauthorized: () => {
    clearSession();
    updateHeader();
    showToast("Tu sesión venció. Inicia sesión para continuar.", "info");
  },
});

async function startApp(): Promise<void> {
  try {
    await restoreSession();
  } catch (error) {
    showToast(`No pudimos validar tu sesión: ${errorText(error)}`, "error");
  }
  updateSoundControls();
  updateMusicControls();
  updateHeader();
  await renderRoute();
}

void startApp();
