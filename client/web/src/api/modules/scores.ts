import { httpClient } from "../core/httpClient";
import type { MatchSessionResponse, RecordScoreResponse } from "../core/types";

export interface RecordScoreInput {
  game_slug: string;
  game_mode?: string;
  score: number;
  duration_seconds: number;
  game_data?: Record<string, unknown>;
  match_token: string;
  client_match_id: string;
}

export interface StartMatchSessionInput {
  game_slug: string;
  game_mode?: string;
}

export const scoresApi = {
  startSession(input: StartMatchSessionInput): Promise<MatchSessionResponse> {
    return httpClient.request<MatchSessionResponse>("/scores/sessions", {
      method: "POST",
      body: input,
      auth: true,
    });
  },

  record(input: RecordScoreInput): Promise<RecordScoreResponse> {
    return httpClient.request<RecordScoreResponse>("/scores", {
      method: "POST",
      body: input,
      auth: true,
    });
  },
};
