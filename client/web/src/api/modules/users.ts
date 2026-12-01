import { httpClient } from "../core/httpClient";
import type {
  EquipResponse,
  GameProfile,
  InventoryItem,
  MatchRecord,
  Player,
  Report,
} from "../core/types";

export interface UpdateProfileInput {
  nickname?: string;
  bio?: string;
  avatar_path?: string;
}

export const usersApi = {
  getMe(): Promise<Player> {
    return httpClient.request<Player>("/users/me", { auth: true });
  },

  updateMe(input: UpdateProfileInput): Promise<Player> {
    return httpClient.request<Player>("/users/me", {
      method: "PATCH",
      body: input,
      auth: true,
    });
  },

  uploadAvatar(file: File | Blob): Promise<Player> {
    const form = new FormData();
    form.append("file", file);
    return httpClient.request<Player>("/users/me/avatar", {
      method: "POST",
      body: form,
      auth: true,
    });
  },

  getMyGameProfile(slug: string): Promise<GameProfile> {
    return httpClient.request<GameProfile>(`/users/me/games/${encodeURIComponent(slug)}`, {
      auth: true,
    });
  },

  getMyMatches(): Promise<{ matches: MatchRecord[] }> {
    return httpClient.request<{ matches: MatchRecord[] }>("/users/me/matches", { auth: true });
  },

  getMyInventory(): Promise<{ items: InventoryItem[] }> {
    return httpClient.request<{ items: InventoryItem[] }>("/users/me/inventory", { auth: true });
  },

  equipItem(itemId: string, equip = true): Promise<EquipResponse> {
    return httpClient.request<EquipResponse>(
      `/users/me/inventory/${encodeURIComponent(itemId)}/equip`,
      {
        method: "PATCH",
        body: { equip },
        auth: true,
      }
    );
  },

  getMyReports(): Promise<{ reports: Report[] }> {
    return httpClient.request<{ reports: Report[] }>("/users/me/reports", { auth: true });
  },
};
