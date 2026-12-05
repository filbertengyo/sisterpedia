import { beforeEach, describe, expect, it, vi } from "vitest";

const core = vi.hoisted(() => {
  const exchangeListeners = new Set<(e: unknown) => void>();
  const b64 = (tag: string) => `${tag}${"A".repeat(200)}`;
  return {
    b64,
    exchangeListeners,
    transactBatch: vi.fn(),
    getBalance: vi.fn(),
  };
});

vi.mock("./crypto/shop", () => {
  class ShopError extends Error {
    constructor(
      public code: string,
      message: string,
    ) {
      super(message);
    }
  }
  return {
    ShopError,
    getCatalog: async () => ({
      products: [
        { product_id: "P001", base_price: 12500 },
        { product_id: "P006", base_price: 35000 },
        { product_id: "P010", base_price: 30000 },
      ],
      discounts: [],
    }),
    onExchange: (l: (e: unknown) => void) => {
      core.exchangeListeners.add(l);
      return () => core.exchangeListeners.delete(l);
    },
    onRpc: () => () => undefined,
    transactBatch: core.transactBatch,
    getBalance: core.getBalance,
  };
});

const { createShop } = await import("./shop");

function emit(requestBody: unknown, responseBody: unknown) {
  for (const l of core.exchangeListeners) {
    l({ method: "POST", path: "/accounts/alice/transactions/batch", status: 201, ms: 5, requestBytes: 10, responseBytes: 10, requestBody, responseBody });
  }
}

beforeEach(() => {
  core.transactBatch.mockReset();
  core.getBalance.mockReset();
});

describe("GUI adapter transactBatch", () => {
  it("returns the cart lines and views of the ciphertexts that were sent and received", async () => {
    core.transactBatch.mockImplementation(async () => {
      emit(
        { items: [], enc_quantities: core.b64("Q"), enc_metadata: core.b64("M") },
        { transaction_id: "tx1", enc_total: core.b64("T"), enc_balance: core.b64("B") },
      );
      return { user_id: "alice", balance: 1, balance_raw: 1, negative: false, transaction_id: "tx1", total: 31000, total_raw: 31000.00001, warnings: [] };
    });
    const shop = createShop({ serverApi: "http://x" });
    const items = [
      { productId: "P001", quantity: 2, discountCode: "COMBO" },
      { productId: "P006", quantity: 1 },
    ];
    const r = await shop.transactBatch("alice", items);

    expect(core.transactBatch).toHaveBeenCalledWith({ userId: "alice", items });
    expect(r.lines).toEqual([
      { product_id: "P001", quantity: 2, discount_code: "COMBO" },
      { product_id: "P006", quantity: 1, discount_code: "NONE" },
    ]);
    expect(r.total).toBe(31000);
    expect(r.enc_quantities.preview.startsWith("QAAA")).toBe(true);
    expect(r.enc_metadata.preview.startsWith("MAAA")).toBe(true);
    expect(r.enc_total.preview.startsWith("TAAA")).toBe(true);
    expect(r.enc_balance.preview.startsWith("BAAA")).toBe(true);
    expect(await shop.getCiphertext(r.enc_quantities.ref)).toBe(core.b64("Q"));
    expect(r.meta?.requests.map((q) => q.path)).toEqual(["/accounts/alice/transactions/batch"]);
  });

  it("refuses a cart whose subtotal would overflow, before calling the core shop", async () => {
    const shop = createShop({ serverApi: "http://x" });
    // 35000 x 10 + 30000 x 6 = 530000
    await expect(
      shop.transactBatch("alice", [
        { productId: "P006", quantity: 10 },
        { productId: "P010", quantity: 6 },
      ]),
    ).rejects.toMatchObject({ code: "value_out_of_range" });
    expect(core.transactBatch).not.toHaveBeenCalled();
  });

  it("uses the last decrypted balance in the guard", async () => {
    core.getBalance.mockImplementation(async () => {
      emit(undefined, { enc_balance: core.b64("B") });
      return { user_id: "alice", balance: -400000, balance_raw: -400000, negative: true };
    });
    const shop = createShop({ serverApi: "http://x" });
    await shop.getBalance("alice");

    await expect(shop.transactBatch("alice", [{ productId: "P006", quantity: 3 }])).rejects.toMatchObject({
      code: "value_out_of_range",
    });
    expect(core.transactBatch).not.toHaveBeenCalled();
  });

  it("is what checkout uses for a cart of several lines", async () => {
    core.transactBatch.mockImplementation(async () => {
      emit(
        { items: [], enc_quantities: core.b64("Q"), enc_metadata: core.b64("M") },
        { transaction_id: "tx1", enc_total: core.b64("T"), enc_balance: core.b64("B") },
      );
      return { user_id: "alice", balance: 1, balance_raw: 1, negative: false, transaction_id: "tx1", total: 1, total_raw: 1, warnings: [] };
    });
    const shop = createShop({ serverApi: "http://x" });
    const r = await shop.checkout("alice", [
      { productId: "P001", quantity: 1 },
      { productId: "P006", quantity: 1 },
    ]);
    expect(r.endpoint).toBe("transactBatch");
    expect(r.enc_quantities.preview.startsWith("QAAA")).toBe(true);
    expect(core.transactBatch).toHaveBeenCalledOnce();
  });

  it("leaves unknown products to the core shop, which names the item", async () => {
    core.transactBatch.mockRejectedValue(Object.assign(new Error("items[1]: unknown product P099"), { code: "product_not_found" }));
    const shop = createShop({ serverApi: "http://x" });
    await expect(
      shop.transactBatch("alice", [
        { productId: "P001", quantity: 1 },
        { productId: "P099", quantity: 1 },
      ]),
    ).rejects.toMatchObject({ code: "product_not_found" });
    expect(core.transactBatch).toHaveBeenCalledOnce();
  });
});
