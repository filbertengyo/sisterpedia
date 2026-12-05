// GUI-facing shop. All CKKS work happens in the crypto module (lib/crypto/shop
// on the main thread, lib/crypto/worker in the Web Worker); this adapter only
// shapes its results for the GUI: it builds ciphertext previews (and keeps the
// full Base64 so the GUI can copy it) and records the requests and timings of
// each operation for the log panel. It never touches keys or the raw bridge.
import { checkoutWith } from "./checkout";
import * as core from "./crypto/shop";
import { checkBillBound, checkCartBound, checkTopupBound, DEFAULT_MAX_VALUE } from "./validate";
import type {
  ActivateResult,
  BalanceView,
  Catalog,
  CipherView,
  HistoryResult,
  ImportResult,
  LocalUser,
  Meta,
  RequestLog,
  Shop,
  ShopConfig,
  TransactBatchResult,
  TransactResult,
} from "./types";

const PREVIEW_LENGTH = 60;
const MAX_REMEMBERED = 400;

export interface ShopOptions {
  serverApi: string;
}

export function createShop(options: ShopOptions): Shop {
  const remembered = new Map<string, string>();
  // last decrypted balance per user, used by the overflow guards of topup and transact
  const lastBalance = new Map<string, number>();
  const remember = <T extends { user_id: string; balance_raw: number }>(b: T): T => {
    lastBalance.set(b.user_id, b.balance_raw);
    return b;
  };
  let seq = 0;

  function view(b64: string): CipherView {
    const ref = `ct-${++seq}`;
    remembered.set(ref, b64);
    if (remembered.size > MAX_REMEMBERED) {
      const oldest = remembered.keys().next().value;
      if (oldest !== undefined) remembered.delete(oldest);
    }
    const mid = Math.max(0, Math.floor(b64.length / 2) - PREVIEW_LENGTH / 2);
    const padding = b64.endsWith("==") ? 2 : b64.endsWith("=") ? 1 : 0;
    return {
      preview: b64.length > PREVIEW_LENGTH ? `${b64.slice(0, PREVIEW_LENGTH)}...` : b64,
      preview_body: b64.slice(mid, mid + PREVIEW_LENGTH),
      bytes: Math.floor((b64.length * 3) / 4) - padding,
      b64_length: b64.length,
      ref,
    };
  }

  /** Runs op while recording every request and worker call it makes. */
  async function tracked<T>(op: () => Promise<T>): Promise<{ value: T; exchanges: core.Exchange[]; meta: Meta }> {
    const exchanges: core.Exchange[] = [];
    let encryptMs = 0;
    let decryptMs = 0;
    const offExchange = core.onExchange((e) => exchanges.push(e));
    const offRpc = core.onRpc(({ method, ms }) => {
      if (method.startsWith("encrypt")) encryptMs += ms;
      else if (method.startsWith("decrypt")) decryptMs += ms;
    });
    const started = performance.now();
    try {
      const value = await op();
      const requests: RequestLog[] = exchanges.map((e) => ({
        method: e.method,
        path: e.path,
        status: e.status,
        ms: e.ms,
        request_bytes: e.requestBytes,
        response_bytes: e.responseBytes,
        server_eval_ms: e.serverEvalMs,
      }));
      return {
        value,
        exchanges,
        meta: {
          requests,
          timings: { encrypt_ms: encryptMs, decrypt_ms: decryptMs, total_ms: performance.now() - started },
        },
      };
    } finally {
      offExchange();
      offRpc();
    }
  }

  /** Reads a string field from the last exchange whose body (response or request) has it. */
  function field(exchanges: core.Exchange[], name: string, from: "responseBody" | "requestBody" = "responseBody"): string {
    for (let i = exchanges.length - 1; i >= 0; i--) {
      const body = exchanges[i][from] as Record<string, unknown> | undefined;
      const value = body?.[name];
      if (typeof value === "string") return value;
    }
    return "";
  }

  function balanceOf(b: core.BalanceView, exchanges: core.Exchange[], meta: Meta): BalanceView {
    return remember({ ...b, enc_balance: view(field(exchanges, "enc_balance")), meta });
  }

  const shop: Shop = {
    init: () => core.init(),

    async getConfig(): Promise<ShopConfig> {
      const c = await core.getConfig();
      return {
        profiles: c.profile_info,
        default_profile: c.default_profile,
        max_value: c.max_value,
        tolerance: c.tolerance,
        server_api: options.serverApi,
        mock: false,
        bridge_version: c.bridge_version,
      };
    },

    listUsers: (): Promise<LocalUser[]> => core.listUsers(),

    getCatalog: (): Promise<Catalog> => core.getCatalog(),

    async activate(userId, profile): Promise<ActivateResult> {
      const { value, exchanges, meta } = await tracked(() => core.activate(userId, profile));
      return remember({ ...value, enc_balance: view(field(exchanges, "enc_balance")), meta });
    },

    async getBalance(userId): Promise<BalanceView> {
      const { value, exchanges, meta } = await tracked(() => core.getBalance(userId));
      return balanceOf(value, exchanges, meta);
    },

    async topup(userId, amount): Promise<BalanceView> {
      const bound = checkTopupBound(lastBalance.get(userId), amount, DEFAULT_MAX_VALUE);
      if (!bound.ok) throw new core.ShopError("value_out_of_range", bound.message);
      const { value, exchanges, meta } = await tracked(() => core.topup(userId, amount));
      return balanceOf(value, exchanges, meta);
    },

    async transact(userId, productId, quantity, discountCode): Promise<TransactResult> {
      const product = (await core.getCatalog()).products.find((p) => p.product_id === productId);
      if (product) {
        const bound = checkBillBound(product.base_price, quantity, lastBalance.get(userId), DEFAULT_MAX_VALUE);
        if (!bound.ok) throw new core.ShopError("value_out_of_range", bound.message);
      }
      const { value, exchanges, meta } = await tracked(() =>
        core.transact({ userId, productId, quantity, discountCode }),
      );
      return {
        ...balanceOf(value, exchanges, meta),
        transaction_id: value.transaction_id,
        product_id: productId,
        quantity,
        discount_code: discountCode || "NONE",
        total: value.total,
        total_raw: value.total_raw,
        enc_total: view(field(exchanges, "enc_total")),
        enc_quantity: view(field(exchanges, "enc_quantity", "requestBody")),
        enc_metadata: view(field(exchanges, "enc_metadata", "requestBody")),
        warnings: value.warnings,
      };
    },

    checkout: (userId, items) => checkoutWith(shop, userId, items),

    async transactBatch(userId, items): Promise<TransactBatchResult> {
      const catalog = await core.getCatalog();
      const priced = (Array.isArray(items) ? items : []).flatMap((it) => {
        const product = catalog.products.find((p) => p.product_id === it.productId);
        return product ? [{ price: product.base_price, quantity: it.quantity }] : [];
      });
      const bound = checkCartBound(priced, lastBalance.get(userId), DEFAULT_MAX_VALUE);
      if (!bound.ok) throw new core.ShopError("value_out_of_range", bound.message);
      const { value, exchanges, meta } = await tracked(() => core.transactBatch({ userId, items }));
      return {
        ...balanceOf(value, exchanges, meta),
        transaction_id: value.transaction_id,
        lines: items.map((it) => ({
          product_id: it.productId,
          quantity: it.quantity,
          discount_code: it.discountCode || "NONE",
        })),
        total: value.total,
        total_raw: value.total_raw,
        enc_total: view(field(exchanges, "enc_total")),
        enc_quantities: view(field(exchanges, "enc_quantities", "requestBody")),
        enc_metadata: view(field(exchanges, "enc_metadata", "requestBody")),
        warnings: value.warnings,
      };
    },

    async getHistory(userId): Promise<HistoryResult> {
      const { value, exchanges, meta } = await tracked(() => core.getHistory(userId));
      const wire = new Map<string, { enc_metadata: string; enc_total: string }>();
      for (const e of exchanges) {
        const body = e.responseBody as { transactions?: { transaction_id: string; enc_metadata: string; enc_total: string }[] } | undefined;
        for (const tx of body?.transactions ?? []) wire.set(tx.transaction_id, tx);
      }
      return {
        user_id: userId,
        items: value.map((item) => {
          const tx = wire.get(item.transaction_id);
          return {
            ...item,
            enc_total: tx ? view(tx.enc_total) : { ...item.enc_total, preview_body: "", b64_length: 0, ref: "" },
            enc_metadata: tx ? view(tx.enc_metadata) : { ...item.enc_metadata, preview_body: "", b64_length: 0, ref: "" },
          };
        }),
        meta,
      };
    },

    exportKeys: (userId) => core.exportKeys(userId),

    async importKeys(userId, file): Promise<ImportResult> {
      const r = await core.importKeys(userId, file as File);
      return { status: "imported", user_id: userId, profile: r.profile };
    },

    deleteLocalKeys: (userId) => core.deleteLocalKeys(userId),

    getCart: (userId) => core.getCart(userId),
    saveCart: (userId, items) => core.saveCart(userId, items),

    async getCiphertext(ref): Promise<string> {
      const b64 = remembered.get(ref);
      if (b64 === undefined) throw new core.ShopError("invalid_input", "ciphertext is no longer available");
      return b64;
    },

    // The core shop reports every operation to the audit, whichever layer calls it.
    audit: {
      activate: (userId, options) => core.audit.activate(userId, options),
      deactivate: (userId) => core.audit.deactivate(userId),
      isActive: (userId) => core.audit.isActive(userId),
      report: (userId) => core.audit.report(userId),
    },
  };
  return shop;
}
