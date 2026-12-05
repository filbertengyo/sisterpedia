import "fake-indexeddb/auto";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { IDBFactory } from "fake-indexeddb";
import { beforeAll, beforeEach, describe, expect, it, vi } from "vitest";
import type * as Handlers from "./handlers";
import { loadWasmBridge } from "./testing/wasm";

const FIXTURES = resolve(__dirname, "../../../../tests/fixtures/keys");
const INVALID = "test-only-p1-invalid-mismatched.zip";

let handlers: typeof Handlers["handlers"];

function fixture(name: string): Blob {
  return new Blob([readFileSync(resolve(FIXTURES, name))]);
}

async function restartWorker() {
  vi.resetModules();
  handlers = (await import("./handlers")).handlers;
}

async function newBrowser() {
  globalThis.indexedDB = new IDBFactory();
  await restartWorker();
}

beforeAll(async () => {
  await loadWasmBridge();
}, 60_000);

beforeEach(async () => {
  await newBrowser();
});

describe.each(["p1", "p2"])("TEST ONLY %s bundle", (profile) => {
  const bundleName = `test-only-${profile}.zip`;

  it("imports and round-trips", async () => {
    expect(await handlers.importKeys("fixture-user", fixture(bundleName))).toEqual({ profile });

    const ct = await handlers.encryptScalar("fixture-user", 12345.67);
    expect(await handlers.decryptScalar("fixture-user", ct)).toBeCloseTo(12345.67, 4);
  }, 30_000);

  it("decrypts a ciphertext after the keys are unloaded and the bundle is loaded again", async () => {
    await handlers.importKeys("fixture-user", fixture(bundleName));
    const scalar = await handlers.encryptScalar("fixture-user", 4321.5);
    const tx = await handlers.encryptTransaction("fixture-user", { items: [{ pid: "P001", qty: 3, dsc: "COMBO" }] });

    await handlers.deleteKeys("fixture-user");
    await expect(handlers.decryptScalar("fixture-user", scalar)).rejects.toMatchObject({ code: "keys_not_found" });

    await restartWorker();
    await handlers.importKeys("fixture-user", fixture(bundleName));

    expect(await handlers.decryptScalar("fixture-user", scalar)).toBeCloseTo(4321.5, 4);
    expect(await handlers.decryptTransaction("fixture-user", tx)).toEqual({
      items: [{ productId: "P001", quantity: 3, discountId: "COMBO" }],
      warning: null,
    });
  }, 30_000);

  it("decrypts a ciphertext in another browser after export and import", async () => {
    await handlers.importKeys("fixture-user", fixture(bundleName));
    const ct = await handlers.encryptScalar("fixture-user", 777.25);
    const exported = await handlers.exportKeys("fixture-user");

    await newBrowser();
    await handlers.importKeys("other-user", exported);

    expect(await handlers.decryptScalar("other-user", ct)).toBeCloseTo(777.25, 4);
  }, 30_000);
});

describe("purposefully invalid bundle", () => {
  it("is rejected and stores nothing", async () => {
    await expect(handlers.importKeys("fixture-user", fixture(INVALID))).rejects.toMatchObject({
      code: "keys_mismatch",
    });
    expect(await handlers.listUsers()).toEqual([]);
    await expect(handlers.encryptScalar("fixture-user", 1)).rejects.toMatchObject({ code: "keys_not_found" });
  });

  it("does not disturb a user whose keys are already loaded", async () => {
    await handlers.importKeys("alice", fixture("test-only-p1.zip"));
    const ct = await handlers.encryptScalar("alice", 42);

    await expect(handlers.importKeys("bob", fixture(INVALID))).rejects.toMatchObject({ code: "keys_mismatch" });

    expect(await handlers.decryptScalar("alice", ct)).toBeCloseTo(42, 4);
    expect((await handlers.listUsers()).map((u) => u.user_id)).toEqual(["alice"]);
  });

  it("leaves the user free to import a valid bundle afterwards", async () => {
    await expect(handlers.importKeys("fixture-user", fixture(INVALID))).rejects.toMatchObject({
      code: "keys_mismatch",
    });

    expect(await handlers.importKeys("fixture-user", fixture("test-only-p1.zip"))).toEqual({ profile: "p1" });
    const ct = await handlers.encryptScalar("fixture-user", 5);
    expect(await handlers.decryptScalar("fixture-user", ct)).toBeCloseTo(5, 4);
  });
});
