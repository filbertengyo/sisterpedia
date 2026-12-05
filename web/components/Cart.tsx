"use client";

import { useState } from "react";
import { getShop } from "@/lib/api";
import { estimateCart, removeLine, setLineDiscount, setLineQuantity, type CartStore } from "@/lib/cart";
import { MAX_LINE_QUANTITY } from "@/lib/crypto/cart";
import { formatRupiah } from "@/lib/format";
import { ShopError, type CartItem, type Catalog, type CheckoutResult, type Discount, type Product } from "@/lib/types";
import { estimateBill, validateQuantity } from "@/lib/validate";
import { BalanceCard } from "./BalanceCard";
import { CipherPreview } from "./CipherPreview";
import { DecryptedValue } from "./DecryptedValue";
import { useDev } from "./prefs";
import type { Runner } from "./runner";
import { ProductImage } from "./Storefront";
import s from "./shop.module.css";

function rule(d: Discount): string {
  const parts: string[] = [];
  if (d.percent > 0) parts.push(`${Math.round(d.percent * 100)}%`);
  if (d.fixed > 0) parts.push(`potongan ${formatRupiah(d.fixed)}`);
  return parts.length ? parts.join(" + ") : "tanpa diskon";
}

const same = (a: readonly CartItem[], b: readonly CartItem[]) => JSON.stringify(a) === JSON.stringify(b);

