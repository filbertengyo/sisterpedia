import type { CartLine } from "./cart";
export type ShopErrorCode =
  | "invalid_input"
  | "value_out_of_range"
  | "keys_not_found"
  | "keys_corrupt"
  | "keys_mismatch"
  | "user_exists_locally"
  // Forwarded from the server
  | "account_not_found"
  | "account_exists"
  | "product_not_found"
  | "discount_not_found"
  | "evaluation_failed"
  | "invalid_payload"
  | "context_mismatch"
  | "invalid_json"
  | "secret_key_rejected"
  | "payload_too_large"
  | "server_unreachable"
  // Anything unexpected
  | "internal_error";

export class ShopError extends Error {
  readonly code: ShopErrorCode;

  constructor(code: ShopErrorCode, message: string) {
    super(message);
    this.name = "ShopError";
    this.code = code;
  }
}

export const USER_ID_PATTERN = /^[a-z0-9_-]{3,32}$/;

export function assertUserId(userId: unknown): asserts userId is string {
  if (typeof userId !== "string" || !USER_ID_PATTERN.test(userId)) {
    throw new ShopError("invalid_input", "user_id must match ^[a-z0-9_-]{3,32}$");
  }
}

export interface ProfileInfo {
  name: string;
  logN: number;
  maxLevel: number;
  slots: number;
  logDefaultScale: number;
  logQP: number;
  maxValue: number;
  maxCartItems: number;
}

/** Public artifacts of a keyset, safe to send to the server. */
export interface PublicArtifacts {
  profile: string;
  public_key: string; // b64
  relin_key: string; // b64
  galois_keys: string[]; // b64 each
}

/** One line of a decrypted transaction log. */
export interface TransactionItemPlain {
  productId: string;
  quantity: number;
  discountId: string;
}

/** A decrypted transaction log: every item of one order. */
export interface TransactionPlain {
  items: TransactionItemPlain[];
  warning: "metadata_uncertain" | null;
}

/** One line of a transaction log to encrypt. */
export interface TransactionItemInput {
  pid: string;
  qty: number;
  dsc: string;
}

export interface LocalUser {
  user_id: string;
  profile: string;
}

/**
 * Operations the worker exposes. Every operation that needs keys takes a
 * user_id. The secret key itself never crosses the worker boundary except
 * inside the bundle returned by exportKeys.
 */
export interface WorkerApi {
  init(): { version: string };
  profiles(): ProfileInfo[];
  listUsers(): LocalUser[];
  createKeys(userId: string, profile: string): PublicArtifacts;
  deleteKeys(userId: string): void;
  encryptScalar(userId: string, x: number): string;
  encryptVector(userId: string, values: number[]): string;
  decryptScalar(userId: string, ciphertext: string): number;
  encryptTransaction(userId: string, tx: { items: TransactionItemInput[] }): string;
  decryptTransaction(userId: string, ciphertext: string): TransactionPlain;
  getCart(userId: string): CartLine[];
  saveCart(userId: string, lines: CartLine[]): CartLine[];
  exportKeys(userId: string): Blob;
  importKeys(userId: string, file: Blob): { profile: string };
}

export type WorkerMethod = keyof WorkerApi;

export interface WorkerRequest<M extends WorkerMethod = WorkerMethod> {
  id: number;
  method: M;
  args: Parameters<WorkerApi[M]>;
}

export type WorkerResponse =
  | { id: number; ok: true; value: unknown }
  | { id: number; ok: false; error: { code: ShopErrorCode; message: string } };
