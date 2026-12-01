import { httpClient } from "../core/httpClient";
import type { GameDetail, Player, PlayerRole, Report, ReportStatus } from "../core/types";

export interface CreateGameInput {
  name: string;
  name_slug: string;
  description: string;
  thumbnail_slug: string;
  is_active?: boolean;
}

export interface UpdateGameInput {
  name?: string;
  description?: string;
  thumbnail_slug?: string;
  is_active?: boolean;
}

export const adminApi = {
  updatePlayerRole(playerId: string, role: PlayerRole): Promise<Player> {
    return httpClient.request<Player>(`/admin/players/${encodeURIComponent(playerId)}/role`, {
      method: "PATCH",
      body: { role },
      auth: true,
    });
  },

  createGame(input: CreateGameInput): Promise<GameDetail> {
    return httpClient.request<GameDetail>("/admin/games", {
      method: "POST",
      body: input,
      auth: true,
    });
  },

  updateGame(slug: string, input: UpdateGameInput): Promise<GameDetail> {
    return httpClient.request<GameDetail>(`/admin/games/${encodeURIComponent(slug)}`, {
      method: "PATCH",
      body: input,
      auth: true,
    });
  },

  uploadGameThumbnail(slug: string, file: File | Blob): Promise<GameDetail> {
    const form = new FormData();
    form.append("file", file);
    return httpClient.request<GameDetail>(
      `/admin/games/${encodeURIComponent(slug)}/thumbnail`,
      {
        method: "POST",
        body: form,
        auth: true,
      }
    );
  },

  uploadGameBundle(slug: string, zipFile: File | Blob): Promise<GameDetail> {
    const form = new FormData();
    form.append("file", zipFile);
    return httpClient.request<GameDetail>(
      `/admin/games/${encodeURIComponent(slug)}/bundle`,
      {
        method: "POST",
        body: form,
        auth: true,
      }
    );
  },

  listReports(status?: ReportStatus): Promise<{ reports: Report[] }> {
    const qs = status ? `?status=${encodeURIComponent(status)}` : "";
    return httpClient.request<{ reports: Report[] }>(`/admin/reports${qs}`, { auth: true });
  },

  updateReportStatus(reportId: string, status: ReportStatus): Promise<Report> {
    return httpClient.request<Report>(`/admin/reports/${encodeURIComponent(reportId)}/status`, {
      method: "PATCH",
      body: { status },
      auth: true,
    });
  },

  deleteReview(reviewId: string): Promise<null> {
    return httpClient.request<null>(`/admin/reviews/${encodeURIComponent(reviewId)}`, {
      method: "DELETE",
      auth: true,
    });
  },
};
