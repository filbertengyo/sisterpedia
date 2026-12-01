import { ShopError, type ShopErrorCode } from "../protocol";

const WASM_URL = "/crypto.wasm";
const WASM_EXEC_URL = "/wasm_exec.js";

declare class Go {
  importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

type BridgeFunction = (...args: unknown[]) => BridgeResult<unknown>;

export type BridgeCode =
  | "invalid_payload"
  | "params_mismatch"
  | "keys_mismatch"
  | "value_out_of_range"
  | "unknown_profile"
  | "internal_error";

type BridgeResult<T> =
  | { ok: true; value: T }
  | { ok: false; error: { code: BridgeCode; message: string } };

export class BridgeError extends Error {
  constructor(
    readonly code: BridgeCode,
    message: string,
  ) {
    super(message);
  }
}

let bridge: Record<string, BridgeFunction> | null = null;
let bridgeLoading: Promise<void> | null = null;

function registeredApi(): Record<string, BridgeFunction> | undefined {
  return (globalThis as unknown as { sisterpedia?: Record<string, BridgeFunction> }).sisterpedia;
}

function loadBridge(): Promise<void> {
  bridgeLoading ??= (async () => {
    // Use preloaded wasm binary during tests
    const existing = registeredApi();
    if (existing) {
      bridge = existing;
      return;
    }

    await import(/* webpackIgnore: true */ /* turbopackIgnore: true */ WASM_EXEC_URL);

    const go = new Go();
    const response = fetch(WASM_URL);
    let instance: WebAssembly.Instance;
    try {
      ({ instance } = await WebAssembly.instantiateStreaming(response, go.importObject));
    } catch {
      const bytes = await (await fetch(WASM_URL)).arrayBuffer();
      ({ instance } = await WebAssembly.instantiate(bytes, go.importObject));
    }

    void go.run(instance);

    const api = registeredApi();
    if (!api) throw new Error("WASM bridge did not register its API");
    bridge = api;
  })();

  bridgeLoading.catch(() => {
    bridgeLoading = null;
  });
  return bridgeLoading;
}

/** Calls a bridge function, loading the WASM binary on first use. */
export async function call<T>(name: string, ...args: unknown[]): Promise<T> {
  await loadBridge();
  const fn = bridge![name];
  const result = fn(...args) as BridgeResult<T>;
  if (!result.ok) throw new BridgeError(result.error.code, result.error.message);
  return result.value;
}

/** Maps bridge errors raised while operating on ciphertexts. */
export function ciphertextError(err: unknown): unknown {
  if (!(err instanceof BridgeError)) return err;
  const codes: Record<BridgeCode, ShopErrorCode> = {
    invalid_payload: "invalid_payload",
    params_mismatch: "context_mismatch",
    keys_mismatch: "keys_mismatch",
    value_out_of_range: "value_out_of_range",
    unknown_profile: "context_mismatch",
    internal_error: "internal_error",
  };
  return new ShopError(codes[err.code], err.message);
}

/** Maps bridge errors raised while loading stored or imported keys. */
export function keysError(err: unknown): unknown {
  if (!(err instanceof BridgeError)) return err;
  if (err.code === "keys_mismatch") return new ShopError("keys_mismatch", err.message);
  if (err.code === "internal_error") return new ShopError("internal_error", err.message);
  return new ShopError("keys_corrupt", err.message);
}
