import "fake-indexeddb/auto";
import { IDBFactory } from "fake-indexeddb";
import { beforeEach, describe, expect, it, vi } from "vitest";
import type * as Keystore from "./keystore";

let keystore: typeof Keystore;

// Each test gets an empty database and a fresh copy of the module
beforeEach(async () => {
  globalThis.indexedDB = new IDBFactory();
  vi.resetModules();
  keystore = await import("./keystore");
});

function record(userId: string, profile = "p1"): Keystore.KeyRecord {
  return {
    user_id: userId,
    keyset: { profile, sk: `sk-${userId}`, pk: `pk-${userId}`, rlk: `rlk-${userId}`, gks: [`gk0-${userId}`, `gk1-${userId}`] },
    created_at: "2026-12-02T00:00:00.000Z",
  };
}

function openRaw(name: string): Promise<IDBDatabase> {
  return new Promise((resolve, reject) => {
    const req = indexedDB.open(name);
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
}

describe("keystore", () => {
  it("replaces the cart of a record and keeps its keys", async () => {
    await keystore.addRecord(record("alice"));
    expect(await keystore.putCart("alice", [{ productId: "P001", quantity: 1 }])).toBe(true);
    expect(await keystore.getRecord("alice")).toEqual({ ...record("alice"), cart: [{ productId: "P001", quantity: 1 }] });
  });

  it("does not create a record when saving the cart of an unknown user", async () => {
    expect(await keystore.putCart("ghost", [{ productId: "P001", quantity: 1 }])).toBe(false);
    expect(await keystore.getRecord("ghost")).toBeUndefined();
  });

  it("returns undefined for a user with no keys", async () => {
    expect(await keystore.getRecord("alice")).toBeUndefined();
  });

  it("stores and reads back a record unchanged", async () => {
    await keystore.addRecord(record("alice"));
    expect(await keystore.getRecord("alice")).toEqual(record("alice"));
  });

  it("refuses to overwrite an existing record", async () => {
    await keystore.addRecord(record("alice", "p1"));
    await expect(keystore.addRecord(record("alice", "p2"))).rejects.toMatchObject({ name: "ConstraintError" });
    expect((await keystore.getRecord("alice"))?.keyset.profile).toBe("p1");
  });

  it("lists every record", async () => {
    await keystore.addRecord(record("bob"));
    await keystore.addRecord(record("alice", "p2"));
    const users = (await keystore.listRecords()).map((r) => [r.user_id, r.keyset.profile]);
    expect(users).toEqual([
      ["alice", "p2"],
      ["bob", "p1"],
    ]);
  });

  it("lists nothing when empty", async () => {
    expect(await keystore.listRecords()).toEqual([]);
  });

  it("deletes only the given user", async () => {
    await keystore.addRecord(record("alice"));
    await keystore.addRecord(record("bob"));
    await keystore.deleteRecord("alice");
    expect(await keystore.getRecord("alice")).toBeUndefined();
    expect(await keystore.getRecord("bob")).toEqual(record("bob"));
  });

  it("treats deleting a missing user as a no-op", async () => {
    await expect(keystore.deleteRecord("nobody")).resolves.toBeUndefined();
  });

  it("handles concurrent writes over one connection", async () => {
    const ids = Array.from({ length: 20 }, (_, i) => `user-${String(i).padStart(2, "0")}`);
    await Promise.all(ids.map((id) => keystore.addRecord(record(id))));
    expect((await keystore.listRecords()).map((r) => r.user_id)).toEqual(ids);
  });

  it("keeps records when the module is reloaded", async () => {
    await keystore.addRecord(record("alice"));
    vi.resetModules();
    const reloaded = await import("./keystore");
    expect(await reloaded.getRecord("alice")).toEqual(record("alice"));
  });

  it("uses the documented database layout", async () => {
    await keystore.addRecord(record("alice"));
    const db = await openRaw("sisterpedia-keys");
    try {
      expect([...db.objectStoreNames]).toEqual(["users"]);
      expect(db.transaction("users").objectStore("users").keyPath).toBe("user_id");
    } finally {
      db.close();
    }
  });

  it("retries opening the database after a failed open", async () => {
    const real = globalThis.indexedDB;
    const failing = {
      open: vi.fn(() => {
        const req = {} as { error: Error; onerror?: () => void };
        queueMicrotask(() => {
          req.error = new Error("blocked");
          req.onerror?.();
        });
        return req;
      }),
    };
    globalThis.indexedDB = failing as unknown as IDBFactory;

    await expect(keystore.getRecord("alice")).rejects.toThrow("blocked");

    globalThis.indexedDB = real;
    await keystore.addRecord(record("alice"));
    expect(await keystore.getRecord("alice")).toEqual(record("alice"));
    expect(failing.open).toHaveBeenCalledTimes(1);
  });
});
