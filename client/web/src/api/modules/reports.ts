import { httpClient } from "../core/httpClient";
import type { Report } from "../core/types";

export interface CreateReportInput {
  game_slug?: string;
  description: string;
}

export const reportsApi = {
  create(input: CreateReportInput): Promise<Report> {
    return httpClient.request<Report>("/reports", {
      method: "POST",
      body: input,
      auth: true,
    });
  },
};
