import { httpClient } from "../core/httpClient";
import type { RecordScoreResponse } from "../core/types";

export interface RecordScoreInput {
  game_slug: string;
  game_mode?: string;
  score: number;
  game_data?: Record<string, unknown>;
}

export const scoresApi = {
  record(input: RecordScoreInput): Promise<RecordScoreResponse> {
    return httpClient.request<RecordScoreResponse>("/scores", {
      method: "POST",
      body: input,
      auth: true,
    });
  },
};
