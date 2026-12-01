import { ShopError, type WorkerRequest, type WorkerResponse } from "../protocol";
import { BridgeError } from "./bridge";
import { handlers } from "./handlers";

interface WorkerScope {
  onmessage: ((event: MessageEvent<WorkerRequest>) => void) | null;
  postMessage(message: WorkerResponse): void;
}

const scope = globalThis as unknown as WorkerScope;

scope.onmessage = async (event) => {
  const { id, method, args } = event.data;
  let response: WorkerResponse;

  try {
    const handler = handlers[method] as ((...a: unknown[]) => Promise<unknown>) | undefined;
    if (!handler) throw new ShopError("internal_error", `unknown worker method ${String(method)}`);
    response = { id, ok: true, value: await handler(...args) };
  } catch (err) {
    if (err instanceof ShopError) {
      response = { id, ok: false, error: { code: err.code, message: err.message } };
    } else if (err instanceof BridgeError) {
      response = { id, ok: false, error: { code: "internal_error", message: err.message } };
    } else {
      response = { id, ok: false, error: { code: "internal_error", message: "unexpected crypto worker error" } };
    }
  }

  scope.postMessage(response);
};
