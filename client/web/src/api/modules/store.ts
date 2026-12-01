import { httpClient } from "../core/httpClient";
import type { PurchaseResponse, StoreItem } from "../core/types";

export const storeApi = {
  listItems(categorySlug?: string): Promise<{ items: StoreItem[] }> {
    const qs = categorySlug ? `?category=${encodeURIComponent(categorySlug)}` : "";
    return httpClient.request<{ items: StoreItem[] }>(`/store/items${qs}`);
  },

  purchase(itemId: string): Promise<PurchaseResponse> {
    return httpClient.request<PurchaseResponse>("/store/purchase", {
      method: "POST",
      body: { item_id: itemId },
      auth: true,
    });
  },
};
