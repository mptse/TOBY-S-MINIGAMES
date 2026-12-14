import { API_ORIGIN, STORAGE_BASE_URL } from "../config";
import { ApiError } from "../api";

const STORAGE_PATH_PREFIXES = ["avatars/", "games/", "store/"];

export function escapeHtml(value: unknown): string {
  return String(value ?? "").replace(/[&<>"']/g, (character) => {
    const entities: Record<string, string> = {
      "&": "&amp;",
      "<": "&lt;",
      ">": "&gt;",
      '"': "&quot;",
      "'": "&#39;",
    };
    return entities[character] ?? character;
  });
}

export function formatNumber(value: number | null | undefined): string {
  return new Intl.NumberFormat("es-CO").format(value ?? 0);
}

export function formatDate(value: string): string {
  const date = new Date(value);
  return Number.isNaN(date.getTime())
    ? "Fecha no disponible"
    : new Intl.DateTimeFormat("es-CO", { dateStyle: "medium" }).format(date);
}

export function assetUrl(path: string | null | undefined, fallback = "/assets/mascot_toby.png"): string {
  if (!path?.trim()) return fallback;
  const value = path.trim();
  if (/^(https?:|data:|blob:)/i.test(value)) return value;

  const relative = value.replace(/^\/+/, "");
  if (STORAGE_PATH_PREFIXES.some((prefix) => relative.startsWith(prefix))) {
    return `${STORAGE_BASE_URL}/${relative}`;
  }

  try {
    const url = new URL(value, `${API_ORIGIN}/`);
    return url.protocol === "http:" || url.protocol === "https:" ? url.href : fallback;
  } catch {
    return fallback;
  }
}

export function gameBundleProxyUrl(bundleUrl: string | null | undefined, gameSlug: string): string {
  if (!bundleUrl?.trim() || !gameSlug) return "";

  let url: URL;
  try {
    url = new URL(bundleUrl.trim(), `${API_ORIGIN}/`);
  } catch {
    return "";
  }
  if (url.protocol !== "http:" && url.protocol !== "https:") return "";

  const marker = `/games/${gameSlug}/`;
  const markerIndex = url.pathname.indexOf(marker);
  if (markerIndex < 0) return "";

  let segments: string[];
  try {
    segments = url.pathname.slice(markerIndex + 1).split("/").map(decodeURIComponent);
  } catch {
    return "";
  }
  if (
    segments.length < 4 ||
    segments[0] !== "games" ||
    segments[1] !== gameSlug ||
    !/^v-[0-9]+$/.test(segments[2]) ||
    segments[segments.length - 1] !== "index.html" ||
    segments.some((segment) => !segment || segment === "." || segment === ".." || /[\\/:]/.test(segment))
  ) {
    return "";
  }

  const encodedPath = segments.map(encodeURIComponent).join("/");
  return `${API_ORIGIN}/game-bundles/${encodedPath}`;
}

export function errorText(error: unknown): string {
  if (error instanceof ApiError) {
    if (error.status === 0) return "No se pudo conectar con el servidor. Revisa tu conexión e inténtalo de nuevo.";
    if (error.status === 401) return "Tu sesión ya no está activa. Inicia sesión para continuar.";
    if (error.status === 403) return "Tu cuenta no tiene permiso para realizar esta acción.";
    return error.message || "El servidor no pudo completar la solicitud.";
  }
  if (error instanceof Error) return error.message;
  return "Ocurrió un error inesperado.";
}

export function pageError(message: string, retryAction = "retry-page"): string {
  return `
    <section class="notice notice-error" role="alert">
      <span class="notice-icon" aria-hidden="true">!</span>
      <div>
        <h2>No pudimos cargar esta sección</h2>
        <p>${escapeHtml(message)}</p>
        <button class="button button-secondary" type="button" data-action="${retryAction}">Intentar de nuevo</button>
      </div>
    </section>
  `;
}

export function emptyState(title: string, message: string, action?: string): string {
  return `
    <div class="empty-state">
      <img src="/assets/mascot_bubble.png" alt="" />
      <h3>${escapeHtml(title)}</h3>
      <p>${escapeHtml(message)}</p>
      ${action ?? ""}
    </div>
  `;
}

export function imageFallbacks(root: ParentNode): void {
  root.querySelectorAll<HTMLImageElement>("img[data-fallback]").forEach((image) => {
    image.addEventListener(
      "error",
      () => {
        image.src = image.dataset.fallback ?? "/assets/mascot_toby.png";
      },
      { once: true }
    );
  });
}
