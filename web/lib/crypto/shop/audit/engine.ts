// Audit engine, independent of storage: applies a completed operation to a
// ledger and turns a ledger into a report. Used by the real shop (ledgers in
// IndexedDB, see index.ts) and by the mock shop (ledgers in memory).
//
// The reference is updated only from plaintext inputs, with exact arithmetic
// (exact.ts); decrypted values are only ever compared against it.

import { TOLERANCE } from "../config";
import type { Operation } from "../operations";
import { bill, errorOf, fromNoisyCents, fromNumber, fromText, toText } from "./exact";
import type { AuditCheck, Ledger } from "./store";

export type { AuditCheck, Ledger, LedgerLine, LedgerTransaction } from "./store";

export interface AuditReport {
  user_id: string;
  started_at: string;
  origin: Ledger["origin"];
  /** Exact reference balance (decimal text). */
  balance: string;
  transactions: Ledger["transactions"];
  checks: AuditCheck[];
  /** Checks that failed (error above the tolerance, missing/unexpected transactions, ...). */
  failures: number;
  /** Largest |observed - reference| over the numeric checks. */
  max_abs_error: number;
  tolerance: number;
}

/**
 * A new ledger. With `balance`: an exact, declared start (a new account, no
 * earlier transactions). Otherwise: a decrypted balance (`raw`) rounded to whole
 * cents, and the IDs of the transactions that already exist (`baseline`).
 */
export function newLedger(
  userId: string,
  start: { balance: number } | { raw: number; baseline: string[] },
): Ledger {
  const ledger: Ledger = {
    user_id: userId,
    started_at: new Date().toISOString(),
    origin: "balance" in start ? "declared" : "decrypted",
    balance: "0",
    transactions: [],
    baseline: "baseline" in start ? [...start.baseline] : [],
    checks: [],
  };
  if ("balance" in start) {
    const declared = fromNumber(start.balance);
    ledger.balance = toText(declared.units);
    if (!declared.exact) inexact(ledger, "start", `starting balance ${start.balance}`);
  } else {
    const units = fromNoisyCents(start.raw);
    ledger.balance = toText(units);
    compare(ledger, "start", "balance", units, start.raw);
  }
  return ledger;
}

function addCheck(ledger: Ledger, check: Omit<AuditCheck, "seq" | "at">): AuditCheck {
  const full: AuditCheck = { seq: ledger.checks.length + 1, at: new Date().toISOString(), ...check };
  ledger.checks.push(full);
  return full;
}

function compare(
  ledger: Ledger,
  op: AuditCheck["op"],
  field: "balance" | "total",
  reference: bigint,
  observed: number,
  transactionId?: string,
): void {
  const error = errorOf(observed, reference);
  const ok = Math.abs(error) <= TOLERANCE;
  addCheck(ledger, {
    op,
    field,
    ...(transactionId ? { transaction_id: transactionId } : {}),
    reference: toText(reference),
    observed,
    error,
    ok,
    ...(ok ? {} : { issue: "mismatch" as const }),
  });
}

function inexact(ledger: Ledger, op: AuditCheck["op"], what: string): void {
  addCheck(ledger, {
    op,
    field: op === "transact" ? "total" : "balance",
    reference: null,
    observed: null,
    error: null,
    ok: false,
    issue: "inexact_input",
    detail: `${what} has more than 12 decimals and was rounded in the reference`,
  });
}

export function apply(ledger: Ledger, operation: Operation): void {
  switch (operation.op) {
    case "activate":
    case "balance":
      compare(ledger, operation.op, "balance", fromText(ledger.balance), operation.balanceRaw);
      return;

    case "topup": {
      const amount = fromNumber(operation.amount);
      if (!amount.exact) inexact(ledger, "topup", `amount ${operation.amount}`);
      const balance = fromText(ledger.balance) + amount.units;
      ledger.balance = toText(balance);
      compare(ledger, "topup", "balance", balance, operation.balanceRaw);
      return;
    }

    case "transact": {
      let total = BigInt(0);
      for (const line of operation.lines) {
        const price = fromNumber(line.basePrice);
        const percent = fromNumber(line.discount.percent);
        const fixed = fromNumber(line.discount.fixed);
        const lineBill = bill(price.units, line.quantity, percent.units, fixed.units);
        if (!price.exact || !percent.exact || !fixed.exact || !lineBill.exact) {
          inexact(ledger, "transact", `bill of ${line.productId} x${line.quantity} ${line.discount.code}`);
        }
        total += lineBill.units;
      }
      const balance = fromText(ledger.balance) - total;
      ledger.balance = toText(balance);
      ledger.transactions.push({
        transaction_id: operation.transactionId,
        lines: operation.lines.map((l) => ({
          product_id: l.productId,
          quantity: l.quantity,
          discount_code: l.discount.code,
        })),
        total: toText(total),
      });
      compare(ledger, "transact", "total", total, operation.totalRaw, operation.transactionId);
      compare(ledger, "transact", "balance", balance, operation.balanceRaw, operation.transactionId);
      return;
    }

    case "history": {
      const seen = new Set<string>();
      for (const item of operation.items) {
        seen.add(item.transactionId);
        const tx = ledger.transactions.find((t) => t.transaction_id === item.transactionId);
        if (!tx) {
          // Transactions from before the audit started are not audited. Decided by ID,
          // never by the server's timestamps (clock skew, backdated forgeries).
          if (!ledger.baseline.includes(item.transactionId)) {
            addCheck(ledger, {
              op: "history",
              field: "transaction",
              transaction_id: item.transactionId,
              reference: null,
              observed: item.totalRaw,
              error: null,
              ok: false,
              issue: "unexpected",
              detail: "the server lists a transaction this browser did not make while auditing",
            });
          }
          continue;
        }
        compare(ledger, "history", "total", fromText(tx.total), item.totalRaw, tx.transaction_id);
        const expected = tx.lines.map((l) => `${l.product_id} x${l.quantity} ${l.discount_code}`).join(", ");
        const got = item.lines.map((l) => `${l.productId} x${l.quantity} ${l.discountCode}`).join(", ");
        addCheck(ledger, {
          op: "history",
          field: "metadata",
          transaction_id: tx.transaction_id,
          reference: null,
          observed: null,
          error: null,
          ok: expected === got,
          ...(expected === got ? {} : { issue: "metadata_mismatch" as const, detail: `expected ${expected}, got ${got}` }),
        });
      }
      for (const tx of ledger.transactions) {
        if (seen.has(tx.transaction_id)) continue;
        addCheck(ledger, {
          op: "history",
          field: "transaction",
          transaction_id: tx.transaction_id,
          reference: tx.total,
          observed: null,
          error: null,
          ok: false,
          issue: "missing",
          detail: "a transaction made while auditing is missing from the server's history",
        });
      }
      return;
    }
  }
}

export function toReport(ledger: Ledger): AuditReport {
  const errors = ledger.checks.map((c) => (c.error === null ? 0 : Math.abs(c.error)));
  return {
    user_id: ledger.user_id,
    started_at: ledger.started_at,
    origin: ledger.origin,
    balance: ledger.balance,
    transactions: ledger.transactions,
    checks: ledger.checks,
    failures: ledger.checks.filter((c) => !c.ok).length,
    max_abs_error: Math.max(0, ...errors),
    tolerance: TOLERANCE,
  };
}
