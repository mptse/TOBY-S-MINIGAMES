import { httpClient } from "../core/httpClient";
import type { Category, GameDetail, GameSummary } from "../core/types";

export const gamesApi = {
  list(categorySlug?: string): Promise<{ games: GameSummary[] }> {
    const qs = categorySlug ? `?category=${encodeURIComponent(categorySlug)}` : "";
    return httpClient.request<{ games: GameSummary[] }>(`/games${qs}`);
  },

  getBySlug(slug: string): Promise<GameDetail> {
    return httpClient.request<GameDetail>(`/games/${encodeURIComponent(slug)}`);
  },

  listCategories(): Promise<{ categories: Category[] }> {
    return httpClient.request<{ categories: Category[] }>("/categories");
  },
};
