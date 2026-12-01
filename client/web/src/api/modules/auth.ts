import { httpClient } from "../core/httpClient";
import type { AuthResponse, GuestAuthResponse } from "../core/types";

export interface RegisterInput {
  email: string;
  password: string;
  nickname: string;
}

export interface LoginInput {
  email: string;
  password: string;
}

export const authApi = {
  async register(input: RegisterInput): Promise<AuthResponse> {
    const data = await httpClient.request<AuthResponse>("/auth/register", {
      method: "POST",
      body: input,
    });
    if (data.token) httpClient.setToken(data.token);
    return data;
  },

  async login(input: LoginInput): Promise<AuthResponse> {
    const data = await httpClient.request<AuthResponse>("/auth/login", {
      method: "POST",
      body: input,
    });
    if (data.token) httpClient.setToken(data.token);
    return data;
  },

  async guest(nickname?: string): Promise<GuestAuthResponse> {
    const data = await httpClient.request<GuestAuthResponse>("/auth/guest", {
      method: "POST",
      body: nickname ? { nickname } : {},
    });
    if (data.token) httpClient.setToken(data.token);
    return data;
  },

  logout(): void {
    httpClient.clearToken();
  },
};
