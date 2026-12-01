import { httpClient } from "../core/httpClient";
import type { GameReviewsResponse, Review } from "../core/types";

export interface CreateReviewInput {
  rating: number;
  comment: string;
}

export interface UpdateReviewInput {
  rating?: number;
  comment?: string;
}

export const reviewsApi = {
  listByGame(slug: string): Promise<GameReviewsResponse> {
    return httpClient.request<GameReviewsResponse>(`/games/${encodeURIComponent(slug)}/reviews`);
  },

  create(slug: string, input: CreateReviewInput): Promise<Review> {
    return httpClient.request<Review>(`/games/${encodeURIComponent(slug)}/reviews`, {
      method: "POST",
      body: input,
      auth: true,
    });
  },

  update(reviewId: string, input: UpdateReviewInput): Promise<Review> {
    return httpClient.request<Review>(`/reviews/${encodeURIComponent(reviewId)}`, {
      method: "PATCH",
      body: input,
      auth: true,
    });
  },

  remove(reviewId: string): Promise<null> {
    return httpClient.request<null>(`/reviews/${encodeURIComponent(reviewId)}`, {
      method: "DELETE",
      auth: true,
    });
  },
};
