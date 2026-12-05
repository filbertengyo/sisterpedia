import { ShopError, assertUserId } from "../protocol";
import { getCatalog } from "./catalog";
import { MAX_VALUE } from "./config";
import { emitOperation, type PurchaseLine } from "./operations";
import { rpc } from "./rpc";
import { server, userPath } from "./server";
import type { CartItem, HistoryItem, TransactBatchInput, TransactInput, TransactResult } from "./types";
import { assertAmount } from "./validate";
import { balanceView, cipherView, round2 } from "./views";

type Catalog = Awaited<ReturnType<typeof getCatalog>>;

interface CheckedLine {
  productId: string;
  quantity: number;
  discountCode: string | undefined;
  line: PurchaseLine;
}

function checkLine(catalog: Catalog, item: CartItem, at = ""): CheckedLine {
  const { productId, quantity } = item;
  const discountCode = item.discountCode || undefined;

  if (typeof productId !== "string" || productId === "") {
    throw new ShopError("invalid_input", `${at}productId is required`);
  }
  if (discountCode !== undefined && typeof discountCode !== "string") {
    throw new ShopError("invalid_input", `${at}discountCode must be a string`);
  }
  if (!Number.isInteger(quantity) || quantity < 1) {
    throw new ShopError("invalid_input", `${at}quantity must be an integer >= 1`);
  }
  assertAmount("quantity", quantity);

  const product = catalog.products.find((p) => p.product_id === productId);
  if (!product) throw new ShopError("product_not_found", `${at}unknown product ${productId}`);
  const discount = catalog.discounts.find((d) => d.code === (discountCode ?? "NONE"));
  if (discountCode !== undefined && !discount) {
    throw new ShopError("discount_not_found", `${at}unknown discount ${discountCode}`);
  }

  return {
    productId,
    quantity,
    discountCode,
    line: {
      productId,
      quantity,
      basePrice: product.base_price,
      discount: discount ?? { code: "NONE", percent: 0, fixed: 0 },
    },
  };
}

function assertSubtotal(lines: CheckedLine[]): void {
  const subtotal = lines.reduce((sum, l) => sum + l.line.basePrice * l.quantity, 0);
  if (subtotal > MAX_VALUE) {
    throw new ShopError("value_out_of_range", `total must not exceed ${MAX_VALUE}`);
  }
}

async function finish(
  userId: string,
  lines: CheckedLine[],
  res: { transaction_id: string; enc_total: string; enc_balance: string },
): Promise<TransactResult> {
  const totalRaw = await rpc("decryptScalar", userId, res.enc_total);
  const balance = await balanceView(userId, res.enc_balance);
  await emitOperation({
    op: "transact",
    userId,
    transactionId: res.transaction_id,
    lines: lines.map((l) => l.line),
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

function encryptLog(userId: string, lines: CheckedLine[]): Promise<string> {
  return rpc("encryptTransaction", userId, {
    items: lines.map((l) => ({ pid: l.productId, qty: l.quantity, dsc: l.discountCode ?? "" })),
  });
}

/** Buys one product (POST /accounts/{id}/transactions). */
export async function transact(input: TransactInput): Promise<TransactResult> {
  const { userId } = input;
  assertUserId(userId);

  const checked = checkLine(await getCatalog(), input);
  assertSubtotal([checked]);

  const encQuantity = await rpc("encryptScalar", userId, checked.quantity);
  const encMetadata = await encryptLog(userId, [checked]);

  const res = await server<{ transaction_id: string; enc_total: string; enc_balance: string }>(
    userPath(userId, "/transactions"),
    {
      product_id: checked.productId,
      discount_code: checked.discountCode ?? null,
      enc_quantity: encQuantity,
      enc_metadata: encMetadata,
    },
  );

  return finish(userId, [checked], res);
}

async function cartLimit(userId: string): Promise<number> {
  const user = (await rpc("listUsers")).find((u) => u.user_id === userId);
  if (!user) throw new ShopError("keys_not_found", `no keys for ${userId} in this browser`);
  const profile = (await rpc("profiles")).find((p) => p.name === user.profile);
  if (!profile) throw new ShopError("keys_corrupt", `unknown profile ${user.profile}`);
  return profile.maxCartItems;
}

/** Buys a cart in one purchase (POST /accounts/{id}/transactions/batch) */
export async function transactBatch(input: TransactBatchInput): Promise<TransactResult> {
  const { userId, items } = input;
  assertUserId(userId);

  if (!Array.isArray(items) || items.length === 0) {
    throw new ShopError("invalid_input", "the cart is empty");
  }
  const limit = await cartLimit(userId);
  if (items.length > limit) {
    throw new ShopError("invalid_input", `the cart holds at most ${limit} items, got ${items.length}`);
  }

  const catalog = await getCatalog();
  const seen = new Set<string>();
  const lines = items.map((item, i) => {
    const checked = checkLine(catalog, item, `items[${i}]: `);
    if (seen.has(checked.productId)) {
      throw new ShopError("invalid_input", `items[${i}]: product ${checked.productId} is already in the cart`);
    }
    seen.add(checked.productId);
    return checked;
  });
  assertSubtotal(lines);

  const encQuantities = await rpc(
    "encryptVector",
    userId,
    lines.map((l) => l.quantity),
  );
  const encMetadata = await encryptLog(userId, lines);

  const res = await server<{ transaction_id: string; enc_total: string; enc_balance: string }>(
    userPath(userId, "/transactions/batch"),
    {
      items: lines.map((l) => ({ product_id: l.productId, discount_code: l.discountCode ?? null })),
      enc_quantities: encQuantities,
      enc_metadata: encMetadata,
    },
  );

  return finish(userId, lines, res);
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

    let lines: HistoryItem["lines"] = [];
    let warning: HistoryItem["warning"];
    try {
      const meta = await rpc("decryptTransaction", userId, tx.enc_metadata);
      lines = meta.items.map((item) => ({
        product_id: item.productId,
        quantity: item.quantity,
        discount_code: item.discountId || "NONE",
      }));
      warning = meta.warning;
    } catch (err) {
      if (!(err instanceof ShopError) || err.code !== "invalid_payload") throw err;
      warning = "metadata_uncertain";
    }

    items.push({
      transaction_id: tx.transaction_id,
      created_at: tx.created_at,
      lines,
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
      lines: it.lines.map((l) => ({ productId: l.product_id, quantity: l.quantity, discountCode: l.discount_code })),
      totalRaw: it.total_raw,
    })),
  });
  return items;
}