export function Cart({
  userId,
  lines,
  limit,
  catalog,
  store,
  run,
  onShop,
  onOrders,
  onNeedAccount,
}: {
  userId: string;
  lines: readonly CartItem[];
  limit: number;
  catalog: Catalog;
  store: CartStore;
  run: Runner;
  onShop: () => void;
  onOrders: () => void;
  onNeedAccount: () => void;
}) {
  const dev = useDev();
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<CheckoutResult | null>(null);
  const [notCleared, setNotCleared] = useState(false);

  const est = estimateCart(lines, catalog);
  const product = (id: string) => catalog.products.find((p) => p.product_id === id);

  const edit = (label: string, f: (l: readonly CartItem[]) => CartItem[]) => run(label, () => store.change(userId, f));

  async function pay() {
    if (busy || !userId || lines.length === 0) return;
    setBusy(true);
    setNotCleared(false);
    const shown = lines;
    const r = await run("Bayar", async () => {
      const stored = await store.load(userId);
      if (!same(stored, shown)) {
        throw new ShopError("invalid_input", "Keranjang baru saja berubah (mungkin di tab lain). Periksa isinya, lalu bayar lagi.");
      }
      return getShop().checkout(userId, stored);
    });
    if (r) {
      setResult(r);
      try {
        await store.clear(userId);
      } catch {
        setNotCleared(true);
      }
    }
    setBusy(false);
  }

  if (result) {
    return (
      <Receipt
        result={result}
        catalog={catalog}
        notCleared={notCleared}
        dev={dev}
        onShop={() => {
          setResult(null);
          onShop();
        }}
        onOrders={onOrders}
      />
    );
  }

  if (!userId) {
    return (
      <div className={s.notice} data-testid="panel-transact">
        Keranjang tersimpan bersama kunci akun Anda, jadi Anda perlu akun untuk berbelanja.{" "}
        <button type="button" className={s.linkButton} onClick={onNeedAccount}>
          Buat akun
        </button>
      </div>
    );
  }

  if (lines.length === 0) {
    return (
      <div className={`${s.card} ${s.cartEmpty}`} data-testid="panel-transact">
        <h2>Keranjang masih kosong</h2>
        <p className={s.hint}>Buka produk di katalog, pilih jumlahnya, lalu masukkan ke keranjang.</p>
        <button type="button" className={s.button} onClick={onShop} data-testid="cart-shop">
          Lihat katalog
        </button>
      </div>
    );
  }

  return (
    <div className={s.checkout} data-testid="panel-transact">
      <section className={s.card} aria-labelledby="cart-title">
        <div className={s.cartHead}>
          <h2 id="cart-title">Keranjang</h2>
          <span className={s.small} data-testid="cart-capacity">
            {lines.length} dari {limit} produk
          </span>
        </div>
        <ul className={s.cartList}>
          {lines.map((line) => (
            <CartRow
              key={line.productId}
              line={line}
              product={product(line.productId)}
              discounts={catalog.discounts}
              disabled={busy}
              onQuantity={(q) => edit("Ubah jumlah", (l) => setLineQuantity(l, line.productId, q))}
              onDiscount={(code) => edit("Ubah diskon", (l) => setLineDiscount(l, line.productId, code))}
              onRemove={() => edit("Keluarkan dari keranjang", (l) => removeLine(l, line.productId))}
            />
          ))}
        </ul>
        {dev && (
          <p className={s.hint}>
            {lines.length === 1
              ? "Satu produk: dibayar lewat POST /transactions. Kuantitas dan metadata dikirim terenkripsi; server menghitung t = (p × q × (1 − d)) − k."
              : `${lines.length} produk: dibayar lewat POST /transactions/batch. Semua kuantitas dikemas ke satu ciphertext (satu slot per produk); server mengalikan slot demi slot dengan harga dan diskon, lalu menjumlahkan slot dengan rotasi.`}
          </p>
        )}
      </section>

      <aside className={`${s.card} ${s.summary}`} aria-label="Ringkasan belanja">
        <h3 className={s.sectionTitle}>Ringkasan</h3>
        <ul className={s.receiptLines} data-testid="cart-receipt">
          {lines.map((line) => {
            const p = product(line.productId);
            const d = catalog.discounts.find((x) => x.code === (line.discountCode ?? "NONE"));
            const gross = p ? p.base_price * line.quantity : null;
            const net = p && d ? estimateBill(p.base_price, line.quantity, d.percent, d.fixed) : null;
            return (
              <li key={line.productId}>
                <span>
                  {line.quantity} × {p?.name ?? line.productId}
                </span>
                <span>{gross !== null ? formatRupiah(gross) : "–"}</span>
                {gross !== null && net !== null && net !== gross && (
                  <>
                    <span className={s.receiptSub}>{line.discountCode}</span>
                    <span className={s.receiptSub}>−{formatRupiah(gross - net)}</span>
                  </>
                )}
              </li>
            );
          })}
        </ul>
        <dl className={s.totals}>
          <dt>Subtotal</dt>
          <dd>{formatRupiah(est.subtotal)}</dd>
          <dt className={s.totalRow}>Perkiraan total</dt>
          <dd className={s.totalRow} data-testid="cart-estimate">
            {formatRupiah(est.total)}
          </dd>
        </dl>
        {est.unknown.length > 0 && (
          <p className={s.fieldError}>Produk atau diskon {est.unknown.join(", ")} tidak ada di katalog. Keluarkan dulu dari keranjang.</p>
        )}
        <p className={s.small}>
          Dibayar dari saldo <b>{userId}</b>. Total akhir dihitung server tanpa melihat jumlah pesanan Anda.
        </p>
        <button type="button" className={s.button} disabled={busy || est.unknown.length > 0} onClick={pay} data-testid="transact-submit">
          {busy ? "Memproses..." : "Bayar dengan saldo"}
        </button>
      </aside>
    </div>
  );
}

