// Runs the real WASM bridge (built by `make wasm`) in Node for scripts.

import { existsSync, readFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";

export const WEB_DIR = resolve(dirname(fileURLToPath(import.meta.url)), "../..");
export const REPO_DIR = resolve(WEB_DIR, "..");

const WASM_PATH = resolve(WEB_DIR, "public/crypto.wasm");
const WASM_EXEC_PATH = resolve(WEB_DIR, "public/wasm_exec.js");

/** Loads the bridge and returns its API object (globalThis.sisterpedia). */
export async function loadBridge() {
  if (!existsSync(WASM_PATH) || !existsSync(WASM_EXEC_PATH)) {
    throw new Error("web/public/crypto.wasm or wasm_exec.js is missing: run `make wasm` from the repository root");
  }

  await import(pathToFileURL(WASM_EXEC_PATH).href);
  const go = new globalThis.Go();
  const { instance } = await WebAssembly.instantiate(readFileSync(WASM_PATH), go.importObject);
  void go.run(instance);
  return globalThis.sisterpedia;
}

export class BridgeError extends Error {
  constructor(code, message) {
    super(`${code}: ${message}`);
    this.code = code;
  }
}

/** Returns a function that calls a bridge function and unwraps its result. */
export function caller(bridge) {
  return (name, ...args) => {
    const res = bridge[name](...args);
    if (!res.ok) throw new BridgeError(res.error.code, res.error.message);
    return res.value;
  };
}
