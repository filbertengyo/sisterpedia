import "fake-indexeddb/auto";
import { IDBFactory } from "fake-indexeddb";
import JSZip from "jszip";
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
    const ct = await handlers.encryptTransaction("alice", {
      items: [
        { pid: "P001", qty: 3, dsc: "COMBO" },
        { pid: "P004", qty: 1, dsc: "" },
      ],
    });

    await restartWorker();

    expect(await handlers.decryptTransaction("alice", ct)).toEqual({
      items: [
        { productId: "P001", quantity: 3, discountId: "COMBO" },
        { productId: "P004", quantity: 1, discountId: "" },
      ],
      warning: null,
    });
  });

  it("encrypts a vector, one value per slot", async () => {
    await handlers.createKeys("alice", "p1");
    const ct = await handlers.encryptVector("alice", [2, 1, 3]);

    await restartWorker();

    expect(await handlers.decryptScalar("alice", ct)).toBeCloseTo(2, 4);
    await expect(handlers.encryptVector("alice", [1, Number.NaN])).rejects.toMatchObject({ code: "value_out_of_range" });
  });

  it("refuses a transaction without items", async () => {
    await handlers.createKeys("alice", "p1");
    await expect(handlers.encryptTransaction("alice", { items: [] })).rejects.toMatchObject({ code: "invalid_payload" });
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

  it("exports the galois keys and refuses bundles without them", async () => {
    await handlers.createKeys("alice", "p1");
    const zip = await JSZip.loadAsync(await (await handlers.exportKeys("alice")).arrayBuffer());
    expect(Object.keys(zip.files).sort()).toEqual([
      "galois-0.key",
      "galois-1.key",
      "galois-2.key",
      "galois-3.key",
      "metadata.json",
      "public.key",
      "relin.key",
      "secret.key",
    ]);

    const without = async (...names: string[]) => {
      const copy = await JSZip.loadAsync(await zip.generateAsync({ type: "uint8array" }));
      names.forEach((n) => copy.remove(n));
      return new Blob([await copy.generateAsync({ type: "arraybuffer" })]);
    };

    await expect(
      handlers.importKeys("bob", await without("galois-0.key", "galois-1.key", "galois-2.key", "galois-3.key")),
    ).rejects.toMatchObject({ code: "keys_corrupt" });
    await expect(handlers.importKeys("bob", await without("galois-1.key"))).rejects.toMatchObject({
      code: "keys_corrupt",
    });
    await expect(handlers.importKeys("bob", await without("galois-3.key"))).rejects.toMatchObject({
      code: expect.stringMatching(/^keys_/),
    });

    const v1 = await JSZip.loadAsync(await zip.generateAsync({ type: "uint8array" }));
    const metadata = JSON.parse(await v1.file("metadata.json")!.async("string"));
    v1.file("metadata.json", JSON.stringify({ ...metadata, version: 1 }));
    await expect(handlers.importKeys("bob", new Blob([await v1.generateAsync({ type: "arraybuffer" })]))).rejects.toMatchObject({
      code: "keys_corrupt",
    });

    expect((await handlers.listUsers()).map((u) => u.user_id)).toEqual(["alice"]);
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

describe("cart stored with the keys", () => {
  const cart = [
    { productId: "P001", quantity: 2, discountCode: "COMBO" },
    { productId: "P004", quantity: 1 },
  ];

  it("keeps each user's cart in their keystore record, across restarts", async () => {
    await handlers.createKeys("alice", "p1");
    await handlers.createKeys("bob", "p1");
    expect(await handlers.getCart("alice")).toEqual([]);

    expect(await handlers.saveCart("alice", cart)).toEqual(cart);
    await restartWorker();

    expect(await handlers.getCart("alice")).toEqual(cart);
    expect(await handlers.getCart("bob")).toEqual([]);
    expect((await keystore.getRecord("alice"))!.cart).toEqual(cart);
    const ct = await handlers.encryptScalar("alice", 5);
    expect(await handlers.decryptScalar("alice", ct)).toBeCloseTo(5, 4);
  });

  it("is deleted with the keys and is not part of the key bundle", async () => {
    await handlers.createKeys("alice", "p1");
    await handlers.saveCart("alice", cart);
    const bundle = await handlers.exportKeys("alice");
    const zip = await JSZip.loadAsync(await bundle.arrayBuffer());
    expect(JSON.stringify(Object.keys(zip.files))).not.toMatch(/cart/);
    expect(await zip.file("metadata.json")!.async("string")).not.toMatch(/P001/);

    await handlers.deleteKeys("alice");
    expect(await keystore.getRecord("alice")).toBeUndefined();
    await expect(handlers.getCart("alice")).rejects.toMatchObject({ code: "keys_not_found" });
    await expect(handlers.saveCart("alice", cart)).rejects.toMatchObject({ code: "keys_not_found" });
    expect(await keystore.getRecord("alice")).toBeUndefined(); // saving did not recreate the record

    await handlers.importKeys("alice", bundle);
    expect(await handlers.getCart("alice")).toEqual([]);
  });

  it("checks every cart against the user's profile before storing it", async () => {
    await handlers.createKeys("alice", "p1");
    await handlers.saveCart("alice", cart);
    const many = Array.from({ length: 17 }, (_, i) => ({ productId: `P${String(i + 1).padStart(3, "0")}`, quantity: 1 }));

    for (const bad of [
      many,
      [{ productId: "P001", quantity: 1 }, { productId: "P001", quantity: 2 }],
      [{ productId: "P001", quantity: 0 }],
      "P001",
    ]) {
      await expect(handlers.saveCart("alice", bad as typeof cart)).rejects.toMatchObject({ code: "invalid_input" });
    }
    expect(await handlers.saveCart("alice", many.slice(0, 16))).toHaveLength(16);
    expect(await handlers.saveCart("alice", [])).toEqual([]);
  });

  it("drops a damaged stored cart instead of failing", async () => {
    await handlers.createKeys("alice", "p1");
    const record = (await keystore.getRecord("alice"))!;
    await keystore.deleteRecord("alice");
    await keystore.addRecord({ ...record, cart: [{ productId: "P001", quantity: 2 }, { productId: "P002", quantity: "x" }, 7] });

    expect(await handlers.getCart("alice")).toEqual([{ productId: "P001", quantity: 2 }]);
  });
});

describe("user isolation", () => {
  it("gives every user their own keys", async () => {
    const alice = await handlers.createKeys("alice", "p1");
    const bob = await handlers.createKeys("bob", "p1");

    expect(bob.public_key).not.toBe(alice.public_key);
    expect(bob.relin_key).not.toBe(alice.relin_key);
    expect(alice.galois_keys).toHaveLength(4);
    expect(bob.galois_keys[0]).not.toBe(alice.galois_keys[0]);
    expect((await keystore.getRecord("bob"))!.keyset.sk).not.toBe((await keystore.getRecord("alice"))!.keyset.sk);
  });

  // CKKS does not detect a wrong key: decryption succeeds and yields noise.
  it("does not decrypt another user's ciphertext", async () => {
    await handlers.createKeys("alice", "p1");
    await handlers.createKeys("bob", "p1");
    const ct = await handlers.encryptScalar("alice", 12345.67);

    expect(Math.abs((await handlers.decryptScalar("bob", ct)) - 12345.67)).toBeGreaterThan(1);

    await restartWorker();
    expect(Math.abs((await handlers.decryptScalar("bob", ct)) - 12345.67)).toBeGreaterThan(1);
    expect(await handlers.decryptScalar("alice", ct)).toBeCloseTo(12345.67, 4);
  });

  it("does not read another user's transaction metadata", async () => {
    await handlers.createKeys("alice", "p1");
    await handlers.createKeys("bob", "p1");
    const ct = await handlers.encryptTransaction("alice", { items: [{ pid: "P001", qty: 3, dsc: "COMBO" }] });

    await expect(handlers.decryptTransaction("bob", ct)).rejects.toMatchObject({ code: "invalid_payload" });
  });

  it("uses each user's own keys when operations interleave", async () => {
    await handlers.createKeys("alice", "p1");
    await handlers.createKeys("bob", "p1");
    await handlers.createKeys("carol", "p2");
    await restartWorker();

    // Concurrent first use: each user's keys load from the store in parallel.
    const users = ["alice", "bob", "carol"] as const;
    const values = { alice: 111.5, bob: 222.25, carol: 333.75 };
    const cts = await Promise.all(users.map((u) => handlers.encryptScalar(u, values[u])));
    const plain = await Promise.all(users.map((u, i) => handlers.decryptScalar(u, cts[i])));

    users.forEach((u, i) => expect(plain[i]).toBeCloseTo(values[u], 4));

    // and nobody else's keys recover a user's value.
    for (const [i, owner] of users.entries()) {
      for (const other of users.filter((u) => u !== owner)) {
        const leaked = await handlers.decryptScalar(other, cts[i]).then(
          (v) => Math.abs(v - values[owner]) < 1,
          () => false,
        );
        expect(leaked, `${other} decrypted ${owner}'s ciphertext`).toBe(false);
      }
    }
  });

  it("leaves other users working when one user's keys are deleted", async () => {
    await handlers.createKeys("alice", "p1");
    await handlers.createKeys("bob", "p1");
    const ct = await handlers.encryptScalar("bob", 42);

    await handlers.deleteKeys("alice");

    await expect(handlers.encryptScalar("alice", 1)).rejects.toMatchObject({ code: "keys_not_found" });
    expect(await handlers.decryptScalar("bob", ct)).toBeCloseTo(42, 4);
    expect((await handlers.listUsers()).map((u) => u.user_id)).toEqual(["bob"]);
  });

  it("does not let a user replace another user's keys", async () => {
    await handlers.createKeys("alice", "p1");
    const ct = await handlers.encryptScalar("alice", 9.5);

    await handlers.createKeys("bob", "p1");
    await expect(handlers.createKeys("alice", "p1")).rejects.toMatchObject({ code: "user_exists_locally" });
    await expect(handlers.importKeys("alice", await handlers.exportKeys("bob"))).rejects.toMatchObject({
      code: "user_exists_locally",
    });

    await restartWorker();
    expect(await handlers.decryptScalar("alice", ct)).toBeCloseTo(9.5, 4);
  });
});
