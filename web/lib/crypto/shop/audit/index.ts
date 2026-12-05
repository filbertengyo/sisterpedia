// Audit mode: per user, keeps an exact reference of the balance and of every
// bill, computed only from plaintext inputs (amounts typed, catalog values),
// and compares each value decrypted from the server against it.
//
// - The reference never takes a decrypted value after the start, so CKKS
//   noise cannot leak into it; every comparison records observed - reference.
// - It adds no request of its own (except the balance read when it starts
//   from the current balance), so the server cannot tell who is audited.
// - The ledger holds plaintext money and stays in this browser (IndexedDB).

import { ShopError, assertUserId } from "../../protocol";
import { getBalance } from "../accounts";
import { onOperation } from "../operations";
import { getHistory } from "../transactions";
import { apply, newLedger, toReport, type AuditReport } from "./engine";
import { deleteLedger, getLedger, putLedger } from "./store";

export type { AuditCheck, AuditReport, Ledger, LedgerLine, LedgerTransaction } from "./engine";

// Ledger updates of one user run one after the other, in the order they were queued.
const queues = new Map<string, Promise<unknown>>();

function serialize<T>(userId: string, fn: () => Promise<T>): Promise<T> {
  const next = (queues.get(userId) ?? Promise.resolve()).then(fn, fn);
  const settled = next.catch(() => undefined);
  queues.set(userId, settled);
  void settled.then(() => {
    if (queues.get(userId) === settled) queues.delete(userId);
  });
  return next;
}

onOperation((operation) =>
  serialize(operation.userId, async () => {
    const ledger = await getLedger(operation.userId);
    if (!ledger) return; // audit mode is off for this user
    apply(ledger, operation);
    await putLedger(ledger);
  }),
);

/**
 * Turns audit mode on for a user.
 *
 * - With `balance`: the reference starts at exactly that amount and no
 *   request is made. Use `{ balance: 0 }` when creating an account, before or
 *   right after `activate`.
 * - Without: the current balance is read from the server (a normal
 *   CheckBalance), decrypted and rounded to whole cents; the rounding gap is
 *   recorded as the first check. The existing transactions are read too (a
 *   normal GetTransact) and left out of the audit. Needs the user's keys and
 *   an active account.
 */
export async function activate(userId: string, options: { balance?: number } = {}): Promise<AuditReport> {
  assertUserId(userId);
  if (await isActive(userId)) {
    throw new ShopError("invalid_input", `audit mode is already on for ${userId}; deactivate it first`);
  }

  let start: { balance: number } | { raw: number; baseline: string[] };
  if (options.balance !== undefined) {
    if (typeof options.balance !== "number" || !Number.isFinite(options.balance)) {
      throw new ShopError("invalid_input", "balance must be a number");
    }
    start = { balance: options.balance };
  } else {
    // Read before queueing: these report operations of this user, which would queue behind us.
    const raw = (await getBalance(userId)).balance_raw;
    const baseline = (await getHistory(userId)).map((t) => t.transaction_id);
    start = { raw, baseline };
  }

  return serialize(userId, async () => {
    if (await getLedger(userId)) {
      throw new ShopError("invalid_input", `audit mode is already on for ${userId}; deactivate it first`);
    }
    const ledger = newLedger(userId, start);
    await putLedger(ledger);
    return toReport(ledger);
  });
}

/** Turns audit mode off for a user and deletes the ledger. */
export async function deactivate(userId: string): Promise<void> {
  assertUserId(userId);
  await serialize(userId, () => deleteLedger(userId));
}

export async function isActive(userId: string): Promise<boolean> {
  assertUserId(userId);
  return (await getLedger(userId)) !== undefined;
}

/** The reference values and every check so far, or null when audit mode is off. */
export async function report(userId: string): Promise<AuditReport | null> {
  assertUserId(userId);
  const ledger = await serialize(userId, () => getLedger(userId));
  return ledger ? toReport(ledger) : null;
}
