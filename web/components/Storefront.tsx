"use client";

import { useState } from "react";
import { formatRupiah } from "@/lib/format";
import type { Product } from "@/lib/types";
import s from "./shop.module.css";

/** Crop from the catalog: the pan point stays in view and zoom scales around it. */
export function framing(p: Pick<Product, "zoom" | "pan_x" | "pan_y">): React.CSSProperties {
  const at = `${(p.pan_x ?? 0.5) * 100}% ${(p.pan_y ?? 0.5) * 100}%`;
  return { objectPosition: at, transformOrigin: at, transform: `scale(${Math.max(1, p.zoom ?? 1)})` };
}

/** Product picture from the catalog's static image_url, with a lettered placeholder when missing or broken. */
export function ProductImage({ product, size = "card" }: { product: Product; size?: "card" | "hero" | "thumb" }) {
  const [broken, setBroken] = useState(false);
  const cls = size === "thumb" ? s.thumb : size === "hero" ? s.heroImage : s.productImage;
  if (!product.image_url || broken) {
    return (
      <div className={`${cls} ${s.imagePlaceholder}`} aria-hidden="true">
        {product.name.charAt(0)}
      </div>
    );
  }
  const framed = product.zoom !== undefined || product.pan_x !== undefined || product.pan_y !== undefined;
  return (
    <div className={`${cls} ${framed ? s.framed : ""}`}>
      {/* eslint-disable-next-line @next/next/no-img-element */}
      <img
        src={product.image_url}
        alt={size === "thumb" ? "" : product.name}
        referrerPolicy="no-referrer"
        style={framed ? framing(product) : undefined}
        onError={() => setBroken(true)}
        data-testid={`product-image-${product.product_id}`}
      />
    </div>
  );
}

/** Catalog grid; each card opens the product's detail page. */
export function Storefront({ products, onOpen, compact = false }: { products: Product[]; onOpen: (productId: string) => void; compact?: boolean }) {
  return (
    <ul className={`${s.grid} ${compact ? s.gridCompact : ""}`} data-testid={compact ? undefined : "storefront"}>
      {products.map((p) => (
        <li key={p.product_id}>
          <button type="button" className={s.product} onClick={() => onOpen(p.product_id)} data-testid={compact ? undefined : `product-${p.product_id}`}>
            <ProductImage product={p} />
            <span className={s.productBody}>
              <span className={s.productName}>{p.name}</span>
              <span className={s.price}>{formatRupiah(p.base_price)}</span>
            </span>
          </button>
        </li>
      ))}
    </ul>
  );
}
