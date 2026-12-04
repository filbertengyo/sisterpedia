import { ShopError, assertUserId } from "../protocol";
import { rpc } from "./rpc";
import { emitOperation } from "./operations";
import { server, userPath } from "./server";
import type { ActivateResult, BalanceView } from "./types";
import { assertAmount } from "./validate";
import { b64Bytes, balanceView } from "./views";

export async function activate(userId: string, profile: string): Promise<ActivateResult> {
  assertUserId(userId);
  if (typeof profile !== "string" || profile === "") throw new ShopError("invalid_input", "profile is required");

  const artifacts = await rpc("createKeys", userId, profile);
  let encBalance: string;
  try {
    const encZero = await rpc("encryptScalar", userId, 0);
    const res = await server<{ status: string; user_id: string; enc_balance: string }>("/accounts", {
      user_id: userId,
      profile: artifacts.profile,
      public_key: artifacts.public_key,
      relin_key: artifacts.relin_key,
      galois_keys: artifacts.galois_keys,
      enc_balance: encZero,
    });
    encBalance = res.enc_balance;
  } catch (err) {
    await rpc("deleteKeys", userId).catch(() => undefined);
    throw err;
  }

  const view = await balanceView(userId, encBalance);
  await emitOperation({ op: "activate", userId, profile: artifacts.profile, balanceRaw: view.balance_raw });

  return {
    status: "activated",
    profile: artifacts.profile,
    ...view,
    artifact_bytes: {
      public_key: b64Bytes(artifacts.public_key),
      relin_key: b64Bytes(artifacts.relin_key),
      galois_keys: artifacts.galois_keys.reduce((sum, gk) => sum + b64Bytes(gk), 0),
    },
  };
}

export async function getBalance(userId: string): Promise<BalanceView> {
  assertUserId(userId);
  const res = await server<{ user_id: string; enc_balance: string }>(userPath(userId, "/balance"));
  const view = await balanceView(userId, res.enc_balance);
  await emitOperation({ op: "balance", userId, balanceRaw: view.balance_raw });
  return view;
}

export async function topup(userId: string, amount: number): Promise<BalanceView> {
  assertUserId(userId);
  assertAmount("amount", amount);
  if (amount <= 0) throw new ShopError("invalid_input", "amount must be greater than 0");

  const encAmount = await rpc("encryptScalar", userId, amount);
  const res = await server<{ user_id: string; enc_balance: string }>(userPath(userId, "/topup"), {
    enc_amount: encAmount,
  });
  const view = await balanceView(userId, res.enc_balance);
  await emitOperation({ op: "topup", userId, amount, balanceRaw: view.balance_raw });
  return view;
}
