// Single GUI-facing API. All CKKS work happens in the crypto worker
// (lib/crypto/*); this module only picks the real shop or the mock and
// offers a tiny public-data client (catalog, health) for the main thread.
import { createCartStore, type CartStore } from "./cart";
import { createMockShop } from "./mock";
import { createShop } from "./shop";
import { API_BASE_URL } from "./crypto/shop/config";
import type { Catalog, Shop } from "./types";

export const SERVER_API = API_BASE_URL;
export const MOCK = process.env.NEXT_PUBLIC_MOCK === "1" || process.env.NEXT_PUBLIC_MOCK === "true";

let shop: Shop | null = null;

/** Returns the shop (created lazily, browser only). */
export function getShop(): Shop {
  if (!shop) {
    shop = MOCK ? createMockShop() : createShop({ serverApi: SERVER_API });
  }
  return shop;
}

let cartStore: CartStore | null = null;

/** The carts of the users of this browser, stored through the shop (with each user's keys). */
export function getCartStore(): CartStore {
  if (!cartStore) cartStore = createCartStore(getShop());
  return cartStore;
}

/** Public, non-sensitive server endpoints callable from the main thread. */
export const serverApi = {
  async health(): Promise<boolean> {
    if (MOCK) return true;
    try {
      const r = await fetch(`${SERVER_API}/healthz`, { cache: "no-store" });
      return r.ok;
    } catch {
      return false;
    }
  },
  async getCatalog(): Promise<Catalog> {
    if (MOCK) return getShop().getCatalog();
    const r = await fetch(`${SERVER_API}/catalog`, { cache: "no-store" });
    if (!r.ok) throw new Error(`catalog: HTTP ${r.status}`);
    return (await r.json()) as Catalog;
  },
};
