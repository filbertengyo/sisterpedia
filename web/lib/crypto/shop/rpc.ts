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

export interface RpcCall {
  method: WorkerMethod;
  ms: number;
}

type RpcListener = (call: RpcCall) => void;

const rpcListeners = new Set<RpcListener>();

/** Subscribes to the duration of every call into the crypto worker; returns the unsubscribe function. */
export function onRpc(listener: RpcListener): () => void {
  rpcListeners.add(listener);
  return () => rpcListeners.delete(listener);
}

function notifyRpc(call: RpcCall) {
  for (const listener of rpcListeners) {
    try {
      listener(call);
    } catch {
      // An observer must never break a call.
    }
  }
}

export function rpc<M extends WorkerMethod>(
  method: M,
  ...args: Parameters<WorkerApi[M]>
): Promise<ReturnType<WorkerApi[M]>> {
  const w = getWorker();
  const id = nextId++;
  const started = performance.now();
  return new Promise((resolve, reject) => {
    pending.set(id, {
      resolve: (v) => {
        notifyRpc({ method, ms: performance.now() - started });
        resolve(v as ReturnType<WorkerApi[M]>);
      },
      reject: (e) => {
        notifyRpc({ method, ms: performance.now() - started });
        reject(e);
      },
    });
    const request: WorkerRequest<M> = { id, method, args };
    w.postMessage(request);
  });
}
