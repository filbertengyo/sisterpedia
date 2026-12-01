import "fake-indexeddb/auto";
import { readFileSync } from "node:fs";
import { resolve } from "node:path";
import { IDBFactory } from "fake-indexeddb";
import { beforeAll, beforeEach, expect, it, vi } from "vitest";
import type * as Handlers from "./handlers";
import { loadWasmBridge } from "./testing/wasm";

const FIXTURES = resolve(__dirname, "../../../../tests/fixtures/keys");

let handlers: typeof Handlers["handlers"];

beforeAll(async () => {
  await loadWasmBridge();
}, 60_000);

beforeEach(async () => {
  globalThis.indexedDB = new IDBFactory();
  vi.resetModules();
  handlers = (await import("./handlers")).handlers;
});

it.each(["p1", "p2"])(
  "imports the TEST ONLY %s bundle and round-trips with it",
  async (profile) => {
    const bundle = new Blob([readFileSync(resolve(FIXTURES, `test-only-${profile}.zip`))]);

    expect(await handlers.importKeys("fixture-user", bundle)).toEqual({ profile });

    const ct = await handlers.encryptScalar("fixture-user", 12345.67);
    expect(await handlers.decryptScalar("fixture-user", ct)).toBeCloseTo(12345.67, 4);
  },
  30_000,
);

it("rejects the purposefully invalid bundle and stores nothing", async () => {
  const bundle = new Blob([readFileSync(resolve(FIXTURES, "test-only-p1-invalid-mismatched.zip"))]);

  await expect(handlers.importKeys("fixture-user", bundle)).rejects.toMatchObject({ code: "keys_mismatch" });
  expect(await handlers.listUsers()).toEqual([]);
  await expect(handlers.encryptScalar("fixture-user", 1)).rejects.toMatchObject({ code: "keys_not_found" });
});
