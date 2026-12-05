import { describe, expect, it, vi } from "vitest";
import { addLine, createCartStore, estimateCart, removeLine, setLineDiscount, setLineQuantity } from "./cart";
import { checkCartLines, readCartLines } from "./crypto/cart";
import { createMockShop } from "./mock";
import type { CartItem, Catalog } from "./types";

const LIMIT = 16;
const pid = (i: number) => `P${String(i).padStart(3, "0")}`;

describe("cart rules", () => {
  it("keeps one line per product, adding to its quantity and keeping or replacing its discount", () => {
    let lines = addLine([], { productId: "P001", quantity: 2, discountCode: "COMBO" }, LIMIT);
    lines = addLine(lines, { productId: "P002", quantity: 1 }, LIMIT);
    lines = addLine(lines, { productId: "P001", quantity: 3 }, LIMIT);
    expect(lines).toEqual([
      { productId: "P001", quantity: 5, discountCode: "COMBO" },
      { productId: "P002", quantity: 1 },
    ]);
    lines = addLine(lines, { productId: "P001", quantity: 1, discountCode: "DISC10" }, LIMIT);
    expect(lines[0]).toEqual({ productId: "P001", quantity: 6, discountCode: "DISC10" });
  });

  it("changes and removes lines without touching the input", () => {
    const start: readonly CartItem[] = Object.freeze([
      { productId: "P001", quantity: 2, discountCode: "COMBO" },
      { productId: "P002", quantity: 1 },
    ]);
    let lines = setLineQuantity(start, "P002", 7);
    lines = setLineDiscount(lines, "P001", "NONE");
    lines = setLineDiscount(lines, "P002", "FLAT500");
    expect(lines).toEqual([
      { productId: "P001", quantity: 2 },
      { productId: "P002", quantity: 7, discountCode: "FLAT500" },
    ]);
    expect(removeLine(lines, "P001")).toEqual([{ productId: "P002", quantity: 7, discountCode: "FLAT500" }]);
    expect(start[0]).toEqual({ productId: "P001", quantity: 2, discountCode: "COMBO" });
  });

  it("refuses bad input and a full cart", () => {
    const full = Array.from({ length: LIMIT }, (_, i) => ({ productId: pid(i + 1), quantity: 1 }));
    expect(() => addLine(full, { productId: "P017", quantity: 1 }, LIMIT)).toThrow(/paling banyak 16/);
    expect(addLine(full, { productId: "P001", quantity: 1 }, LIMIT)[0].quantity).toBe(2); // existing product still fits

    const bad: [() => unknown, RegExp][] = [
      [() => addLine([], { productId: "P001", quantity: 0 }, LIMIT), /minimal 1/],
      [() => addLine([], { productId: "P001", quantity: 1.5 }, LIMIT), /bilangan bulat/],
      [() => addLine([{ productId: "P001", quantity: 999 }], { productId: "P001", quantity: 2 }, LIMIT), /maksimal 1000/],
      [() => addLine([], { productId: "", quantity: 1 }, LIMIT), /productId/],
      [() => setLineQuantity(full, "P001", 0), /minimal 1/],
      [() => setLineQuantity(full, "P099", 1), /not in the cart/],
    ];
    for (const [f, message] of bad) expect(f).toThrow(message);
  });

  it("estimates the bill from the public catalog", () => {
    const catalog: Catalog = {
      products: [
        { product_id: "P001", numeric_id: 1, name: "a", base_price: 12500 },
        { product_id: "P004", numeric_id: 4, name: "b", base_price: 9000 },
      ],
      discounts: [
        { code: "NONE", numeric_id: 0, percent: 0, fixed: 0 },
        { code: "COMBO", numeric_id: 3, percent: 0.1, fixed: 500 },
      ],
    };
    expect(
      estimateCart(
        [
          { productId: "P001", quantity: 2, discountCode: "COMBO" },
          { productId: "P004", quantity: 1 },
          { productId: "P099", quantity: 1 },
        ],
        catalog,
      ),
    ).toEqual({ subtotal: 34000, total: 31000, unknown: ["P099"] });
  });
});

