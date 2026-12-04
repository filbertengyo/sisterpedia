// Cart lines as stored with a user's keys (worker keystore) and as the GUI
// edits them. Shared by the worker, which checks every cart it saves, and the
// main thread. No DOM, no storage here.

import { ShopError } from "./protocol";

/** One cart line: a product, its quantity and its own discount. */
export interface CartLine {
  productId: string;
  quantity: number;
  discountCode?: string;
}

/** Largest quantity of one line (the same bound as a single purchase in the GUI). */
export const MAX_LINE_QUANTITY = 1000;

function lineProblem(raw: unknown): string | null {
  if (typeof raw !== "object" || raw === null) return "is not an object";
  const { productId, quantity, discountCode } = raw as Record<string, unknown>;
  if (typeof productId !== "string" || productId === "") return "has no productId";
  if (typeof quantity !== "number" || !Number.isInteger(quantity) || quantity < 1 || quantity > MAX_LINE_QUANTITY) {
    return `quantity must be an integer from 1 to ${MAX_LINE_QUANTITY}`;
  }
  if (discountCode !== undefined && (typeof discountCode !== "string" || discountCode === "")) {
    return "has an invalid discountCode";
  }
  return null;
}

function copyLine(raw: CartLine): CartLine {
  const { productId, quantity, discountCode } = raw;
  return discountCode && discountCode !== "NONE" ? { productId, quantity, discountCode } : { productId, quantity };
}

/**
 * Checks a cart before it is saved: every line well formed, each product at
 * most once (the server rejects a repeated product), at most `limit` lines.
 * Throws invalid_input naming the first problem.
 */
export function checkCartLines(raw: unknown, limit: number): CartLine[] {
  if (!Array.isArray(raw)) throw new ShopError("invalid_input", "the cart must be a list of lines");
  if (raw.length > limit) throw new ShopError("invalid_input", `the cart holds at most ${limit} products, got ${raw.length}`);
  const seen = new Set<string>();
  return raw.map((line, i) => {
    const problem = lineProblem(line);
    if (problem) throw new ShopError("invalid_input", `cart line ${i} ${problem}`);
    const copy = copyLine(line as CartLine);
    if (seen.has(copy.productId)) throw new ShopError("invalid_input", `cart line ${i}: product ${copy.productId} is already in the cart`);
    seen.add(copy.productId);
    return copy;
  });
}

/** Reads a stored cart leniently: no cart is empty, bad or repeated lines are dropped. */
export function readCartLines(raw: unknown): CartLine[] {
  if (!Array.isArray(raw)) return [];
  const seen = new Set<string>();
  const lines: CartLine[] = [];
  for (const line of raw) {
    if (lineProblem(line)) continue;
    const copy = copyLine(line as CartLine);
    if (seen.has(copy.productId)) continue;
    seen.add(copy.productId);
    lines.push(copy);
  }
  return lines;
}
