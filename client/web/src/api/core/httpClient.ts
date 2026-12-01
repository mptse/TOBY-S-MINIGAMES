import type { ApiEnvelope } from "./types";

export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly details?: unknown;

  constructor(status: number, code: string, message: string, details?: unknown) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.code = code;
    this.details = details;
  }
}

export interface HttpClientConfig {
  baseUrl?: string;
  storageKey?: string;
  onUnauthorized?: () => void;
}

export interface RequestOptions {
  method?: "GET" | "POST" | "PATCH" | "PUT" | "DELETE";
  body?: unknown;
  auth?: boolean;
  headers?: Record<string, string>;
  signal?: AbortSignal;
}

const DEFAULT_BASE_URL = "http://localhost:8080/api/v1";
const DEFAULT_STORAGE_KEY = "tobys_jwt";

export class HttpClient {
  private baseUrl: string;
  private storageKey: string;
  private memoryToken = "";
  private onUnauthorized?: () => void;

  constructor(config: HttpClientConfig = {}) {
    this.baseUrl = (config.baseUrl ?? DEFAULT_BASE_URL).replace(/\/+$/, "");
    this.storageKey = config.storageKey ?? DEFAULT_STORAGE_KEY;
    this.onUnauthorized = config.onUnauthorized;
  }

  configure(config: HttpClientConfig): void {
    if (config.baseUrl !== undefined) {
      this.baseUrl = config.baseUrl.replace(/\/+$/, "");
    }
    if (config.storageKey !== undefined) {
      this.storageKey = config.storageKey;
    }
    if (config.onUnauthorized !== undefined) {
      this.onUnauthorized = config.onUnauthorized;
    }
  }

  getToken(): string {
    if (this.memoryToken) return this.memoryToken;
    if (typeof sessionStorage !== "undefined") {
      return sessionStorage.getItem(this.storageKey) ?? "";
    }
    return "";
  }

  setToken(token: string): void {
    this.memoryToken = token;
    if (typeof sessionStorage !== "undefined") {
      if (token) {
        sessionStorage.setItem(this.storageKey, token);
      } else {
        sessionStorage.removeItem(this.storageKey);
      }
    }
  }

  clearToken(): void {
    this.setToken("");
  }

  async request<T>(path: string, options: RequestOptions = {}): Promise<T> {
    const method = options.method ?? "GET";
    const headers: Record<string, string> = { ...(options.headers ?? {}) };

    if (options.auth) {
      const token = this.getToken();
      if (token) {
        headers["Authorization"] = `Bearer ${token}`;
      }
    }

    const fetchInit: RequestInit = {
      method,
      headers,
      signal: options.signal,
    };

    if (options.body !== undefined && method !== "GET") {
      if (options.body instanceof FormData) {
        fetchInit.body = options.body;
      } else {
        headers["Content-Type"] = headers["Content-Type"] ?? "application/json";
        fetchInit.body = JSON.stringify(options.body);
      }
    }

    let response: Response;
    try {
      response = await fetch(`${this.baseUrl}${path}`, fetchInit);
    } catch (err) {
      const message = err instanceof Error ? err.message : "Network request failed";
      throw new ApiError(0, "NETWORK_ERROR", message);
    }

    let envelope: ApiEnvelope<T> | null = null;
    try {
      envelope = (await response.json()) as ApiEnvelope<T>;
    } catch {
      throw new ApiError(response.status, "INVALID_JSON", "Server returned non-JSON response");
    }

    if (response.status === 401 && this.onUnauthorized) {
      this.onUnauthorized();
    }

    if (!response.ok || !envelope?.success) {
      const errPayload = envelope?.error;
      throw new ApiError(
        response.status,
        errPayload?.code ?? "HTTP_ERROR",
        errPayload?.message ?? envelope?.message ?? `Request failed with status ${response.status}`,
        errPayload?.details
      );
    }

    return envelope.data;
  }
}

export const httpClient = new HttpClient();
