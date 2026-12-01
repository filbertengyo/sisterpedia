import {
  ShopError,
  type WorkerApi,
  type WorkerMethod,
  type WorkerRequest,
  type WorkerResponse,
} from "../protocol";

let worker: Worker | null = null;
let nextId = 1;
const pending = new Map<number, { resolve: (v: unknown) => void; reject: (e: unknown) => void }>();

function getWorker(): Worker {
  if (typeof window === "undefined") {
    throw new ShopError("internal_error", "the crypto module only runs in the browser");
  }

  if (!worker) {
    const w = new Worker(new URL("../worker/index.ts", import.meta.url), {
      type: "module",
      name: "sisterpedia-crypto",
    });

    w.onmessage = (event: MessageEvent<WorkerResponse>) => {
      const res = event.data;
      const entry = pending.get(res.id);
      if (!entry) return;
      pending.delete(res.id);
      if (res.ok) entry.resolve(res.value);
      else entry.reject(new ShopError(res.error.code, res.error.message));
    };

    w.onerror = (event) => {
      event.preventDefault();
      failWorker("crypto worker crashed");
    };
    w.onmessageerror = () => failWorker("crypto worker sent an unreadable message");

    worker = w;
  }

  return worker;
}

function failWorker(message: string) {
  worker?.terminate();
  worker = null;
  for (const entry of pending.values()) entry.reject(new ShopError("internal_error", message));
  pending.clear();
}

export function rpc<M extends WorkerMethod>(
  method: M,
  ...args: Parameters<WorkerApi[M]>
): Promise<ReturnType<WorkerApi[M]>> {
  const w = getWorker();
  const id = nextId++;
  return new Promise((resolve, reject) => {
    pending.set(id, { resolve: resolve as (v: unknown) => void, reject });
    const request: WorkerRequest<M> = { id, method, args };
    w.postMessage(request);
  });
}
