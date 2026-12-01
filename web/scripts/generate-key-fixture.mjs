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

import { readFileSync, writeFileSync } from "node:fs";
import { dirname, resolve } from "node:path";
import { fileURLToPath, pathToFileURL } from "node:url";
import JSZip from "jszip";

const WEB_DIR = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const OUT_DIR = resolve(WEB_DIR, "../tests/fixtures/keys");
const args = process.argv.slice(2);
const mismatched = args.includes("--mismatched");
const profile = args.find((a) => !a.startsWith("--")) ?? "p1";

await import(pathToFileURL(resolve(WEB_DIR, "public/wasm_exec.js")).href);
const go = new globalThis.Go();
const { instance } = await WebAssembly.instantiate(readFileSync(resolve(WEB_DIR, "public/crypto.wasm")), go.importObject);
void go.run(instance);
const bridge = globalThis.sisterpedia;

function call(name, ...args) {
  const res = bridge[name](...args);
  if (!res.ok) throw new Error(`${name}: ${res.error.code}: ${res.error.message}`);
  return res.value;
}

const ref = call("genKeys", profile);
const keyset = call("saveKeyset", ref);
if (!call("validateKeyset", keyset)) throw new Error("generated keyset failed validation");

if (mismatched) {
  keyset.pk = call("saveKeyset", call("genKeys", profile)).pk;
  if (call("validateKeyset", keyset)) throw new Error("mismatched keyset unexpectedly validated");
}

const metadata = {
  format: "sisterpedia-keys",
  version: 1,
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

const out = resolve(OUT_DIR, `test-only-${profile}${mismatched ? "-invalid-mismatched" : ""}.zip`);
writeFileSync(out, await zip.generateAsync({ type: "nodebuffer", compression: "STORE" }));
console.log(`wrote ${out}`);
process.exit(0);
