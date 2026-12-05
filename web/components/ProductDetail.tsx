"use client";

import { useState } from "react";
import { formatRupiah } from "@/lib/format";
import type { Product } from "@/lib/types";
import { validateQuantity } from "@/lib/validate";
import { useDev } from "./prefs";
import { ProductImage, Storefront } from "./Storefront";
import s from "./shop.module.css";

/** Product page: picture, price and quantity; puts the product in the cart. */
export function ProductDetail({
  product,
  others,
  qtyText,
  inCart,
  hasAccount,
  onQtyChange,
  onAdd,
  onOpenCart,
  onNeedAccount,
  onOpen,
}: {
  product: Product;
  others: Product[];
  qtyText: string;
  inCart: number;
  hasAccount: boolean;
  onQtyChange: (text: string) => void;
  onAdd: (quantity: number) => Promise<boolean>;
  onOpenCart: () => void;
  onNeedAccount: () => void;
  onOpen: (productId: string) => void;
}) {
  const dev = useDev();
  const [busy, setBusy] = useState(false);
  const [added, setAdded] = useState(false);
  const quantity = Number(qtyText);
  const vq = validateQuantity(quantity);

  function step(delta: number) {
    const next = (Number.isFinite(quantity) ? Math.trunc(quantity) : 1) + delta;
    if (next >= 1) onQtyChange(String(next));
  }

  async function add(e: React.FormEvent) {
    e.preventDefault();
    if (!vq.ok || busy) return;
    setBusy(true);
    setAdded(false);
    const ok = await onAdd(quantity);
    setBusy(false);
    if (ok) {
      setAdded(true);
      onQtyChange("1");
    }
  }

  return (
    <div className={s.page} data-testid="product-detail">
      <div className={s.detail}>
        <figure className={s.polaroid}>
          <ProductImage product={product} size="hero" />
          <figcaption>{product.name}</figcaption>
        </figure>
        <div className={s.detailInfo}>
          <h2 className={s.detailName}>{product.name}</h2>
          <p className={s.detailPrice}>{formatRupiah(product.base_price)}</p>
          {dev && <p className={s.small}>ID produk {product.product_id}, ID numerik {product.numeric_id} (dikemas ke metadata terenkripsi).</p>}

          <form className={s.buyBox} onSubmit={add}>
            <label className={s.field}>
              Jumlah
              <span className={s.stepper}>
                <button type="button" onClick={() => step(-1)} aria-label="Kurangi" disabled={!(quantity > 1)}>
                  −
                </button>
                <input
                  value={qtyText}
                  onChange={(e) => {
                    setAdded(false);
                    onQtyChange(e.target.value);
                  }}
                  inputMode="numeric"
                  data-testid="transact-qty"
                  aria-describedby="qty-error"
                />
                <button type="button" onClick={() => step(1)} aria-label="Tambah">
                  +
                </button>
              </span>
              {!vq.ok && (
                <span className={s.fieldError} id="qty-error">
                  {vq.message}
                </span>
              )}
            </label>
            <p className={s.subtotal}>
              Subtotal <b>{vq.ok ? formatRupiah(product.base_price * quantity) : "–"}</b>
            </p>
            {hasAccount ? (
              <button className={s.button} disabled={!vq.ok || busy} data-testid="add-to-cart">
                {busy ? "Menyimpan..." : "Masukkan ke keranjang"}
              </button>
            ) : (
              <div className={s.notice} data-testid="cart-need-account">
                Keranjang tersimpan bersama kunci akun Anda, jadi Anda perlu akun untuk berbelanja.{" "}
                <button type="button" className={s.linkButton} onClick={onNeedAccount}>
                  Buat akun
                </button>
              </div>
            )}
            {(added || inCart > 0) && hasAccount && (
              <p className={s.small} role="status" data-testid="cart-added">
                {added ? "Dimasukkan ke keranjang. " : ""}
                Di keranjang: {inCart}.{" "}
                <button type="button" className={s.linkButton} onClick={onOpenCart} data-testid="go-cart">
                  Lihat keranjang
                </button>
              </p>
            )}
          </form>
        </div>
      </div>

      {others.length > 0 && (
        <section className={s.related}>
          <h3 className={s.sectionTitle}>Produk lainnya</h3>
          <Storefront products={others} onOpen={onOpen} compact />
        </section>
      )}
    </div>
  );
}
