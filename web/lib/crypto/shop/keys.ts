import { assertUserId } from "../protocol";
import { rpc } from "./rpc";

/** Zip bundle with metadata.json, secret.key, public.key, relin.key. CONTAINS THE SECRET KEY. */
export async function exportKeys(userId: string): Promise<Blob> {
  assertUserId(userId);
  return rpc("exportKeys", userId);
}

export async function importKeys(userId: string, file: File): Promise<{ status: "imported"; profile: string }> {
  assertUserId(userId);
  const { profile } = await rpc("importKeys", userId, file);
  return { status: "imported", profile };
}
