// Test helper: runs the real WASM bridge (built by `make wasm`) inside Node,
// which registers globalThis.sisterpedia the same way it does in the worker.

import { existsSync, readFileSync } from "node:fs";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";

const PUBLIC_DIR = resolve(__dirname, "../../../../public");
const WASM_PATH = resolve(PUBLIC_DIR, "crypto.wasm");
const WASM_EXEC_PATH = resolve(PUBLIC_DIR, "wasm_exec.js");

declare class Go {
  importObject: WebAssembly.Imports;
  run(instance: WebAssembly.Instance): Promise<void>;
}

let loading: Promise<void> | null = null;

export function loadWasmBridge(): Promise<void> {
  loading ??= (async () => {
    if (!existsSync(WASM_PATH) || !existsSync(WASM_EXEC_PATH)) {
      throw new Error("web/public/crypto.wasm or wasm_exec.js is missing: run `make wasm` from the repository root");
    }

    await import(/* @vite-ignore */ pathToFileURL(WASM_EXEC_PATH).href);
    const go = new Go();
    const { instance } = await WebAssembly.instantiate(readFileSync(WASM_PATH), go.importObject);
    void go.run(instance);

    if (!(globalThis as { sisterpedia?: unknown }).sisterpedia) {
      throw new Error("WASM bridge did not register its API");
    }
  })();
  return loading;
}
