import { httpClient } from "./api";

export const API_BASE_URL =
  import.meta.env.VITE_API_BASE_URL?.trim() || "http://localhost:8080/api/v1";

export const API_ORIGIN = new URL(API_BASE_URL).origin;

httpClient.configure({ baseUrl: API_BASE_URL });
