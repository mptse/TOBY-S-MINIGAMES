import { storeApi, usersApi } from "../api";
import type { InventoryItem, StoreItem } from "../api";
import { assetUrl, emptyState, escapeHtml, errorText, formatNumber } from "../lib/view";
import { isPlayer } from "../session";
import type { SessionIdentity } from "../session";

const categoryNames: Record<string, string> = {
  avatar: "Avatares",
  frame: "Marcos",
  theme: "Temas",
  title: "Títulos",
};

function itemCard(item: StoreItem, ownedItems: Map<string, InventoryItem>, canBuy: boolean): string {
  const owned = ownedItems.get(item.item_id);
  const available = item.metadata?.available !== false;
  const iconPath = typeof item.metadata?.asset_path === "string" ? item.metadata.asset_path : "";
  const image = assetUrl(iconPath, item.categoria_slug === "avatar" ? "/assets/mascot_bubble.png" : "/assets/mascot_toby.png");
  return `
    <article class="store-item">
      <div class="store-item-art">
        <img src="${escapeHtml(image)}" data-fallback="/assets/mascot_toby.png" alt="" loading="lazy" />
        ${owned?.is_equiped ? `<span class="equipped-label">En uso</span>` : ""}
      </div>
      <div class="store-item-copy">
        <span class="item-category">${escapeHtml(categoryNames[item.categoria_slug] ?? item.categoria_slug)}</span>
        <h3>${escapeHtml(item.item_name)}</h3>
        <p>${escapeHtml(item.desc_item)}</p>
        <div class="store-item-bottom">
          <strong class="item-price"><span aria-hidden="true">🪙</span> ${formatNumber(item.price)}</strong>
          ${!available
            ? `<button class="button button-quiet" type="button" disabled>Próximamente</button>`
            : owned
            ? owned.is_equiped
              ? `<button class="button button-quiet" type="button" disabled>Equipado</button>`
              : item.categoria_slug === "avatar"
                ? `<button class="button button-outline" type="button" data-action="equip-item" data-item-id="${escapeHtml(item.item_id)}">Equipar</button>`
                : `<button class="button button-quiet" type="button" disabled>Próximamente</button>`
            : canBuy
              ? `<button class="button button-gold" type="button" data-action="buy-item" data-item-id="${escapeHtml(item.item_id)}">Canjear</button>`
              : `<a class="button button-outline" href="#/access">Iniciar sesión</a>`
          }
        </div>
      </div>
    </article>
  `;
}

export async function renderStore(identity: SessionIdentity | null, category = ""): Promise<string> {
  const itemsResponse = await storeApi.listItems(category || undefined);
  let ownedItems = new Map<string, InventoryItem>();
  let inventoryMessage = "";
  if (isPlayer(identity)) {
    try {
      const inventory = await usersApi.getMyInventory();
      ownedItems = new Map((inventory.items ?? []).map((item) => [item.item_id, item]));
    } catch (error) {
      inventoryMessage = `<p class="inline-note" role="status">No se pudo consultar tu inventario: ${escapeHtml(errorText(error))}</p>`;
    }
  }

  const items = itemsResponse.items ?? [];
  const categories = [...new Set(items.map((item) => item.categoria_slug))];
  return `
    <section class="page-section">
      <header class="store-heading">
        <div>
          <p class="section-kicker">Un pequeño premio para ti</p>
          <h1>La tienda de Toby</h1>
          <p>Canjea los TobyCoins de tu cuenta por artículos disponibles.</p>
        </div>
        <div class="wallet-panel">
          <span>Tu saldo</span>
          <strong>🪙 ${isPlayer(identity) ? formatNumber(identity.tobycoin) : "—"}</strong>
        </div>
      </header>
      <div class="filter-row">
        <a class="filter-chip ${category ? "" : "is-selected"}" href="#/shop">Todo</a>
        ${categories.map((slug) => `
          <a class="filter-chip ${category === slug ? "is-selected" : ""}" href="#/shop?category=${encodeURIComponent(slug)}">
            ${escapeHtml(categoryNames[slug] ?? slug)}
          </a>
        `).join("")}
      </div>
      ${inventoryMessage}
      ${items.length
        ? `<div class="store-grid">${items.map((item) => itemCard(item, ownedItems, isPlayer(identity))).join("")}</div>`
        : emptyState("La tienda está en pausa", "No hay artículos disponibles con este filtro.")}
      ${isPlayer(identity) ? "" : `<p class="inline-note">Inicia sesión con una cuenta para comprar artículos y guardarlos en tu inventario.</p>`}
    </section>
  `;
}
