// IndexedDB storage of the audit ledgers, one per user, kept apart from the
// keystore. A ledger holds plaintext money: it never leaves this browser.

const DB_NAME = "sisterpedia-audit";
const DB_VERSION = 1;
const STORE = "ledgers";

export interface AuditCheck {
  seq: number;
  at: string; // RFC 3339, local clock
  op: "activate" | "start" | "balance" | "topup" | "transact" | "history";
  /** What was compared. */
  field: "balance" | "total" | "metadata" | "transaction";
  transaction_id?: string;
  /** Exact reference value (decimal text), or null when there is none (unexpected transaction). */
  reference: string | null;
  /** Decrypted value, or null when the server did not return it (missing transaction). */
  observed: number | null;
  /** observed - reference: the CKKS error when the server is honest. */
  error: number | null;
  ok: boolean;
  issue?: "mismatch" | "missing" | "unexpected" | "metadata_mismatch" | "inexact_input";
  detail?: string;
}

export interface LedgerLine {
  product_id: string;
  quantity: number;
  discount_code: string;
}

export interface LedgerTransaction {
  transaction_id: string;
  lines: LedgerLine[];
  total: string;
}

interface LegacyLedgerTransaction {
  transaction_id: string;
  product_id: string;
  quantity: number;
  discount_code: string;
  total: string;
}

function upgrade(ledger: Ledger | undefined): Ledger | undefined {
  if (!ledger) return ledger;
  ledger.transactions = ledger.transactions.map((tx) => {
    if (Array.isArray(tx.lines)) return tx;
    const old = tx as unknown as LegacyLedgerTransaction;
    return {
      transaction_id: old.transaction_id,
      lines: [{ product_id: old.product_id, quantity: old.quantity, discount_code: old.discount_code }],
      total: old.total,
    };
  });
  return ledger;
}

export interface Ledger {
  user_id: string;
  started_at: string; // RFC 3339, local clock
  /** declared: starting balance given by the caller; decrypted: current balance rounded to cents. */
  origin: "declared" | "decrypted";
  /** Exact reference balance (decimal text, see exact.ts). */
  balance: string;
  transactions: LedgerTransaction[];
  /** IDs of the transactions that already existed when the audit started (not audited). */
  baseline: string[];
  checks: AuditCheck[];
}

let dbPromise: Promise<IDBDatabase> | null = null;

function openDb(): Promise<IDBDatabase> {
  if (!dbPromise) {
    dbPromise = new Promise((resolve, reject) => {
      const req = indexedDB.open(DB_NAME, DB_VERSION);
      req.onupgradeneeded = () => {
        if (!req.result.objectStoreNames.contains(STORE)) {
          req.result.createObjectStore(STORE, { keyPath: "user_id" });
        }
      };
      req.onsuccess = () => resolve(req.result);
      req.onerror = () => {
        dbPromise = null;
        reject(req.error);
      };
    });
  }
  return dbPromise;
}

async function run<T>(mode: IDBTransactionMode, op: (store: IDBObjectStore) => IDBRequest<T>): Promise<T> {
  const db = await openDb();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE, mode);
    const req = op(tx.objectStore(STORE));
    let result: T;
    req.onsuccess = () => {
      result = req.result;
    };
    tx.oncomplete = () => resolve(result);
    tx.onerror = () => reject(tx.error ?? req.error);
    tx.onabort = () => reject(tx.error ?? req.error);
  });
}

export async function getLedger(userId: string): Promise<Ledger | undefined> {
  return upgrade(await run<Ledger | undefined>("readonly", (s) => s.get(userId)));
}

export async function putLedger(ledger: Ledger): Promise<void> {
  await run("readwrite", (s) => s.put(ledger));
}

export async function deleteLedger(userId: string): Promise<void> {
  await run("readwrite", (s) => s.delete(userId));
}
