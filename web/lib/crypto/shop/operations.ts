// Completed shop operations, reported with their plaintext inputs and the
// values decrypted from the server's answer. Observers (the audit module) are
// awaited, so their state is up to date when the operation returns, but they
// can never make the operation fail.

export interface DiscountRule {
  code: string;
  percent: number;
  fixed: number;
}

export type Operation =
  | { op: "activate"; userId: string; profile: string; balanceRaw: number }
  | { op: "balance"; userId: string; balanceRaw: number }
  | { op: "topup"; userId: string; amount: number; balanceRaw: number }
  | {
      op: "transact";
      userId: string;
      transactionId: string;
      lines: PurchaseLine[];
      totalRaw: number;
      balanceRaw: number;
    }
  | {
      op: "history";
      userId: string;
      items: {
        transactionId: string;
        createdAt: string;
        lines: { productId: string; quantity: number; discountCode: string }[];
        totalRaw: number;
      }[];
    };

/** One purchased item with the catalog values its bill was computed from. */
export interface PurchaseLine {
  productId: string;
  quantity: number;
  basePrice: number;
  discount: DiscountRule;
}

type OperationListener = (operation: Operation) => void | Promise<void>;

const listeners = new Set<OperationListener>();

/** Subscribes to every completed shop operation; returns the unsubscribe function. */
export function onOperation(listener: OperationListener): () => void {
  listeners.add(listener);
  return () => listeners.delete(listener);
}

/** Reports a completed operation and waits for every observer. Never throws. */
export async function emitOperation(operation: Operation): Promise<void> {
  for (const listener of listeners) {
    try {
      await listener(operation);
    } catch (err) {
      console.error(`observer of ${operation.op} failed`, err);
    }
  }
}
