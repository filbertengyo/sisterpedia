"use client";

import { formatRaw, formatRupiah } from "@/lib/format";
import { useDev } from "./prefs";
import s from "./shop.module.css";

/** Decrypted value shown next to its ciphertext: rounded for display, raw CKKS value below. */
export function DecryptedValue({ label, value, raw, testId, money = true }: { label: string; value: number; raw: number; testId?: string; money?: boolean }) {
  const negative = value < 0;
  const dev = useDev();
  return (
    <div className={dev ? s.pane : s.stat} data-testid={testId}>
      <div className={s.paneLabel}>{dev ? `${label} (hasil dekripsi di browser)` : label}</div>
      <div className={`${s.value} ${negative ? s.negative : ""}`} data-testid={testId ? `${testId}-value` : undefined}>
        {money ? formatRupiah(value) : value}
      </div>
      {dev && (
        <div className={s.valueRaw} data-testid={testId ? `${testId}-raw` : undefined}>
          nilai mentah CKKS: {formatRaw(raw)}
        </div>
      )}
    </div>
  );
}
