const DB_NAME = "sisterpedia-keys";
const DB_VERSION = 1;
const STORE = "users";

export interface StoredKeyset {
  profile: string;
  sk: string; // b64
  pk: string; // b64
  rlk: string; // b64
  gks: string[]; // b64 each
}

export interface KeyRecord {
  user_id: string;
  keyset: StoredKeyset;
  created_at: string; // RFC 3339
  cart?: unknown[];
}

let dbPromise: Promise<IDBDatabase> | null = null;

function openDb(): Promise<IDBDatabase> {
  if (!dbPromise) {
    dbPromise = new Promise((resolve, reject) => {
      const req = indexedDB.open(DB_NAME, DB_VERSION);
      req.onupgradeneeded = () => {
        const db = req.result;
        if (!db.objectStoreNames.contains(STORE)) {
          db.createObjectStore(STORE, { keyPath: "user_id" });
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

async function run<T>(
  mode: IDBTransactionMode,
  op: (store: IDBObjectStore) => IDBRequest<T>,
): Promise<T> {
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

export async function getRecord(userId: string): Promise<KeyRecord | undefined> {
  return run<KeyRecord | undefined>("readonly", (s) => s.get(userId));
}

export async function listRecords(): Promise<KeyRecord[]> {
  return run<KeyRecord[]>("readonly", (s) => s.getAll());
}

/** Inserts a new record; fails if one already exists for the user. */
export async function addRecord(record: KeyRecord): Promise<void> {
  await run("readwrite", (s) => s.add(record));
}

/**
 * Replaces the cart of an existing record, in one transaction (read and
 * write), so it cannot recreate a record deleted in the meantime. Returns
 * false when the user has no record.
 */
export async function putCart(userId: string, cart: unknown[]): Promise<boolean> {
  const db = await openDb();
  return new Promise((resolve, reject) => {
    const tx = db.transaction(STORE, "readwrite");
    const store = tx.objectStore(STORE);
    let found = false;
    const get = store.get(userId);
    get.onsuccess = () => {
      const record = get.result as KeyRecord | undefined;
      if (!record) return;
      found = true;
      store.put({ ...record, cart });
    };
    tx.oncomplete = () => resolve(found);
    tx.onerror = () => reject(tx.error ?? get.error);
    tx.onabort = () => reject(tx.error ?? get.error);
  });
}

export async function deleteRecord(userId: string): Promise<void> {
  await run("readwrite", (s) => s.delete(userId));
}
