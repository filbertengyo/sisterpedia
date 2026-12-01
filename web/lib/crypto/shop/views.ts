// Turns ciphertexts and decrypted values into the shapes the GUI displays.

import { PREVIEW_LENGTH } from "./config";
import { rpc } from "./rpc";
import type { BalanceView, CipherView } from "./types";

/** Binary size of a Base64 payload. */
export function b64Bytes(b64: string): number {
  const padding = b64.endsWith("==") ? 2 : b64.endsWith("=") ? 1 : 0;
  return Math.floor((b64.length * 3) / 4) - padding;
}

export function cipherView(b64: string): CipherView {
  return {
    preview: b64.length > PREVIEW_LENGTH ? `${b64.slice(0, PREVIEW_LENGTH)}...` : b64,
    bytes: b64Bytes(b64),
  };
}

export function round2(x: number): number {
  return Math.round(x * 100) / 100 || 0; // `|| 0` turns -0 into 0
}

export async function balanceView(userId: string, encBalance: string): Promise<BalanceView> {
  const raw = await rpc("decryptScalar", userId, encBalance);
  const balance = round2(raw);
  return {
    user_id: userId,
    balance,
    balance_raw: raw,
    negative: balance < 0,
    enc_balance: cipherView(encBalance),
  };
}
