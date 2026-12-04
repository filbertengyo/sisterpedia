"use client";

import { formatRupiah } from "@/lib/format";
import type { Product } from "@/lib/types";
import { validateQuantity } from "@/lib/validate";
import { useDev } from "./prefs";
import { ProductImage, Storefront } from "./Storefront";
import s from "./shop.module.css";

/** Product page: picture, price and quantity; continues to checkout. */
export function ProductDetail({
  product,
  others,
  qtyText,
  onQtyChange,
  onCheckout,
  onOpen,
}: {
  product: Product;
  others: Product[];
  qtyText: string;
  onQtyChange: (text: string) => void;
  onCheckout: () => void;
  onOpen: (productId: string) => void;
}) {
  const dev = useDev();
  const quantity = Number(qtyText);
  const vq = validateQuantity(quantity);

  function step(delta: number) {
    const next = (Number.isFinite(quantity) ? Math.trunc(quantity) : 1) + delta;
    if (next >= 1) onQtyChange(String(next));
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

          <form
            className={s.buyBox}
            onSubmit={(e) => {
              e.preventDefault();
              if (vq.ok) onCheckout();
            }}
          >
            <label className={s.field}>
              Jumlah
              <span className={s.stepper}>
                <button type="button" onClick={() => step(-1)} aria-label="Kurangi" disabled={!(quantity > 1)}>
                  −
                </button>
                <input value={qtyText} onChange={(e) => onQtyChange(e.target.value)} inputMode="numeric" data-testid="transact-qty" aria-describedby="qty-error" />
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
            <button className={s.button} disabled={!vq.ok} data-testid="product-checkout">
              Lanjut ke checkout
            </button>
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
