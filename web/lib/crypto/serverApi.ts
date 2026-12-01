import { ShopError, type ShopErrorCode } from "./protocol";

const API_BASE_URL = (process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8000").replace(/\/+$/, "");

const SERVER_CODES = new Set<ShopErrorCode>([
  "account_not_found",
  "account_exists",
  "product_not_found",
  "discount_not_found",
  "evaluation_failed",
  "invalid_payload",
  "context_mismatch",
]);

/** GET when body is undefined, POST otherwise. */
export async function server<T>(path: string, body?: unknown): Promise<T> {
  let res: Response;
  try {
    res = await fetch(`${API_BASE_URL}${path}`, {
      method: body === undefined ? "GET" : "POST",
      headers: body === undefined ? undefined : { "Content-Type": "application/json" },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ShopError("server_unreachable", "could not reach the server");
  }

  if (res.ok) return (await res.json()) as T;

  let code = "";
  let detail = `server responded with ${res.status}`;
  try {
    const err = (await res.json()) as { error?: string; detail?: string };
    code = err.error ?? "";
    if (err.detail) detail = err.detail;
  } catch {
    // Non-JSON error body: keep the status-based message.
  }

  if (SERVER_CODES.has(code as ShopErrorCode)) throw new ShopError(code as ShopErrorCode, detail);
  throw new ShopError("internal_error", code ? `${code}: ${detail}` : detail);
}

export function userPath(userId: string, suffix: string): string {
  return `/accounts/${encodeURIComponent(userId)}${suffix}`;
}
