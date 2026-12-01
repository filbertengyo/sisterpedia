import "fake-indexeddb/auto";
import { IDBFactory } from "fake-indexeddb";
import { beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import type * as Handlers from "./handlers";
import type * as Keystore from "./keystore";
import { loadWasmBridge } from "./testing/wasm";

const TOLERANCE = 1e-4;

let handlers: typeof Handlers["handlers"];
let keystore: typeof Keystore;

// Simulates a fresh worker over the same IndexedDB
async function restartWorker() {
  vi.resetModules();
  handlers = (await import("./handlers")).handlers;
  keystore = await import("./keystore");
}

beforeAll(async () => {
  await loadWasmBridge();
}, 60_000);

beforeEach(async () => {
  globalThis.indexedDB = new IDBFactory();
  await restartWorker();
});

describe("keys loaded back from the keystore", () => {
  it("decrypts a ciphertext made before the restart", async () => {
    await handlers.createKeys("alice", "p1");
    const ct = await handlers.encryptScalar("alice", 12345.67);

    await restartWorker();

    expect(await handlers.decryptScalar("alice", ct)).toBeCloseTo(12345.67, 4);
  });

  it("encrypts and decrypts after the restart", async () => {
    await handlers.createKeys("alice", "p1");
    await restartWorker();

    for (const x of [0, 1, -1, 1234.5, -500000, 500000]) {
      const ct = await handlers.encryptScalar("alice", x);
      expect(Math.abs((await handlers.decryptScalar("alice", ct)) - x)).toBeLessThan(TOLERANCE);
    }
  });

  it("round-trips transaction metadata after the restart", async () => {
    await handlers.createKeys("alice", "p1");
    const ct = await handlers.encryptTransaction("alice", { pid: "P001", qty: 3, dsc: "COMBO" });

    await restartWorker();

    expect(await handlers.decryptTransaction("alice", ct)).toEqual({
      productId: "P001",
      quantity: 3,
      discountId: "COMBO",
      warning: null,
    });
  });

  it("works for the p2 profile", async () => {
    await handlers.createKeys("alice", "p2");
    const ct = await handlers.encryptScalar("alice", 4321.5);

    await restartWorker();

    expect(await handlers.decryptScalar("alice", ct)).toBeCloseTo(4321.5, 4);
  }, 30_000);

  it("reads the keys from the store, not from memory", async () => {
    await handlers.createKeys("alice", "p1");
    const ct = await handlers.encryptScalar("alice", 1);

    await restartWorker();
    await keystore.deleteRecord("alice");

    await expect(handlers.decryptScalar("alice", ct)).rejects.toMatchObject({ code: "keys_not_found" });
  });

  it("decrypts with keys imported from an exported bundle", async () => {
    await handlers.createKeys("alice", "p1");
    const ct = await handlers.encryptScalar("alice", 777.25);
    const bundle = await handlers.exportKeys("alice");

    globalThis.indexedDB = new IDBFactory(); // a different browser
    await restartWorker();
    await handlers.importKeys("bob", bundle);
    await restartWorker();

    expect(await handlers.decryptScalar("bob", ct)).toBeCloseTo(777.25, 4);
  });

  it("rejects stored keys that were tampered with", async () => {
    await handlers.createKeys("alice", "p1");
    await handlers.createKeys("bob", "p1");
    const alice = (await keystore.getRecord("alice"))!;
    const bob = (await keystore.getRecord("bob"))!;

    globalThis.indexedDB = new IDBFactory();
    await restartWorker();
    await keystore.addRecord({ ...alice, user_id: "mixed", keyset: { ...alice.keyset, pk: bob.keyset.pk } });
    await keystore.addRecord({ ...alice, user_id: "corrupt", keyset: { ...alice.keyset, sk: "AAAA" } });

    await expect(handlers.encryptScalar("mixed", 1)).rejects.toMatchObject({ code: "keys_mismatch" });
    await expect(handlers.encryptScalar("corrupt", 1)).rejects.toMatchObject({ code: "keys_corrupt" });
  });
});
