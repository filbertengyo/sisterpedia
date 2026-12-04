import "fake-indexeddb/auto";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { IDBFactory } from "fake-indexeddb";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import type * as Shop from "..";

// The crypto worker is replaced by fake ciphertexts ("ct:<value>") whose
// decryption adds a known noise, and the server by an in-memory fake that
// follows docs/API_CONTRACT.md and can be told to cheat.

const NOISE = 3e-7;

vi.mock("../rpc", () => ({
  rpc: async (method: string, _userId: string, arg?: unknown) => {
    switch (method) {
      case "createKeys":
        return { profile: arg, public_key: "pk", relin_key: "rlk", galois_keys: ["gk0", "gk1", "gk2", "gk3"] };
      case "deleteKeys":
        return undefined;
      case "encryptScalar":
        return `ct:${arg}`;
      case "decryptScalar":
        return Number(String(arg).slice(3)) + NOISE;
      case "encryptTransaction":
        return `meta:${JSON.stringify(arg)}`;
      case "decryptTransaction": {
        const m = JSON.parse(String(arg).slice(5)) as { items: { pid: string; qty: number; dsc: string }[] };
        return {
          items: m.items.map((i) => ({ productId: i.pid, quantity: i.qty, discountId: i.dsc })),
          warning: null,
        };
      }
      default:
        throw new Error(`unexpected rpc ${method}`);
    }
  },
  onRpc: () => () => undefined,
}));

const CATALOG = JSON.parse(readFileSync(resolve(__dirname, "../../../../../data/catalog.json"), "utf8")) as {
  products: { product_id: string; base_price: number }[];
  discounts: { code: string; percent: number; fixed: number }[];
};

interface Tx {
  transaction_id: string;
  enc_metadata: string;
  enc_total: string;
  created_at: string;
}

/** Fake server: plain floats on "ct:" values, with hooks to misbehave. */
function fakeServer() {
  const accounts = new Map<string, { balance: number; txs: Tx[] }>();
  const cheat = {
    topupExtra: 0,
    totalFactor: 1,
    history: (txs: Tx[]) => txs,
  };
  const log: string[] = [];
  let ids = 0;
  const val = (ct: unknown) => Number(String(ct).slice(3));
  const json = (status: number, body: unknown) =>
    new Response(JSON.stringify(body), { status, headers: { "Content-Type": "application/json" } });

  async function handle(input: string | URL | Request, init?: RequestInit): Promise<Response> {
    const url = new URL(String(input));
    const method = init?.method ?? "GET";
    const body = init?.body ? (JSON.parse(String(init.body)) as Record<string, unknown>) : undefined;
    log.push(`${method} ${url.pathname} ${init?.body ?? ""}`);

    if (url.pathname === "/catalog") return json(200, CATALOG);
    if (method === "POST" && url.pathname === "/accounts") {
      const user = String(body!.user_id);
      if (accounts.has(user)) return json(409, { error: "account_exists" });
      accounts.set(user, { balance: val(body!.enc_balance), txs: [] });
      return json(201, { status: "activated", user_id: user, enc_balance: body!.enc_balance });
    }
    const m = url.pathname.match(/^\/accounts\/([^/]+)\/(balance|topup|transactions)$/);
    const acc = m ? accounts.get(m[1]) : undefined;
    if (!m || !acc) return json(404, { error: "account_not_found" });

    if (m[2] === "balance") return json(200, { user_id: m[1], enc_balance: `ct:${acc.balance}` });
    if (m[2] === "topup") {
      acc.balance += val(body!.enc_amount) + cheat.topupExtra;
      return json(200, { user_id: m[1], enc_balance: `ct:${acc.balance}` });
    }
    if (method === "POST") {
      const p = CATALOG.products.find((x) => x.product_id === body!.product_id)!;
      const d = CATALOG.discounts.find((x) => x.code === (body!.discount_code ?? "NONE"))!;
      const total = (p.base_price * val(body!.enc_quantity) * (1 - d.percent) - d.fixed) * cheat.totalFactor;
      acc.balance -= total;
      const tx = {
        transaction_id: `tx${++ids}`,
        enc_metadata: String(body!.enc_metadata),
        enc_total: `ct:${total}`,
        created_at: new Date().toISOString(),
      };
      acc.txs.push(tx);
      return json(201, { transaction_id: tx.transaction_id, enc_total: tx.enc_total, enc_balance: `ct:${acc.balance}` });
    }
    return json(200, { user_id: m[1], transactions: cheat.history(acc.txs) });
  }

  return { handle, cheat, log, accounts };
}

let shop: typeof Shop;
let server: ReturnType<typeof fakeServer>;

beforeEach(async () => {
  globalThis.indexedDB = new IDBFactory();
  server = fakeServer();
  vi.stubGlobal("fetch", vi.fn(server.handle));
  vi.resetModules();
  shop = await import("..");
});

