import { httpClient } from "../core/httpClient";
import type { RankingEntry } from "../core/types";

export const rankingsApi = {
  getGlobal(limit?: number): Promise<{ rankings: RankingEntry[] }> {
    const qs = limit ? `?limit=${encodeURIComponent(limit)}` : "";
    return httpClient.request<{ rankings: RankingEntry[] }>(`/rankings/global${qs}`);
  },

  getByGame(slug: string, period?: "daily" | "weekly" | "all", limit?: number): Promise<{ rankings: RankingEntry[] }> {
    const params = new URLSearchParams();
    if (period) params.set("period", period);
    if (limit) params.set("limit", String(limit));
    const qs = params.toString() ? `?${params.toString()}` : "";
    return httpClient.request<{ rankings: RankingEntry[] }>(
      `/rankings/${encodeURIComponent(slug)}${qs}`
    );
  },
};
