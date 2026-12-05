import { assertUserId } from "../protocol";
import { deleteLedger } from "./audit/store";
import { rpc } from "./rpc";

/** Zip bundle with metadata.json, secret.key, public.key, relin.key, galois-<i>.key. CONTAINS THE SECRET KEY. */
export async function exportKeys(userId: string): Promise<Blob> {
  assertUserId(userId);
  return rpc("exportKeys", userId);
}

export async function importKeys(userId: string, file: File): Promise<{ status: "imported"; profile: string }> {
  assertUserId(userId);
  const { profile } = await rpc("importKeys", userId, file);
  return { status: "imported", profile };
}

/** Deletes the keys of a user from this browser (irreversible unless they were exported), with their cart, and their audit ledger. */
export async function deleteLocalKeys(userId: string): Promise<void> {
  assertUserId(userId);
  await rpc("deleteKeys", userId);
  await deleteLedger(userId);
}
