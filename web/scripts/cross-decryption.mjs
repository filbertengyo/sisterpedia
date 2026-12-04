// Cross-decryption experiment: several users each encrypt a value and a
// transaction log, then every user tries to decrypt every ciphertext. Mirrors
// the "user isolation" tests in web/lib/crypto/worker/handlers.test.ts, with
// the real WASM bridge, and records the raw results.
//
//   make wasm && cd web && npm run results:cross-decryption
//
// Writes tests/results/cross-decryption.json (all values) and
// tests/results/cross-decryption.md (tables). Keys are generated fresh on every
// run, so the noise values differ between runs; who can read what does not.

import { mkdirSync, writeFileSync } from "node:fs";
import { resolve } from "node:path";
import { BridgeError, REPO_DIR, caller, loadBridge } from "./lib/bridge.mjs";

const OUT_DIR = resolve(REPO_DIR, "tests/results");

const RECOVERY_THRESHOLD = 1;

const USERS = [
  { user: "alice", profile: "p1", value: 111.5, tx: { items: [{ pid: "P001", qty: 3, dsc: "COMBO" }, { pid: "P004", qty: 1, dsc: "" }] } },
  { user: "bob", profile: "p1", value: 222.25, tx: { items: [{ pid: "P002", qty: 1, dsc: "" }] } },
  { user: "carol", profile: "p2", value: 333.75, tx: { items: [{ pid: "P003", qty: 7, dsc: "DISC10" }] } },
];

const call = caller(await loadBridge());

function attempt(fn) {
  try {
    return { ok: true, value: fn() };
  } catch (err) {
    if (err instanceof BridgeError) return { ok: false, error: err.code };
    throw err;
  }
}

const started = Date.now();

const users = USERS.map((u) => {
  const ref = call("genKeys", u.profile);
  return {
    ...u,
    ref,
    scalarCt: call("encryptScalar", ref, u.value),
    txCt: call("encryptTransaction", ref, u.tx),
  };
});

const scalar = [];
const transaction = [];

for (const owner of users) {
  for (const reader of users) {
    const own = reader.user === owner.user;

    const s = attempt(() => call("decryptScalar", reader.ref, owner.scalarCt));
    const absError = s.ok ? Math.abs(s.value - owner.value) : null;
    scalar.push({
      owner: owner.user,
      reader: reader.user,
      own,
      plaintext: owner.value,
      decrypted: s.ok ? s.value : null,
      abs_error: absError,
      error: s.ok ? null : s.error,
      recovered: s.ok && absError < RECOVERY_THRESHOLD,
    });

    const t = attempt(() => call("decryptTransaction", reader.ref, owner.txCt));
    const expected = owner.tx.items.map((i) => ({ productId: i.pid, quantity: i.qty, discountId: i.dsc }));
    transaction.push({
      owner: owner.user,
      reader: reader.user,
      own,
      plaintext: expected,
      decrypted: t.ok ? t.value : null,
      error: t.ok ? null : t.error,
      recovered:
        t.ok &&
        t.value.items.length === expected.length &&
        t.value.items.every(
          (item, i) =>
            item.productId === expected[i].productId &&
            item.quantity === expected[i].quantity &&
            item.discountId === expected[i].discountId,
        ),
    });
  }
}

const isolated = [...scalar, ...transaction].every((r) => r.recovered === r.own);

const result = {
  generated_at: new Date().toISOString(),
  bridge_version: call("version"),
  duration_ms: Date.now() - started,
  recovery_threshold: RECOVERY_THRESHOLD,
  users: USERS.map(({ user, profile, value, tx }) => ({ user, profile, value, tx })),
  isolated,
  scalar,
  transaction,
};

function cell(r, kind) {
  if (r.error) return `rejected (\`${r.error}\`)`;
  if (kind === "scalar") {
    const v = r.decrypted.toPrecision(6);
    return r.recovered ? `**${v}** (err ${r.abs_error.toExponential(1)})` : `${v} — not recovered`;
  }
  const text = r.decrypted.items.map((d) => `${d.productId || "∅"} × ${d.quantity} / ${d.discountId || "NONE"}`).join(", ");
  return r.recovered ? `**${text}**` : `${text} — not recovered`;
}

function table(rows, kind) {
  const names = users.map((u) => u.user);
  const lines = [
    `| ciphertext of ↓ / decrypted by → | ${names.join(" | ")} |`,
    `|---|${names.map(() => "---").join("|")}|`,
  ];
  for (const owner of users) {
    const row = names.map((reader) => cell(rows.find((r) => r.owner === owner.user && r.reader === reader), kind));
    lines.push(`| ${owner.user} (${owner.profile}) | ${row.join(" | ")} |`);
  }
  return lines.join("\n");
}

const markdown = `# Cross-decryption results

Generated ${result.generated_at} by \`web/scripts/cross-decryption.mjs\` with ${result.bridge_version}.

Each user encrypts a scalar and a transaction log with their own freshly
generated keys; every user then tries to decrypt every ciphertext. A
ciphertext counts as recovered when a scalar decrypts to within
${RECOVERY_THRESHOLD} of the plaintext, or a transaction log decrypts to the
same product, quantity and discount.

**Isolation holds: ${isolated ? "yes" : "NO"}** — ${
  isolated
    ? "every ciphertext is recovered by its owner and by nobody else."
    : "see the tables below for the cells that break it."
}

Users: ${USERS.map((u) => `${u.user} (${u.profile}, value ${u.value})`).join(", ")}.

## Scalars

CKKS does not detect a wrong key: decrypting with another user's key of the
same profile succeeds and yields noise. Across profiles the bridge rejects the
ciphertext before decrypting.

${table(scalar, "scalar")}

## Transaction logs

The log's header (magic number and length) does not survive a wrong key, so
foreign logs are rejected instead of returning noise.

${table(transaction, "transaction")}
`;

mkdirSync(OUT_DIR, { recursive: true });
writeFileSync(resolve(OUT_DIR, "cross-decryption.json"), `${JSON.stringify(result, null, 2)}\n`);
writeFileSync(resolve(OUT_DIR, "cross-decryption.md"), markdown);
console.log(`isolation holds: ${isolated}`);
console.log(`wrote ${resolve(OUT_DIR, "cross-decryption.json")}`);
console.log(`wrote ${resolve(OUT_DIR, "cross-decryption.md")}`);
process.exit(isolated ? 0 : 1);
