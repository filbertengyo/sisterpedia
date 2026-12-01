import "fake-indexeddb/auto";
import { IDBFactory } from "fake-indexeddb";
import { afterEach, beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import type * as Shop from ".";
import { FakeServer } from "../testing/fakeServer";
import { loadWasmBridge } from "../worker/testing/wasm";

async function workerHandlers() {
  return (await import("../worker/handlers")).handlers;
}

vi.mock("./rpc", () => ({
  rpc: async (method: string, ...args: unknown[]) => {
    const handlers = (await workerHandlers()) as unknown as Record<string, (...a: unknown[]) => Promise<unknown>>;
    return handlers[method](...args);
  },
}));

let shop: typeof Shop;
let server: FakeServer;

beforeAll(async () => {
  await loadWasmBridge();
}, 60_000);

beforeEach(async () => {
  globalThis.indexedDB = new IDBFactory();
  vi.resetModules();

  server = new FakeServer({
    encryptScalar: async (userId, x) => (await workerHandlers()).encryptScalar(userId, x),
    decryptScalar: async (userId, ct) => (await workerHandlers()).decryptScalar(userId, ct),
  });
  vi.stubGlobal("fetch", server.fetch);

  shop = await import(".");
});

afterEach(() => {
  vi.unstubAllGlobals();
});

async function rejectsWith(promise: Promise<unknown>, code: string) {
  await expect(promise).rejects.toMatchObject({ name: "ShopError", code });
}

describe("system", () => {
  it("starts the bridge and reports the configuration", async () => {
    await expect(shop.init()).resolves.toBeUndefined();
    expect(await shop.getConfig()).toEqual({
      profiles: ["p1", "p2"],
      default_profile: "p1",
      max_value: 500000,
      tolerance: 0.01,
    });
  });

  it("lists only users with local keys", async () => {
    expect(await shop.listUsers()).toEqual([]);
    await shop.activate("alice", "p1");
    await shop.activate("bob", "p2");
    expect(await shop.listUsers()).toEqual([
      { user_id: "alice", profile: "p1" },
      { user_id: "bob", profile: "p2" },
    ]);
  }, 30_000);
});

describe("getCatalog", () => {
  it("fetches the catalog once and caches it", async () => {
    const first = await shop.getCatalog();
    const second = await shop.getCatalog();
    expect(second).toBe(first);
    expect(first.products.map((p) => p.product_id)).toContain("P001");
    expect(server.requestsTo("GET", "/catalog")).toHaveLength(1);
  });

  it("retries after a failed fetch", async () => {
    server.unreachable = true;
    await rejectsWith(shop.getCatalog(), "server_unreachable");
    server.unreachable = false;
    expect((await shop.getCatalog()).products.length).toBeGreaterThan(0);
  });
});

describe("activate", () => {
  it("creates keys, registers the public artifacts and starts at zero", async () => {
    const res = await shop.activate("alice", "p1");

    expect(res.status).toBe("activated");
    expect(res.enc_balance.bytes).toBeGreaterThan(0);
    expect(res.enc_balance.preview).toMatch(/\.\.\.$/);
    expect(res.artifact_bytes.public_key).toBeGreaterThan(0);
    expect(res.artifact_bytes.relin_key).toBeGreaterThan(0);
    expect((await shop.getBalance("alice")).balance).toBe(0);
  });

  it("sends only the contract fields, and never the secret key", async () => {
    await shop.activate("alice", "p1");

    const [req] = server.requestsTo("POST", "/accounts");
    const body = req.body as Record<string, string>;
    expect(Object.keys(body).sort()).toEqual(["enc_balance", "profile", "public_key", "relin_key", "user_id"]);
    expect(body.profile).toBe("p1");

    const bundle = await shop.exportKeys("alice");
    const { default: JSZip } = await import("jszip");
    const sk = Buffer.from(await (await JSZip.loadAsync(bundle)).file("secret.key")!.async("uint8array")).toString(
      "base64",
    );
    for (const value of Object.values(body)) expect(value).not.toBe(sk);
  });

  it("deletes the new local keys when the server rejects the account", async () => {
    await shop.activate("alice", "p1");
    await shop.exportKeys("alice"); // local keys exist
    server.accounts.set("bob", { ...server.accounts.get("alice")! });

    await rejectsWith(shop.activate("bob", "p1"), "account_exists");
    expect((await shop.listUsers()).map((u) => u.user_id)).toEqual(["alice"]);
  });

  it("deletes the new local keys when the server is unreachable", async () => {
    server.unreachable = true;
    await rejectsWith(shop.activate("alice", "p1"), "server_unreachable");
    expect(await shop.listUsers()).toEqual([]);
  });

  it("forwards a profile the server does not allow", async () => {
    server.allowedProfiles = ["p1"];
    await rejectsWith(shop.activate("alice", "p2"), "context_mismatch");
    expect(await shop.listUsers()).toEqual([]);
  }, 30_000);

  it("refuses a user that already has local keys", async () => {
    await shop.activate("alice", "p1");
    await rejectsWith(shop.activate("alice", "p1"), "user_exists_locally");
    expect(server.requestsTo("POST", "/accounts")).toHaveLength(1);
  });

  it("validates input before contacting the server", async () => {
    await rejectsWith(shop.activate("A!", "p1"), "invalid_input");
    await rejectsWith(shop.activate("alice", ""), "invalid_input");
    await rejectsWith(shop.activate("alice", "p9"), "invalid_input");
    expect(server.requests).toEqual([]);
    expect(await shop.listUsers()).toEqual([]);
  });
});

describe("getBalance", () => {
  it("decrypts the balance and previews the ciphertext", async () => {
    await shop.activate("alice", "p1");
    const view = await shop.getBalance("alice");

    expect(view).toMatchObject({ user_id: "alice", balance: 0, negative: false });
    expect(Math.abs(view.balance_raw)).toBeLessThan(1e-3);
    expect(view.enc_balance.preview).toHaveLength(63);
  });

  it("forwards account_not_found", async () => {
    await rejectsWith(shop.getBalance("nobody"), "account_not_found");
  });
});

describe("topup", () => {
  it("adds to the balance", async () => {
    await shop.activate("alice", "p1");
    expect((await shop.topup("alice", 100000)).balance).toBe(100000);
    expect((await shop.topup("alice", 12345.67)).balance).toBe(112345.67);
    expect((await shop.getBalance("alice")).balance).toBe(112345.67);
  });

  it("rejects invalid amounts without contacting the server", async () => {
    await shop.activate("alice", "p1");
    const before = server.requests.length;

    await rejectsWith(shop.topup("alice", 0), "invalid_input");
    await rejectsWith(shop.topup("alice", -5), "invalid_input");
    await rejectsWith(shop.topup("alice", Number.NaN), "invalid_input");
    await rejectsWith(shop.topup("alice", "5" as unknown as number), "invalid_input");
    await rejectsWith(shop.topup("alice", 500001), "value_out_of_range");
    await rejectsWith(shop.topup("A!", 5), "invalid_input");

    expect(server.requests.length).toBe(before);
  });

  it("needs local keys", async () => {
    await rejectsWith(shop.topup("bob", 5), "keys_not_found");
  });
});

describe("transact", () => {
  it("computes the total and the new balance with a discount", async () => {
    await shop.activate("alice", "p1");
    await shop.topup("alice", 100000);

    // COMBO: 12500 * 3 * (1 - 0.1) - 500 = 33250
    const res = await shop.transact({ userId: "alice", productId: "P001", quantity: 3, discountCode: "COMBO" });

    expect(res).toMatchObject({ user_id: "alice", total: 33250, balance: 66750, negative: false, warnings: [] });
    expect(res.transaction_id).toMatch(/^01TX/);
    expect(res.enc_total.bytes).toBeGreaterThan(0);
  });

  it("sends a null discount_code when there is no discount", async () => {
    await shop.activate("alice", "p1");
    await shop.topup("alice", 50000);

    const res = await shop.transact({ userId: "alice", productId: "P002", quantity: 2 });

    expect(res.total).toBe(18000);
    const [req] = server.requestsTo("POST", "/accounts/alice/transactions");
    expect(req.body).toMatchObject({ product_id: "P002", discount_code: null });
  });

  it("warns when the balance goes negative", async () => {
    await shop.activate("alice", "p1");
    const res = await shop.transact({ userId: "alice", productId: "P001", quantity: 1 });
    expect(res).toMatchObject({ total: 12500, balance: -12500, negative: true, warnings: ["insufficient_balance"] });
  });

  it("checks input and the catalog before encrypting anything", async () => {
    await shop.activate("alice", "p1");
    const tx = (input: Partial<Shop.TransactInput>) =>
      shop.transact({ userId: "alice", productId: "P001", quantity: 1, ...input });

    await rejectsWith(tx({ quantity: 0 }), "invalid_input");
    await rejectsWith(tx({ quantity: 1.5 }), "invalid_input");
    await rejectsWith(tx({ productId: "" }), "invalid_input");
    await rejectsWith(tx({ productId: "NOPE" }), "product_not_found");
    await rejectsWith(tx({ discountCode: "NOPE" }), "discount_not_found");
    await rejectsWith(tx({ productId: "P999", quantity: 2 }), "value_out_of_range");

    expect(server.requestsTo("POST", "/accounts/alice/transactions")).toEqual([]);
  });

  it("forwards account_not_found", async () => {
    await shop.activate("alice", "p1");
    server.accounts.delete("alice");
    await rejectsWith(shop.transact({ userId: "alice", productId: "P001", quantity: 1 }), "account_not_found");
  });
});

describe("getHistory", () => {
  it("decrypts every transaction, oldest first", async () => {
    await shop.activate("alice", "p1");
    await shop.topup("alice", 100000);
    await shop.transact({ userId: "alice", productId: "P001", quantity: 3, discountCode: "COMBO" });
    await shop.transact({ userId: "alice", productId: "P002", quantity: 1 });

    const history = await shop.getHistory("alice");

    expect(history.map((h) => [h.product_id, h.quantity, h.discount_code, h.total, h.warning])).toEqual([
      ["P001", 3, "COMBO", 33250, null],
      ["P002", 1, "NONE", 9000, null],
    ]);
    expect(history[0].created_at < history[1].created_at).toBe(true);
    expect(history[0].enc_metadata.bytes).toBeGreaterThan(0);
  });

  it("is empty for a new account", async () => {
    await shop.activate("alice", "p1");
    expect(await shop.getHistory("alice")).toEqual([]);
  });

  it("keeps entries whose metadata cannot be read, flagged as uncertain", async () => {
    await shop.activate("alice", "p1");
    await shop.topup("alice", 100000);
    await shop.transact({ userId: "alice", productId: "P001", quantity: 1 });
    const account = server.accounts.get("alice")!;
    account.transactions[0].enc_metadata = account.encBalance; // a scalar, not a transaction log

    const [item] = await shop.getHistory("alice");

    expect(item).toMatchObject({ product_id: "", quantity: 0, total: 12500, warning: "metadata_uncertain" });
  });
});

describe("exportKeys / importKeys", () => {
  it("moves an account's keys to another browser", async () => {
    await shop.activate("alice", "p1");
    await shop.topup("alice", 4321.5);
    const bundle = await shop.exportKeys("alice");
    expect(bundle.type).toBe("application/zip");

    globalThis.indexedDB = new IDBFactory();
    vi.resetModules();
    shop = await import(".");

    expect(await shop.importKeys("alice", new File([bundle], "alice.zip"))).toEqual({
      status: "imported",
      profile: "p1",
    });
    expect((await shop.getBalance("alice")).balance).toBe(4321.5);
  });

  it("needs local keys to export", async () => {
    await rejectsWith(shop.exportKeys("nobody"), "keys_not_found");
  });

  it("rejects a bundle that is not a key bundle", async () => {
    await rejectsWith(shop.importKeys("alice", new File(["nope"], "x.zip")), "keys_corrupt");
  });
});

describe("server errors", () => {
  it("maps an unknown server error code to internal_error", async () => {
    server.nextResponse = { status: 400, body: JSON.stringify({ error: "invalid_json", detail: "bad field" }) };
    await rejectsWith(shop.getCatalog(), "internal_error");
  });

  it("maps a non-JSON error body to internal_error with the status", async () => {
    server.nextResponse = { status: 502, body: "<html>Bad Gateway</html>" };
    await expect(shop.getCatalog()).rejects.toMatchObject({ code: "internal_error", message: expect.stringContaining("502") });
  });

  it("forwards known server error codes", async () => {
    await shop.activate("alice", "p1");
    server.nextResponse = { status: 400, body: JSON.stringify({ error: "evaluation_failed", detail: "level" }) };
    await rejectsWith(shop.topup("alice", 1), "evaluation_failed");
  });
});
