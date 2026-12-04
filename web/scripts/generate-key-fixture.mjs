// Generates a TEST ONLY key bundle in tests/fixtures/keys/ using the real
// WASM bridge, in the same format as worker/bundle.ts writes on export.
//
//   make wasm && cd web && npm run fixtures:keys -- [profile] [--mismatched]
//
// profile defaults to p1. --mismatched writes a purposefully INVALID bundle:
// every file is well formed, but public.key belongs to a different keyset, so
// importing it must fail with keys_mismatch.
//
// The bundle contains a secret key. It must never be used for a real account.

import { writeFileSync } from "node:fs";
import { resolve } from "node:path";
import JSZip from "jszip";
import { REPO_DIR, caller, loadBridge } from "./lib/bridge.mjs";

const OUT_DIR = resolve(REPO_DIR, "tests/fixtures/keys");
const args = process.argv.slice(2);
const mismatched = args.includes("--mismatched");
const profile = args.find((a) => !a.startsWith("--")) ?? "p1";

const call = caller(await loadBridge());

const ref = call("genKeys", profile);
const keyset = call("saveKeyset", ref);
if (!call("validateKeyset", keyset)) throw new Error("generated keyset failed validation");

if (mismatched) {
  keyset.pk = call("saveKeyset", call("genKeys", profile)).pk;
  if (call("validateKeyset", keyset)) throw new Error("mismatched keyset unexpectedly validated");
}

const metadata = {
  format: "sisterpedia-keys",
  version: 2,
  user_id: "test-only",
  profile: keyset.profile,
  created_at: new Date().toISOString(),
  note: mismatched
    ? "TEST ONLY - INVALID on purpose: public.key belongs to a different keyset."
    : "TEST ONLY - not a real key. Never use it for a real account.",
};

const zip = new JSZip();
zip.file("metadata.json", JSON.stringify(metadata, null, 2));
zip.file("secret.key", Buffer.from(keyset.sk, "base64"));
zip.file("public.key", Buffer.from(keyset.pk, "base64"));
zip.file("relin.key", Buffer.from(keyset.rlk, "base64"));
keyset.gks.forEach((gk, i) => zip.file(`galois-${i}.key`, Buffer.from(gk, "base64")));

const out = resolve(OUT_DIR, `test-only-${profile}${mismatched ? "-invalid-mismatched" : ""}.zip`);
writeFileSync(out, await zip.generateAsync({ type: "nodebuffer", compression: "STORE" }));
console.log(`wrote ${out}`);
process.exit(0);