function CartRow({
  line,
  product,
  discounts,
  disabled,
  onQuantity,
  onDiscount,
  onRemove,
}: {
  line: CartItem;
  product: Product | undefined;
  discounts: Discount[];
  disabled: boolean;
  onQuantity: (q: number) => void;
  onDiscount: (code: string) => void;
  onRemove: () => void;
}) {
  const id = line.productId;
  const [draft, setDraft] = useState<string | null>(null);
  const text = draft ?? String(line.quantity);
  const v = validateQuantity(Number(text), MAX_LINE_QUANTITY);

  function commit() {
    if (draft !== null && v.ok && Number(draft) !== line.quantity) onQuantity(Number(draft));
    setDraft(null);
  }

  return (
    <li className={s.cartLine} data-testid={`cart-line-${id}`}>
      {product ? <ProductImage product={product} size="thumb" /> : <div className={`${s.thumb} ${s.imagePlaceholder}`} aria-hidden="true" />}
      <div className={s.cartLineName}>
        <b>{product?.name ?? id}</b>
        <span className={s.small}>{product ? `${formatRupiah(product.base_price)} per produk` : "tidak ada di katalog"}</span>
      </div>
      <button type="button" className={`${s.linkButton} ${s.cartRemove}`} onClick={onRemove} disabled={disabled} data-testid={`cart-remove-${id}`}>
        Keluarkan
      </button>
      <div className={s.cartControls}>
        <label className={s.field}>
          Jumlah
          <span className={s.stepper}>
            <button type="button" onClick={() => onQuantity(line.quantity - 1)} aria-label={`Kurangi ${product?.name ?? id}`} disabled={disabled || line.quantity <= 1}>
              −
            </button>
            <input
              value={text}
              onChange={(e) => setDraft(e.target.value)}
              onBlur={commit}
              onKeyDown={(e) => {
                if (e.key === "Enter") {
                  e.preventDefault();
                  commit();
                }
              }}
              inputMode="numeric"
              disabled={disabled}
              data-testid={`cart-qty-${id}`}
            />
            <button type="button" onClick={() => onQuantity(line.quantity + 1)} aria-label={`Tambah ${product?.name ?? id}`} disabled={disabled || line.quantity >= MAX_LINE_QUANTITY}>
              +
            </button>
          </span>
          {!v.ok && <span className={s.fieldError}>{v.message}</span>}
        </label>
        <label className={s.field}>
          Kode diskon
          <select value={line.discountCode ?? "NONE"} onChange={(e) => onDiscount(e.target.value)} disabled={disabled} data-testid={`cart-discount-${id}`}>
            {discounts.map((d) => (
              <option key={d.code} value={d.code}>
                {d.code === "NONE" ? "Tanpa kode diskon" : `${d.code}: ${rule(d)}`}
              </option>
            ))}
          </select>
        </label>
      </div>
    </li>
  );
}

function Receipt({
  result,
  catalog,
  notCleared,
  dev,
  onShop,
  onOrders,
}: {
  result: CheckoutResult;
  catalog: Catalog;
  notCleared: boolean;
  dev: boolean;
  onShop: () => void;
  onOrders: () => void;
}) {
  const name = (id: string) => catalog.products.find((p) => p.product_id === id)?.name ?? id;
  const batch = result.endpoint === "transactBatch";
  return (
    <div className={s.card} data-testid="panel-transact">
      <h2>Pesanan berhasil dibuat</h2>
      <p className={s.small} data-testid="transact-status">
        No. pesanan <span className={s.mono}>{result.transaction_id}</span>, {result.lines.length} produk
      </p>
      <ul className={s.receiptItems} data-testid="receipt-lines">
        {result.lines.map((l) => (
          <li key={l.product_id}>
            {name(l.product_id)} ({l.product_id}) × {l.quantity}
            {l.discount_code !== "NONE" && <span className={s.small}>, diskon {l.discount_code}</span>}
          </li>
        ))}
      </ul>
      {notCleared && (
        <div className={s.warning} data-testid="cart-not-cleared">
          Pembayaran berhasil, tetapi keranjang belum dikosongkan. Keluarkan produknya sebelum membayar lagi agar tidak terbeli dua kali.
        </div>
      )}
      <div className={dev ? s.sideBySide : s.stats}>
        {dev && <CipherPreview label="Total tagihan" view={result.enc_total} testId="transact-total-ct" />}
        <DecryptedValue label="Total dibayar" value={result.total} raw={result.total_raw} testId="transact-total" />
      </div>
      <BalanceCard view={result} label="Sisa saldo" testId="transact-balance" />
      {dev && (
        <>
          <p className={s.small} data-testid="transact-endpoint">
            Dibayar lewat <span className={s.mono}>POST {batch ? "/transactions/batch" : "/transactions"}</span>
            {batch ? `: ${result.lines.length} kuantitas dalam satu ciphertext.` : ": satu kuantitas."}
          </p>
          <div className={s.sideBySide}>
            <CipherPreview label={batch ? "Vektor kuantitas terkirim (satu slot per produk)" : "Kuantitas terkirim"} view={result.enc_quantities} />
            <CipherPreview label="Metadata terkirim" view={result.enc_metadata} />
          </div>
        </>
      )}
      <div className={s.row}>
        <button type="button" className={s.button} onClick={onShop} data-testid="receipt-continue">
          Belanja lagi
        </button>
        <button type="button" className={s.buttonGhost} onClick={onOrders}>
          Lihat pesanan
        </button>
      </div>
    </div>
  );
}
