import {
  ShopError,
  assertUserId,
  type ProfileInfo,
  type PublicArtifacts,
  type TransactionPlain,
  type WorkerApi,
} from "../protocol";
import { BridgeError, call, keysError } from "./bridge";
import { createBundle, parseBundle } from "./bundle";
import { forgetKeyset, rememberKeyset, withKeys } from "./keysets";
import { checkCartLines, readCartLines } from "../cart";
import { addRecord, deleteRecord, getRecord, listRecords, putCart, type StoredKeyset } from "./keystore";

type Handlers = {
  [M in keyof WorkerApi]: (...args: Parameters<WorkerApi[M]>) => Promise<ReturnType<WorkerApi[M]>>;
};

async function publicArtifacts(ref: string): Promise<PublicArtifacts> {
  const pub = await call<{ profile: string; pk: string; rlk: string; gks: string[] }>("exportPublic", ref);
  return {
    profile: pub.profile,
    public_key: pub.pk,
    relin_key: pub.rlk,
    galois_keys: pub.gks,
  };
}

async function ensureNoLocalKeys(userId: string): Promise<void> {
  if (await getRecord(userId)) {
    throw new ShopError("user_exists_locally", `keys for ${userId} already exist in this browser`);
  }
}

export const handlers: Handlers = {
  async init() {
    return { version: await call<string>("version") };
  },

  async profiles() {
    return call<ProfileInfo[]>("profiles");
  },

  async listUsers() {
    const records = await listRecords();
    return records.map((r) => ({ user_id: r.user_id, profile: r.keyset.profile }));
  },

  async createKeys(userId, profile) {
    assertUserId(userId);
    await ensureNoLocalKeys(userId);

    let ref: string;
    try {
      ref = await call<string>("genKeys", profile);
    } catch (err) {
      if (err instanceof BridgeError && err.code === "unknown_profile") {
        throw new ShopError("invalid_input", `unknown profile ${profile}`);
      }
      throw err;
    }

    const keyset = await call<StoredKeyset>("saveKeyset", ref);
    if (!(await call<boolean>("validateKeyset", keyset))) {
      throw new ShopError("keys_corrupt", "generated keyset failed validation");
    }

    await addRecord({ user_id: userId, keyset, created_at: new Date().toISOString() });
    rememberKeyset(userId, ref);

    return publicArtifacts(ref);
  },

  async deleteKeys(userId) {
    assertUserId(userId);
    forgetKeyset(userId);
    await deleteRecord(userId);
  },

  async encryptScalar(userId, x) {
    return withKeys(userId, (ref) => call<string>("encryptScalar", ref, x));
  },

  async encryptVector(userId, values) {
    return withKeys(userId, (ref) => call<string>("encryptVector", ref, values));
  },

  async decryptScalar(userId, ciphertext) {
    return withKeys(userId, (ref) => call<number>("decryptScalar", ref, ciphertext));
  },

  async encryptTransaction(userId, tx) {
    return withKeys(userId, (ref) => call<string>("encryptTransaction", ref, tx));
  },

  async decryptTransaction(userId, ciphertext) {
    return withKeys(userId, (ref) => call<TransactionPlain>("decryptTransaction", ref, ciphertext));
  },

  async getCart(userId) {
    assertUserId(userId);
    const record = await getRecord(userId);
    if (!record) throw new ShopError("keys_not_found", `no local keys for ${userId}`);
    return readCartLines(record.cart);
  },

  async saveCart(userId, lines) {
    assertUserId(userId);
    const record = await getRecord(userId);
    if (!record) throw new ShopError("keys_not_found", `no local keys for ${userId}`);
    const profile = (await call<ProfileInfo[]>("profiles")).find((p) => p.name === record.keyset.profile);
    if (!profile) throw new ShopError("keys_corrupt", `unknown profile ${record.keyset.profile}`);
    const cart = checkCartLines(lines, profile.maxCartItems);
    if (!(await putCart(userId, cart))) throw new ShopError("keys_not_found", `no local keys for ${userId}`);
    return cart;
  },

  async exportKeys(userId) {
    assertUserId(userId);
    const record = await getRecord(userId);
    if (!record) throw new ShopError("keys_not_found", `no local keys for ${userId}`);
    return createBundle(record);
  },

  async importKeys(userId, file) {
    assertUserId(userId);
    if (!(file instanceof Blob)) throw new ShopError("invalid_input", "expected a file");
    await ensureNoLocalKeys(userId);

    const { keyset, createdAt } = await parseBundle(file);

    let ref: string;
    try {
      ref = await call<string>("loadKeyset", keyset);
    } catch (err) {
      throw keysError(err);
    }

    await addRecord({ user_id: userId, keyset, created_at: createdAt ?? new Date().toISOString() });
    rememberKeyset(userId, ref);

    return { profile: keyset.profile };
  },
};
