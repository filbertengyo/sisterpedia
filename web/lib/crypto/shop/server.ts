// Server REST API client (docs/API_CONTRACT.md).

import { ShopError, type ShopErrorCode } from "../protocol";
import { API_BASE_URL } from "./config";

const SERVER_CODES = new Set<ShopErrorCode>([
  "account_not_found",
  "account_exists",
  "product_not_found",
  "discount_not_found",
  "evaluation_failed",
  "invalid_payload",
  "invalid_json",
  "context_mismatch",
  "secret_key_rejected",
  "payload_too_large",
]);

/** One HTTP exchange with the server, reported to observers (see onExchange). */
export interface Exchange {
  method: "GET" | "POST";
  path: string;
  status: number;
  ms: number;
  requestBytes: number;
  responseBytes: number;
  /** Time the server spent evaluating (Server-Timing: eval;dur=...), if reported. */
  serverEvalMs?: number;
  /** Parsed bodies, so a UI can show the ciphertexts that crossed the wire. */
  requestBody?: unknown;
  responseBody?: unknown;
}

type ExchangeListener = (exchange: Exchange) => void;

const listeners = new Set<ExchangeListener>();

/** Subscribes to every request made to the server; returns the unsubscribe function. */
export function onExchange(listener: ExchangeListener): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

function notify(exchange: Exchange) {
  for (const listener of listeners) {
    try {
      listener(exchange);
    } catch {
      // An observer must never break a request.
    }
  }
}

function evalMs(header: string | null): number | undefined {
  const match = header?.match(/eval;dur=([0-9.]+)/);
  return match ? Number(match[1]) : undefined;
}

/** GET when body is undefined, POST otherwise. */
export async function server<T>(path: string, body?: unknown): Promise<T> {
  const method = body === undefined ? "GET" : "POST";
  const payload = body === undefined ? undefined : JSON.stringify(body);
  const started = performance.now();
  let res: Response;
  try {
    res = await fetch(`${API_BASE_URL}${path}`, {
      method,
      headers: payload === undefined ? undefined : { "Content-Type": "application/json" },
      body: payload,
    });
  } catch {
    throw new ShopError("server_unreachable", "could not reach the server");
  }

  const text = await res.text();
  let parsed: unknown;
  try {
    parsed = text === "" ? undefined : JSON.parse(text);
  } catch {
    // Non-JSON body: handled below.
  }
  notify({
    method,
    path,
    status: res.status,
    ms: performance.now() - started,
    requestBytes: payload === undefined ? 0 : payload.length,
    responseBytes: text.length,
    serverEvalMs: evalMs(res.headers.get("Server-Timing")),
    requestBody: body,
    responseBody: parsed,
  });

  if (res.ok) {
    if (parsed === undefined) throw new ShopError("internal_error", "server returned an unreadable response");
    return parsed as T;
  }

  let code = "";
  let detail = `server responded with ${res.status}`;
  const err = parsed as { error?: string; detail?: string } | undefined;
  if (err) {
    code = err.error ?? "";
    if (err.detail) detail = err.detail;
  }
  if (SERVER_CODES.has(code as ShopErrorCode)) throw new ShopError(code as ShopErrorCode, detail);
  throw new ShopError("internal_error", code ? `${code}: ${detail}` : detail);
}

export function userPath(userId: string, suffix: string): string {
  return `/accounts/${encodeURIComponent(userId)}${suffix}`;
}
