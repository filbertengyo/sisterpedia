import { assertUserId } from "../protocol";
import type { CartLine } from "../cart";
import { rpc } from "./rpc";

/** The cart of a user of this browser */
export async function getCart(userId: string): Promise<CartLine[]> {
  assertUserId(userId);
  return rpc("getCart", userId);
}

/** Replaces the cart; the worker checks it against the user's profile. Returns what was stored. */
export async function saveCart(userId: string, lines: CartLine[]): Promise<CartLine[]> {
  assertUserId(userId);
  return rpc("saveCart", userId, lines);
}
