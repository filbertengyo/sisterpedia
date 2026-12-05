import { describe, expect, it, vi } from "vitest";
import { checkoutWith } from "./checkout";
import { createMockShop } from "./mock";
import type { CipherView, TransactBatchResult, TransactResult } from "./types";

const cv = (tag: string): CipherView => ({ preview: `${tag}...`, preview_body: tag, bytes: 1, b64_length: 4, ref: tag });

const balance = { user_id: "alice", balance: 1, balance_raw: 1, negative: false, enc_balance: cv("B") };

function fakeShop() {
  const single: TransactResult = {
    ...balance,
    transaction_id: "tx1",
    product_id: "P001",
    quantity: 2,
    discount_code: "COMBO",
    total: 22000,
    total_raw: 22000.0001,
    enc_total: cv("T"),
    enc_quantity: cv("Q"),
    enc_metadata: cv("M"),
    warnings: [],
  };
  const batch: TransactBatchResult = {
    ...balance,
    transaction_id: "tx2",
    lines: [
      { product_id: "P001", quantity: 2, discount_code: "COMBO" },
      { product_id: "P004", quantity: 1, discount_code: "NONE" },
    ],
    total: 31000,
    total_raw: 31000.0001,
    enc_total: cv("T"),
    enc_quantities: cv("V"),
    enc_metadata: cv("M"),
    warnings: ["insufficient_balance"],
  };
  return {
    transact: vi.fn(async () => single),
    transactBatch: vi.fn(async () => batch),
  };
}

describe("checkout", () => {
  it("buys a cart of one line through transact", async () => {
    const shop = fakeShop();
    const r = await checkoutWith(shop, "alice", [{ productId: "P001", quantity: 2, discountCode: "COMBO" }]);

    expect(shop.transact).toHaveBeenCalledWith("alice", "P001", 2, "COMBO");
    expect(shop.transactBatch).not.toHaveBeenCalled();
    expect(r).toMatchObject({
      endpoint: "transact",
      transaction_id: "tx1",
      lines: [{ product_id: "P001", quantity: 2, discount_code: "COMBO" }],
      total: 22000,
      enc_quantities: { ref: "Q" },
      enc_metadata: { ref: "M" },
      warnings: [],
    });
    expect(r).not.toHaveProperty("enc_quantity");
    expect(r).not.toHaveProperty("product_id");
  });

  it("buys a cart of several lines through transactBatch", async () => {
    const shop = fakeShop();
    const items = [
      { productId: "P001", quantity: 2, discountCode: "COMBO" },
      { productId: "P004", quantity: 1 },
    ];
    const r = await checkoutWith(shop, "alice", items);

    expect(shop.transactBatch).toHaveBeenCalledWith("alice", items);
    expect(shop.transact).not.toHaveBeenCalled();
    expect(r).toMatchObject({ endpoint: "transactBatch", transaction_id: "tx2", total: 31000, enc_quantities: { ref: "V" } });
    expect(r.lines).toHaveLength(2);
    expect(r.warnings).toEqual(["insufficient_balance"]);
  });

  it("refuses an empty cart without calling the shop", async () => {
    const shop = fakeShop();
    await expect(checkoutWith(shop, "alice", [])).rejects.toMatchObject({ code: "invalid_input" });
    expect(shop.transact).not.toHaveBeenCalled();
    expect(shop.transactBatch).not.toHaveBeenCalled();
  });

  it("passes errors of the purchase through", async () => {
    const shop = fakeShop();
    shop.transact.mockRejectedValue(Object.assign(new Error("unknown product"), { code: "product_not_found" }));
    await expect(checkoutWith(shop, "alice", [{ productId: "P099", quantity: 1 }])).rejects.toMatchObject({
      code: "product_not_found",
    });
  });
});

describe("checkout on the mock shop", () => {
  it("uses the single endpoint for one line and the batch endpoint for more", async () => {
    const shop = createMockShop();
    await shop.activate("alice", "p1");
    await shop.topup("alice", 200000);

    const one = await shop.checkout("alice", [{ productId: "P001", quantity: 2, discountCode: "COMBO" }]);
    expect(one.endpoint).toBe("transact");
    expect(one.meta?.requests[0].path).toBe("/accounts/alice/transactions");
    expect(one.total).toBe(22000);

    const many = await shop.checkout("alice", [
      { productId: "P004", quantity: 1 },
      { productId: "P003", quantity: 3, discountCode: "DISC10" },
    ]);
    expect(many.endpoint).toBe("transactBatch");
    expect(many.meta?.requests[0].path).toBe("/accounts/alice/transactions/batch");
    expect(many.total).toBe(56250);
    expect(many.balance).toBe(200000 - 22000 - 56250);

    const h = await shop.getHistory("alice");
    expect(h.items.map((i) => i.lines.length)).toEqual([1, 2]);
  });

  it("refuses an empty, oversized or repeated cart", async () => {
    const shop = createMockShop();
    await shop.activate("alice", "p1");
    const many = Array.from({ length: 17 }, (_, i) => ({ productId: `P${String(i + 1).padStart(3, "0")}`, quantity: 1 }));
    for (const items of [[], many, [{ productId: "P001", quantity: 1 }, { productId: "P001", quantity: 1 }]]) {
      await expect(shop.checkout("alice", items)).rejects.toMatchObject({ code: "invalid_input" });
    }
    expect((await shop.getHistory("alice")).items).toEqual([]);
  });
});
