import { ShopError, assertUserId } from "../protocol";
import { getCatalog } from "./catalog";
import { MAX_VALUE } from "./config";
import { emitOperation } from "./operations";
import { rpc } from "./rpc";
import { server, userPath } from "./server";
import type { HistoryItem, TransactInput, TransactResult } from "./types";
import { assertAmount } from "./validate";
import { balanceView, cipherView, round2 } from "./views";

export async function transact(input: TransactInput): Promise<TransactResult> {
  const { userId, productId, quantity } = input;
  const discountCode = input.discountCode || undefined;

  assertUserId(userId);
  if (typeof productId !== "string" || productId === "") {
    throw new ShopError("invalid_input", "productId is required");
  }
  if (discountCode !== undefined && typeof discountCode !== "string") {
    throw new ShopError("invalid_input", "discountCode must be a string");
  }
  if (!Number.isInteger(quantity) || quantity < 1) {
    throw new ShopError("invalid_input", "quantity must be an integer >= 1");
  }
  assertAmount("quantity", quantity);

  const catalog = await getCatalog();
  const product = catalog.products.find((p) => p.product_id === productId);
  if (!product) throw new ShopError("product_not_found", `unknown product ${productId}`);
  const discount = catalog.discounts.find((d) => d.code === (discountCode ?? "NONE"));
  if (discountCode !== undefined && !discount) {
    throw new ShopError("discount_not_found", `unknown discount ${discountCode}`);
  }
  if (product.base_price * quantity > MAX_VALUE) {
    throw new ShopError("value_out_of_range", `total must not exceed ${MAX_VALUE}`);
  }

  const encQuantity = await rpc("encryptScalar", userId, quantity);
  const encMetadata = await rpc("encryptTransaction", userId, {
    pid: productId,
    qty: quantity,
    dsc: discountCode ?? "",
  });

  const res = await server<{ transaction_id: string; enc_total: string; enc_balance: string }>(
    userPath(userId, "/transactions"),
    {
      product_id: productId,
      discount_code: discountCode ?? null,
      enc_quantity: encQuantity,
      enc_metadata: encMetadata,
    },
  );

  const totalRaw = await rpc("decryptScalar", userId, res.enc_total);
  const balance = await balanceView(userId, res.enc_balance);
  await emitOperation({
    op: "transact",
    userId,
    transactionId: res.transaction_id,
    productId,
    quantity,
    basePrice: product.base_price,
    // No code means NONE on the server.
    discount: discount ?? { code: "NONE", percent: 0, fixed: 0 },
    totalRaw,
    balanceRaw: balance.balance_raw,
  });

  return {
    ...balance,
    transaction_id: res.transaction_id,
    total: round2(totalRaw),
    total_raw: totalRaw,
    enc_total: cipherView(res.enc_total),
    warnings: balance.negative ? ["insufficient_balance"] : [],
  };
}

export async function getHistory(userId: string): Promise<HistoryItem[]> {
  assertUserId(userId);
  const res = await server<{
    user_id: string;
    transactions: { transaction_id: string; enc_metadata: string; enc_total: string; created_at: string }[];
  }>(userPath(userId, "/transactions"));

  const items: HistoryItem[] = [];
  for (const tx of res.transactions) {
    const totalRaw = await rpc("decryptScalar", userId, tx.enc_total);

    let productId = "";
    let quantity = 0;
    let discountCode = "NONE";
    let warning: HistoryItem["warning"];
    try {
      const meta = await rpc("decryptTransaction", userId, tx.enc_metadata);
      productId = meta.productId;
      quantity = meta.quantity;
      discountCode = meta.discountId || "NONE";
      warning = meta.warning;
    } catch (err) {
      if (!(err instanceof ShopError) || err.code !== "invalid_payload") throw err;
      warning = "metadata_uncertain";
    }

    items.push({
      transaction_id: tx.transaction_id,
      created_at: tx.created_at,
      product_id: productId,
      quantity,
      discount_code: discountCode,
      total: round2(totalRaw),
      total_raw: totalRaw,
      enc_total: cipherView(tx.enc_total),
      enc_metadata: cipherView(tx.enc_metadata),
      warning,
    });
  }

  await emitOperation({
    op: "history",
    userId,
    items: items.map((it) => ({
      transactionId: it.transaction_id,
      createdAt: it.created_at,
      productId: it.product_id,
      quantity: it.quantity,
      discountCode: it.discount_code,
      totalRaw: it.total_raw,
    })),
  });
  return items;
}
