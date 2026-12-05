import { ShopError, type CartItem, type CheckoutResult, type Shop } from "./types";

export async function checkoutWith(
  shop: Pick<Shop, "transact" | "transactBatch">,
  userId: string,
  items: readonly CartItem[],
): Promise<CheckoutResult> {
  if (!Array.isArray(items) || items.length === 0) {
    throw new ShopError("invalid_input", "Keranjang kosong.");
  }

  if (items.length === 1) {
    const [item] = items;
    const r = await shop.transact(userId, item.productId, item.quantity, item.discountCode);
    const { product_id, quantity, discount_code, enc_quantity, ...rest } = r;
    return {
      ...rest,
      endpoint: "transact",
      lines: [{ product_id, quantity, discount_code }],
      enc_quantities: enc_quantity,
    };
  }

  const r = await shop.transactBatch(userId, [...items]);
  return { ...r, endpoint: "transactBatch" };
}
