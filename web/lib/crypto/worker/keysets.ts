import { ShopError, assertUserId } from "../protocol";
import { call, ciphertextError, keysError } from "./bridge";
import { getRecord } from "./keystore";

const refs = new Map<string, Promise<string>>();

function keysetRef(userId: string): Promise<string> {
  let ref = refs.get(userId);
  if (!ref) {
    ref = (async () => {
      const record = await getRecord(userId);
      if (!record) throw new ShopError("keys_not_found", `no local keys for ${userId}`);
      try {
        return await call<string>("loadKeyset", record.keyset);
      } catch (err) {
        throw keysError(err);
      }
    })();
    refs.set(userId, ref);
    ref.catch(() => refs.delete(userId));
  }
  return ref;
}

/** Runs a bridge operation with the user's keyset, loading it if needed. */
export async function withKeys<T>(userId: string, op: (ref: string) => Promise<T>): Promise<T> {
  assertUserId(userId);
  const ref = await keysetRef(userId);
  try {
    return await op(ref);
  } catch (err) {
    throw ciphertextError(err);
  }
}

/** Records a keyset that is already loaded into the bridge. */
export function rememberKeyset(userId: string, ref: string): void {
  refs.set(userId, Promise.resolve(ref));
}

export function forgetKeyset(userId: string): void {
  refs.delete(userId);
}
