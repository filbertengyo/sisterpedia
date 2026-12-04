"use client";

import { useState } from "react";
import { getShop } from "@/lib/api";
import { formatRupiah } from "@/lib/format";
import type { Catalog, Product, TransactResult } from "@/lib/types";
import { estimateBill, validateQuantity } from "@/lib/validate";
import { BalanceCard } from "./BalanceCard";
import { CipherPreview } from "./CipherPreview";
import { DecryptedValue } from "./DecryptedValue";
import { useDev } from "./prefs";
import type { Runner } from "./runner";
import { ProductImage } from "./Storefront";
import s from "./shop.module.css";

function rule(percent: number, fixed: number): string {
  const parts: string[] = [];
  if (percent > 0) parts.push(`${Math.round(percent * 100)}%`);
  if (fixed > 0) parts.push(`potongan ${formatRupiah(fixed)}`);
  return parts.length ? parts.join(" + ") : "tanpa diskon";
}

/** Checkout: order summary, discount code and payment; shows the receipt after paying. */
export function Checkout({
  userId,
  product,
  qtyText,
  catalog,
  run,
  onEdit,
  onContinue,
  onOrders,
  onNeedAccount,
}: {
  userId: string;
  product: Product;
  qtyText: string;
  catalog: Catalog;
  run: Runner;
  onEdit: () => void;
  onContinue: () => void;
  onOrders: () => void;
  onNeedAccount: () => void;
}) {
  const dev = useDev();
  const [discount, setDiscount] = useState("NONE");
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<TransactResult | null>(null);

  const quantity = Number(qtyText);
  const vq = validateQuantity(quantity);
  const disc = catalog.discounts.find((d) => d.code === discount);
  const subtotal = vq.ok ? product.base_price * quantity : null;
  const estimate = disc && vq.ok ? estimateBill(product.base_price, quantity, disc.percent, disc.fixed) : null;

  async function pay(e: React.FormEvent) {
    e.preventDefault();
    if (!vq.ok || busy || !userId) return;
    setBusy(true);
    const r = await run("Bayar", () => getShop().transact(userId, product.product_id, quantity, discount));
    setBusy(false);
    if (r) setResult(r);
  }

  if (result) {
    return (
      <div className={s.card} data-testid="panel-transact">
        <div className={s.receiptHead}>
          <ProductImage product={product} size="thumb" />
          <div>
            <h2>Pesanan berhasil dibuat</h2>
            <p className={s.small} data-testid="transact-status">
              No. pesanan <span className={s.mono}>{result.transaction_id}</span>: {product.name} ({result.product_id}) × {result.quantity}, diskon {result.discount_code}
            </p>
          </div>
        </div>
        <div className={dev ? s.sideBySide : s.stats}>
          {dev && <CipherPreview label="Total tagihan" view={result.enc_total} testId="transact-total-ct" />}
          <DecryptedValue label="Total dibayar" value={result.total} raw={result.total_raw} testId="transact-total" />
        </div>
        <BalanceCard view={result} label="Sisa saldo" testId="transact-balance" />
        {dev && (
          <div className={s.sideBySide}>
            <CipherPreview label="Kuantitas terkirim" view={result.enc_quantity} />
            <CipherPreview label="Metadata terkirim [produk, qty, diskon]" view={result.enc_metadata} />
          </div>
        )}
        <div className={s.row}>
          <button type="button" className={s.button} onClick={onContinue} data-testid="receipt-continue">
            Belanja lagi
          </button>
          <button type="button" className={s.buttonGhost} onClick={onOrders}>
            Lihat pesanan
          </button>
        </div>
      </div>
    );
  }

  return (
    <form className={s.checkout} onSubmit={pay} data-testid="panel-transact">
      <div className={s.card}>
        <h2>Checkout</h2>
        <div className={s.lineItem}>
          <ProductImage product={product} size="thumb" />
          <div className={s.lineItemText}>
            <b>{product.name}</b>
            <span className={s.small}>
              {vq.ok ? quantity : qtyText} × {formatRupiah(product.base_price)}
            </span>
          </div>
          <button type="button" className={s.linkButton} onClick={onEdit}>
            Ubah
          </button>
        </div>
        {!vq.ok && <span className={s.fieldError}>{vq.message}</span>}
        <label className={s.field}>
          Kode diskon
          <select value={discount} onChange={(e) => setDiscount(e.target.value)} data-testid="transact-discount">
            {catalog.discounts.map((d) => (
              <option key={d.code} value={d.code}>
                {d.code === "NONE" ? "Tanpa kode diskon" : `${d.code}: ${rule(d.percent, d.fixed)}`}
              </option>
            ))}
          </select>
        </label>
        {dev && (
          <p className={s.hint}>
            Kuantitas dan metadata dikirim terenkripsi; ID produk dan kode diskon terbuka agar server dapat mencari harga. Server menghitung t = (p × q × (1 − d)) − k dengan dua perkalian ciphertext × ciphertext, lalu saldo ⊖ t.
          </p>
        )}
      </div>

      <aside className={`${s.card} ${s.summary}`}>
        <h3 className={s.sectionTitle}>Ringkasan</h3>
        <dl className={s.totals}>
          <dt>Subtotal</dt>
          <dd>{subtotal !== null ? formatRupiah(subtotal) : "–"}</dd>
          <dt>Diskon</dt>
          <dd>{subtotal !== null && estimate !== null && subtotal !== estimate ? `−${formatRupiah(subtotal - estimate)}` : "–"}</dd>
          <dt className={s.totalRow}>Perkiraan total</dt>
          <dd className={s.totalRow}>{estimate !== null ? formatRupiah(estimate) : "–"}</dd>
        </dl>
        {userId ? (
          <>
            <p className={s.small}>
              Dibayar dari saldo <b>{userId}</b>. Total akhir dihitung server tanpa melihat jumlah pesanan Anda.
            </p>
            <button className={s.button} disabled={busy || !vq.ok} data-testid="transact-submit">
              {busy ? "Memproses..." : "Bayar dengan saldo"}
            </button>
          </>
        ) : (
          <div className={s.notice}>
            Anda perlu akun untuk membayar.{" "}
            <button type="button" className={s.linkButton} onClick={onNeedAccount}>
              Buat akun
            </button>
          </div>
        )}
      </aside>
    </form>
  );
}