describe("stored cart lines", () => {
  it("are checked before saving", () => {
    expect(checkCartLines([{ productId: "P001", quantity: 2, discountCode: "NONE", extra: 1 }], LIMIT)).toEqual([
      { productId: "P001", quantity: 2 },
    ]);
    const bad: [unknown, RegExp][] = [
      ["P001", /list of lines/],
      [[{ productId: "P001", quantity: 0 }], /line 0 quantity/],
      [[{ productId: "P001", quantity: 1001 }], /line 0 quantity/],
      [[{ productId: "", quantity: 1 }], /line 0 has no productId/],
      [[{ productId: "P001", quantity: 1, discountCode: 3 }], /line 0 has an invalid discountCode/],
      [[{ productId: "P001", quantity: 1 }, { productId: "P001", quantity: 2 }], /line 1: product P001 is already/],
      [Array.from({ length: 17 }, (_, i) => ({ productId: pid(i + 1), quantity: 1 })), /at most 16 products, got 17/],
    ];
    for (const [lines, message] of bad) expect(() => checkCartLines(lines, LIMIT)).toThrow(message);
  });

  it("are read back leniently", () => {
    expect(readCartLines(undefined)).toEqual([]);
    expect(
      readCartLines([
        { productId: "P001", quantity: 2, discountCode: "COMBO" },
        { productId: "P001", quantity: 9 },
        { productId: "P002", quantity: -1 },
        null,
        { productId: "P005", quantity: 1, extra: "dropped" },
      ]),
    ).toEqual([
      { productId: "P001", quantity: 2, discountCode: "COMBO" },
      { productId: "P005", quantity: 1 },
    ]);
  });
});

describe("cart store (on the mock shop)", () => {
  async function setup() {
    const shop = createMockShop();
    await shop.activate("alice", "p1");
    await shop.activate("bob", "p1");
    return { shop, store: createCartStore(shop) };
  }

  it("keeps one cart per user, stored with the user", async () => {
    const { shop, store } = await setup();
    await store.change("alice", (l) => addLine(l, { productId: "P001", quantity: 2, discountCode: "COMBO" }, LIMIT));
    await store.change("bob", (l) => addLine(l, { productId: "P004", quantity: 1 }, LIMIT));

    expect(await shop.getCart("alice")).toEqual([{ productId: "P001", quantity: 2, discountCode: "COMBO" }]);
    expect(await shop.getCart("bob")).toEqual([{ productId: "P004", quantity: 1 }]);
    expect(store.peek("alice")).toEqual([{ productId: "P001", quantity: 2, discountCode: "COMBO" }]);

    await store.clear("alice");
    expect(await shop.getCart("alice")).toEqual([]);
    expect(await shop.getCart("bob")).toHaveLength(1);
  });

  it("is deleted with the user's local keys", async () => {
    const { shop, store } = await setup();
    await store.change("alice", (l) => addLine(l, { productId: "P001", quantity: 1 }, LIMIT));
    await store.change("bob", (l) => addLine(l, { productId: "P002", quantity: 1 }, LIMIT));

    await shop.deleteLocalKeys("alice");
    await expect(store.load("alice")).rejects.toMatchObject({ code: "keys_not_found" });
    await expect(store.change("alice", (l) => l.slice())).rejects.toMatchObject({ code: "keys_not_found" });

    // the same account opened again from its key file starts with an empty cart
    await shop.importKeys("alice", new Blob(["keys"]));
    expect(await store.load("alice")).toEqual([]);
    expect(await shop.getCart("bob")).toEqual([{ productId: "P002", quantity: 1 }]);
  });

  it("applies quick changes one after the other", async () => {
    const { shop, store } = await setup();
    await Promise.all(
      [1, 2, 3, 1].map((i) => store.change("alice", (l) => addLine(l, { productId: pid(i), quantity: 1 }, LIMIT))),
    );
    expect(await shop.getCart("alice")).toEqual([
      { productId: "P001", quantity: 2 },
      { productId: "P002", quantity: 1 },
      { productId: "P003", quantity: 1 },
    ]);
  });

  it("leaves the cart unchanged when a change is refused", async () => {
    const { shop, store } = await setup();
    await store.change("alice", (l) => addLine(l, { productId: "P001", quantity: 1 }, LIMIT));
    const seen = vi.fn();
    store.subscribe(seen);

    await expect(store.change("alice", (l) => setLineQuantity(l, "P001", 0))).rejects.toMatchObject({ code: "invalid_input" });
    const many = Array.from({ length: 17 }, (_, i) => ({ productId: pid(i + 1), quantity: 1 }));
    await expect(store.change("alice", () => many)).rejects.toMatchObject({ code: "invalid_input" });

    expect(await shop.getCart("alice")).toEqual([{ productId: "P001", quantity: 1 }]);
    expect(store.peek("alice")).toEqual([{ productId: "P001", quantity: 1 }]);
    expect(seen).not.toHaveBeenCalled();
  });
});