afterEach(() => {
  vi.unstubAllGlobals();
});

async function newAuditedAccount(userId: string) {
  await shop.audit.activate(userId, { balance: 0 });
  await shop.activate(userId, "p1");
}

describe("audit mode", () => {
  it("keeps an exact reference and records the CKKS error of every value", async () => {
    await newAuditedAccount("alice");
    await shop.topup("alice", 0.1);
    await shop.topup("alice", 0.2);
    await shop.topup("alice", 123456.78);
    await shop.transact({ userId: "alice", productId: "P001", quantity: 2, discountCode: "COMBO" });
    await shop.transact({ userId: "alice", productId: "P004", quantity: 3, discountCode: "DISC10" });
    await shop.getBalance("alice");
    await shop.getHistory("alice");

    const r = (await shop.audit.report("alice"))!;
    expect(r.origin).toBe("declared");
    // 0.1 + 0.2 + 123456.78 - 22000 - 24300, exactly (floats would give ...0.0800000001)
    expect(r.balance).toBe("77157.08");
    expect(r.transactions.map((t) => [t.product_id, t.total])).toEqual([
      ["P001", "22000"],
      ["P004", "24300"],
    ]);
    expect(r.failures).toBe(0);
    expect(r.checks.map((c) => `${c.op}:${c.field}`)).toEqual([
      "activate:balance",
      "topup:balance",
      "topup:balance",
      "topup:balance",
      "transact:total",
      "transact:balance",
      "transact:total",
      "transact:balance",
      "balance:balance",
      "history:total",
      "history:metadata",
      "history:total",
      "history:metadata",
    ]);
    // every numeric check saw the noise of the fake decryption (plus float error of the fake server)
    for (const c of r.checks.filter((c) => c.error !== null)) expect(Math.abs(c.error! - NOISE)).toBeLessThan(1e-9);
    expect(r.max_abs_error).toBeGreaterThan(0);
  });

  it("never pulls decrypted values into the reference, so a cheating server keeps failing", async () => {
    await newAuditedAccount("alice");
    await shop.topup("alice", 1000);
    server.cheat.topupExtra = -5; // the server keeps 5 of every topup
    await shop.topup("alice", 1000);
    server.cheat.topupExtra = 0;
    await shop.getBalance("alice");

    const r = (await shop.audit.report("alice"))!;
    expect(r.balance).toBe("2000");
    const failed = r.checks.filter((c) => !c.ok);
    expect(failed.map((c) => `${c.op}:${c.issue}`)).toEqual(["topup:mismatch", "balance:mismatch"]);
    expect(failed[0].error).toBeCloseTo(-5, 5);
    expect(failed[1].reference).toBe("2000");
  });

  it("catches an inflated bill", async () => {
    await newAuditedAccount("alice");
    await shop.topup("alice", 100000);
    server.cheat.totalFactor = 1.01;
    await shop.transact({ userId: "alice", productId: "P002", quantity: 3, discountCode: "DISC10" });

    const failed = (await shop.audit.report("alice"))!.checks.filter((c) => !c.ok);
    expect(failed.map((c) => `${c.field}:${c.reference}`)).toEqual(["total:40500", "balance:59500"]);
    expect(failed[0].error).toBeCloseTo(405, 5);
  });

  it("catches missing, unexpected and altered transactions in the history", async () => {
    await newAuditedAccount("alice");
    await shop.topup("alice", 100000);
    await shop.transact({ userId: "alice", productId: "P001", quantity: 1 });
    await shop.transact({ userId: "alice", productId: "P002", quantity: 1 });
    server.cheat.history = (txs) => [
      { ...txs[0], enc_metadata: `meta:${JSON.stringify({ items: [{ pid: "P005", qty: 1, dsc: "" }] })}` }, // altered
      // txs[1] dropped
      { transaction_id: "forged", enc_metadata: txs[0].enc_metadata, enc_total: "ct:1", created_at: new Date().toISOString() },
    ];
    await shop.getHistory("alice");

    const failed = (await shop.audit.report("alice"))!.checks.filter((c) => !c.ok);
    expect(failed.map((c) => `${c.transaction_id}:${c.issue}`)).toEqual([
      "tx1:metadata_mismatch",
      "forged:unexpected",
      "tx2:missing",
    ]);
    expect(failed[0].detail).toBe("expected P001 x1 NONE, got P005 x1 NONE");
  });

  it("starts from the current balance, rounded to cents, with ordinary balance and history reads", async () => {
    await shop.activate("bob", "p1");
    await shop.topup("bob", 2500.75);
    const before = server.log.length;

    const started = await shop.audit.activate("bob");
    expect(server.log.slice(before)).toEqual(["GET /accounts/bob/balance ", "GET /accounts/bob/transactions "]);
    expect(started.origin).toBe("decrypted");
    expect(started.balance).toBe("2500.75");
    expect(started.checks).toHaveLength(1);
    expect(started.checks[0]).toMatchObject({ op: "start", field: "balance", reference: "2500.75", ok: true });
    expect(started.checks[0].error).toBeCloseTo(NOISE, 9);

    await shop.topup("bob", 100);
    expect((await shop.audit.report("bob"))!.balance).toBe("2600.75");
  });

  it("ignores transactions from before the audit started, by ID, not by timestamp", async () => {
    await shop.activate("bob", "p1");
    await shop.topup("bob", 50000);
    await shop.transact({ userId: "bob", productId: "P001", quantity: 1 });
    const started = await shop.audit.activate("bob");
    expect(started.balance).toBe("37500");
    await shop.getHistory("bob");
    expect((await shop.audit.report("bob"))!.failures).toBe(0);

    // a forged entry backdated before the audit start is still caught
    server.cheat.history = (txs) => [
      ...txs,
      { ...txs[0], transaction_id: "backdated", created_at: "2000-01-01T00:00:00Z" },
    ];
    await shop.getHistory("bob");
    const failed = (await shop.audit.report("bob"))!.checks.filter((c) => !c.ok);
    expect(failed.map((c) => `${c.transaction_id}:${c.issue}`)).toEqual(["backdated:unexpected"]);
  });

  it("is per user, refuses a second activation, and deactivation deletes the ledger", async () => {
    await newAuditedAccount("alice");
    await shop.activate("bob", "p1");
    await shop.topup("bob", 10);
    expect(await shop.audit.isActive("alice")).toBe(true);
    expect(await shop.audit.isActive("bob")).toBe(false);
    expect(await shop.audit.report("bob")).toBeNull();

    await expect(shop.audit.activate("alice", { balance: 0 })).rejects.toMatchObject({ code: "invalid_input" });

    await shop.audit.deactivate("alice");
    expect(await shop.audit.report("alice")).toBeNull();
    await shop.topup("alice", 10); // no ledger is recreated
    expect(await shop.audit.isActive("alice")).toBe(false);

    // the ledger is really gone from IndexedDB
    const { getLedger } = await import("./store");
    expect(await getLedger("alice")).toBeUndefined();
  });

  it("deleting the local keys deletes the ledger too", async () => {
    await newAuditedAccount("alice");
    await shop.deleteLocalKeys("alice");
    expect(await shop.audit.isActive("alice")).toBe(false);
  });

  it("adds no request: the traffic is identical with audit mode on or off", async () => {
    const scenario = async (audited: boolean) => {
      if (audited) await shop.audit.activate("carol", { balance: 0 });
      await shop.activate("carol", "p1");
      await shop.topup("carol", 777.77);
      await shop.transact({ userId: "carol", productId: "P003", quantity: 2, discountCode: "FLAT500" });
      await shop.getBalance("carol");
      await shop.getHistory("carol");
      return server.log.map((l) => l.replace(/"transaction_id":"tx\d+"/g, ""));
    };
    const off = await scenario(false);

    globalThis.indexedDB = new IDBFactory();
    server = fakeServer();
    vi.stubGlobal("fetch", vi.fn(server.handle));
    vi.resetModules();
    shop = await import("..");
    const on = await scenario(true);

    expect(on).toEqual(off);
    expect((await shop.audit.report("carol"))!.failures).toBe(0);
  });

  it("a failing observer never breaks the operation", async () => {
    await newAuditedAccount("alice");
    const errors = vi.spyOn(console, "error").mockImplementation(() => undefined);
    const off = shop.onOperation(() => {
      throw new Error("boom");
    });
    await expect(shop.topup("alice", 5)).resolves.toMatchObject({ balance: 5 });
    off();
    expect(errors).toHaveBeenCalled();
    expect((await shop.audit.report("alice"))!.balance).toBe("5");
  });

  it("is exposed on the GUI-facing shop (lib/shop.ts), which drives the same audit", async () => {
    const { createShop } = await import("../../../shop");
    const gui = createShop({ serverApi: "http://localhost:8000" });
    await gui.audit.activate("dave", { balance: 0 });
    await gui.activate("dave", "p1");
    await gui.topup("dave", 2500.75);
    await gui.transact("dave", "P002", 1, "FLAT500");
    expect(await gui.audit.isActive("dave")).toBe(true);
    const r = (await gui.audit.report("dave"))!;
    expect(r.balance).toBe("-11999.25"); // 2500.75 - (15000 - 500)
    expect(r.failures).toBe(0);
    expect(await shop.audit.report("dave")).toEqual(r); // same ledger as the core API
    await gui.audit.deactivate("dave");
    expect(await shop.audit.isActive("dave")).toBe(false);
  });
});
