"use client";

import { useState } from "react";
import { getShop } from "@/lib/api";
import { formatBytes } from "@/lib/format";
import type { ActivateResult, ProfileInfo } from "@/lib/types";
import { validateUserId } from "@/lib/validate";
import { CipherPreview } from "./CipherPreview";
import { DecryptedValue } from "./DecryptedValue";
import type { Runner } from "./runner";
import { useDev } from "./prefs";
import s from "./shop.module.css";

export function ActivateForm({ profiles, defaultProfile, run, onActivated }: { profiles: ProfileInfo[]; defaultProfile: string; run: Runner; onActivated: (userId: string) => void }) {
  const [userId, setUserId] = useState("");
  const [profile, setProfile] = useState(defaultProfile);
  const [touched, setTouched] = useState(false);
  const [busy, setBusy] = useState(false);
  const [result, setResult] = useState<ActivateResult | null>(null);
  const v = validateUserId(userId);
  const dev = useDev();

  async function submit(e: React.FormEvent) {
    e.preventDefault();
    setTouched(true);
    if (!v.ok || busy) return;
    setBusy(true);
    const r = await run("Activate", () => getShop().activate(userId, profile));
    setBusy(false);
    if (r) {
      setResult(r);
      onActivated(userId);
    }
  }

  const info = profiles.find((p) => p.name === profile);

  return (
    <div className={s.card} data-testid="panel-activate">
      <h2>Buat akun belanja</h2>
      <p className={s.hint}>
        {dev
          ? "Browser membangkitkan secret key, public key, relinearization key, dan galois key (rotasi), mengenkripsi saldo awal 0, lalu mengirim parameter publik, pk, rlk, galois key, dan Enc(0) ke server."
          : "Kunci akun dibuat dan disimpan di browser ini. Simpan cadangannya lewat bagian Kunci."}
      </p>
      <form className={s.form} onSubmit={submit}>
        <label className={s.field}>
          ID pengguna
          <input value={userId} onChange={(e) => setUserId(e.target.value.trim())} onBlur={() => setTouched(true)} placeholder="mis. vanessa" data-testid="activate-user" />
          {touched && !v.ok && <span className={s.fieldError}>{v.message}</span>}
        </label>
        <label className={s.field} hidden={!dev}>
          Profil parameter
          <select value={profile} onChange={(e) => setProfile(e.target.value)} data-testid="activate-profile">
            {profiles.map((p) => (
              <option key={p.name} value={p.name}>
                {p.name} (N=2^{p.logN}, level {p.maxLevel})
              </option>
            ))}
          </select>
        </label>
        <button className={s.button} disabled={busy} data-testid="activate-submit">
          {busy ? "Membuat kunci..." : "Buat akun"}
        </button>
      </form>
      {dev && info && (
        <p className={s.small}>
          {info.name}: LogN {info.logN}, {info.slots} slot, skala 2^{info.logDefaultScale}, log2(QP) ≈ {info.logQP.toFixed(0)}, batas nilai aman ±{info.maxValue.toLocaleString("id-ID")}
        </p>
      )}
      {result && (
        <>
          <div className={s.success} data-testid="activate-status">
            Akun <b>{result.user_id}</b> siap dipakai.{dev ? ` Status: ${result.status}, profil ${result.profile}.` : " Isi saldo di Dompet untuk mulai belanja."}
          </div>
          <div className={s.sideBySide} hidden={!dev}>
            <CipherPreview label="Saldo awal" view={result.enc_balance} testId="activate-ct" />
            <DecryptedValue label="Saldo awal" value={result.balance} raw={result.balance_raw} testId="activate-balance" />
          </div>
          <dl className={s.kv} hidden={!dev}>
            <dt>Public key (dikirim)</dt>
            <dd>{formatBytes(result.artifact_bytes.public_key)}</dd>
            <dt>Relinearization key (dikirim)</dt>
            <dd>{formatBytes(result.artifact_bytes.relin_key)}</dd>
            <dt>Galois key (dikirim)</dt>
            <dd>{formatBytes(result.artifact_bytes.galois_keys)}</dd>
          </dl>
        </>
      )}
    </div>
  );
}
