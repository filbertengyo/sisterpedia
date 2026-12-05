import { useCallback, useEffect, useSyncExternalStore } from "react";
import { MAX_LINE_QUANTITY } from "./crypto/cart";
import { ShopError, type CartItem, type Catalog, type Shop } from "./types";
import { estimateBill, validateQuantity } from "./validate";

export type { CartItem };

function checkQuantity(quantity: number) {
  const v = validateQuantity(quantity, MAX_LINE_QUANTITY);
  if (!v.ok) throw new ShopError("invalid_input", v.message);
}

function withDiscount(productId: string, quantity: number, code: string | undefined): CartItem {
  return code && code !== "NONE" ? { productId, quantity, discountCode: code } : { productId, quantity };
}

/**
 * Adds a product. A product already in the cart gets the quantity added to
 * its line (and the discount, when one is given); a new product needs a free
 * line (at most `limit`).
 */
export function addLine(lines: readonly CartItem[], item: CartItem, limit: number): CartItem[] {
  if (typeof item.productId !== "string" || item.productId === "") {
    throw new ShopError("invalid_input", "productId is required");
  }
  checkQuantity(item.quantity);

  const next = [...lines];
  const i = next.findIndex((l) => l.productId === item.productId);
  if (i >= 0) {
    const quantity = next[i].quantity + item.quantity;
    if (quantity > MAX_LINE_QUANTITY) {
      throw new ShopError("invalid_input", `Kuantitas maksimal ${MAX_LINE_QUANTITY} per produk.`);
    }
    next[i] = withDiscount(item.productId, quantity, item.discountCode ?? next[i].discountCode);
  } else {
    if (next.length >= limit) {
      throw new ShopError("invalid_input", `Keranjang penuh: paling banyak ${limit} produk berbeda.`);
    }
    next.push(withDiscount(item.productId, item.quantity, item.discountCode));
  }
  return next;
}

function changeLine(lines: readonly CartItem[], productId: string, change: (l: CartItem) => CartItem): CartItem[] {
  const i = lines.findIndex((l) => l.productId === productId);
  if (i < 0) throw new ShopError("invalid_input", `product ${productId} is not in the cart`);
  const next = [...lines];
  next[i] = change(next[i]);
  return next;
}

/** Sets the quantity of a line (1..MAX_LINE_QUANTITY); use removeLine to take it out. */
export function setLineQuantity(lines: readonly CartItem[], productId: string, quantity: number): CartItem[] {
  checkQuantity(quantity);
  return changeLine(lines, productId, (l) => withDiscount(l.productId, quantity, l.discountCode));
}

/** Sets or clears ("" / undefined / "NONE") the discount of a line. */
export function setLineDiscount(lines: readonly CartItem[], productId: string, code: string | undefined): CartItem[] {
  return changeLine(lines, productId, (l) => withDiscount(l.productId, l.quantity, code));
}

export function removeLine(lines: readonly CartItem[], productId: string): CartItem[] {
  return lines.filter((l) => l.productId !== productId);
}

export interface CartEstimate {
  subtotal: number;
  total: number;
  unknown: string[];
}

/** Plaintext estimate of the cart from the public catalog. */
export function estimateCart(lines: readonly CartItem[], catalog: Catalog): CartEstimate {
  let subtotal = 0;
  let total = 0;
  const unknown: string[] = [];
  for (const line of lines) {
    const product = catalog.products.find((p) => p.product_id === line.productId);
    const discount = catalog.discounts.find((d) => d.code === (line.discountCode ?? "NONE"));
    if (!product || !discount) {
      unknown.push(line.productId);
      continue;
    }
    subtotal += product.base_price * line.quantity;
    total += estimateBill(product.base_price, line.quantity, discount.percent, discount.fixed);
  }
  return { subtotal, total, unknown };
}

const EMPTY: readonly CartItem[] = Object.freeze([]);

export interface CartStore {
  peek(userId: string): readonly CartItem[] | undefined;
  load(userId: string): Promise<readonly CartItem[]>;
  change(userId: string, edit: (lines: readonly CartItem[]) => CartItem[]): Promise<readonly CartItem[]>;
  clear(userId: string): Promise<void>;
  subscribe(listener: (userId: string) => void): () => void;
}

/** A cart store on top of the shop's getCart/saveCart (real shop or mock). */
export function createCartStore(shop: Pick<Shop, "getCart" | "saveCart">): CartStore {
  const carts = new Map<string, readonly CartItem[]>();
  const queues = new Map<string, Promise<unknown>>();
  const listeners = new Set<(userId: string) => void>();

  function set(userId: string, lines: CartItem[]): readonly CartItem[] {
    const frozen = Object.freeze(lines.map((l) => Object.freeze({ ...l })));
    carts.set(userId, frozen);
    for (const l of listeners) l(userId);
    return frozen;
  }

  function serialize<T>(userId: string, fn: () => Promise<T>): Promise<T> {
    const next = (queues.get(userId) ?? Promise.resolve()).then(fn, fn);
    const settled = next.catch(() => undefined);
    queues.set(userId, settled);
    void settled.then(() => {
      if (queues.get(userId) === settled) queues.delete(userId);
    });
    return next;
  }

  const store: CartStore = {
    peek: (userId) => carts.get(userId),

    load: (userId) => serialize(userId, async () => set(userId, await shop.getCart(userId))),

    change: (userId, edit) =>
      serialize(userId, async () => {
        const current = carts.get(userId) ?? (await shop.getCart(userId));
        return set(userId, await shop.saveCart(userId, edit(current)));
      }),

    async clear(userId) {
      await store.change(userId, () => []);
    },

    subscribe(listener) {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },
  };
  return store;
}

/**
 * The cart of `userId` for rendering (empty while no user is chosen or before
 * it is loaded); loads it whenever the user changes.
 */
export function useCart(store: CartStore, userId: string): readonly CartItem[] {
  const subscribe = useCallback((onChange: () => void) => store.subscribe(() => onChange()), [store]);
  const lines = useSyncExternalStore(
    subscribe,
    () => (userId ? (store.peek(userId) ?? EMPTY) : EMPTY),
    () => EMPTY,
  );
  useEffect(() => {
    if (userId) store.load(userId).catch(() => undefined); // no keys: stays empty
  }, [store, userId]);
  return lines;
}
