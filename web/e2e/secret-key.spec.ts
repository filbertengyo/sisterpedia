import fs from "node:fs";
import { expect, test, type Page, type Route, type TestInfo } from "@playwright/test";
import JSZip from "jszip";
import { activate, checkBalance, loadHistory, ready, SERVER_PORT, topup, transact } from "./helpers";

// Trust boundary: the CKKS secret key and plaintext money must never cross
// the network. Two users (different keys and profiles) use the five services
// interleaved while every backend exchange, from the page and from the crypto
// Web Worker, is intercepted. The test fails if any request or response
// carries a secret_key field, the bytes of either user's real secret key, or
// any money amount of the session (topups, bills, balances) in plaintext.

type Service = "Activate" | "CheckBalance" | "Topup" | "Transact" | "GetTransact";
const SERVICES: Service[] = ["Activate", "CheckBalance", "Topup", "Transact", "GetTransact"];

interface Exchange {
  service: Service | null;
  user: string | null;
  method: string;
  url: string;
  reqHeaders: Record<string, string>;
  reqBody: Buffer;
  status: number;
  resHeaders: Record<string, string>;
  resBody: Buffer;
}

function classify(method: string, pathname: string, body: Buffer): { service: Service | null; user: string | null } {
  if (method === "POST" && pathname === "/accounts") {
    const user = (JSON.parse(body.toString("utf8") || "{}") as { user_id?: string }).user_id ?? null;
    return { service: "Activate", user };
  }
  const m = pathname.match(/^\/accounts\/([^/]+)\/(balance|topup|transactions)$/);
  if (!m) return { service: null, user: null };
  const user = decodeURIComponent(m[1]);
  const service: Service | null =
    m[2] === "balance" && method === "GET" ? "CheckBalance"
    : m[2] === "topup" && method === "POST" ? "Topup"
    : m[2] === "transactions" && method === "POST" ? "Transact"
    : m[2] === "transactions" && method === "GET" ? "GetTransact"
    : null;
  return { service, user };
}

// ---------- secret key ----------

const SECRET_FIELD = /secret[_-]?key|secretkey|^sk$/i;

/** Every key of a JSON value, at any depth, whose name looks like a secret key. */
function secretFields(value: unknown, at = "$"): string[] {
  if (Array.isArray(value)) return value.flatMap((v, i) => secretFields(v, `${at}[${i}]`));
  if (value && typeof value === "object") {
    return Object.entries(value).flatMap(([k, v]) => [
      ...(SECRET_FIELD.test(k) ? [`${at}.${k}`] : []),
      ...secretFields(v, `${at}.${k}`),
    ]);
  }
  return [];
}

/**
 * Fragments of a secret key in every encoding it could travel in: raw bytes,
 * hex, and Base64/Base64url at all three byte alignments (so a key embedded
 * after other bytes is still found), taken from several places in the key so
 * a partial leak is caught too.
 */
function secretNeedles(user: string, sk: Buffer): { name: string; bytes: Buffer }[] {
  const FRAG = 96; // bytes per fragment: far too long to match by chance
  const offsets = [0, Math.floor(sk.length / 3), Math.floor((2 * sk.length) / 3), sk.length - FRAG - 3];
  const out: { name: string; bytes: Buffer }[] = [];
  for (const off of offsets) {
    const frag = sk.subarray(off, off + FRAG);
    out.push({ name: `${user} raw@${off}`, bytes: frag });
    out.push({ name: `${user} hex@${off}`, bytes: Buffer.from(frag.toString("hex")) });
    for (const shift of [0, 1, 2]) {
      // Drop the first and last Base64 quanta, which depend on the neighbouring bytes.
      const b64 = sk.subarray(off + shift, off + shift + FRAG).toString("base64").slice(4, -4);
      out.push({ name: `${user} base64@${off}+${shift}`, bytes: Buffer.from(b64) });
      out.push({ name: `${user} base64url@${off}+${shift}`, bytes: Buffer.from(b64.replace(/\+/g, "-").replace(/\//g, "_")) });
    }
  }
  return out;
}

async function exportSecretKey(page: Page, user: string, testInfo: TestInfo): Promise<Buffer> {
  await page.getByTestId(`user-${user}`).click();
  await expect(page.getByTestId("active-user")).toContainText(user);
  await page.getByTestId("tab-keys").click();
  await page.getByTestId("keys-export").click();
  const [download] = await Promise.all([page.waitForEvent("download"), page.getByTestId("export-confirm").click()]);
  const zipPath = testInfo.outputPath(`${user}-keys.zip`);
  await download.saveAs(zipPath);
  const zip = await JSZip.loadAsync(fs.readFileSync(zipPath));
  const sk = await zip.file("secret.key")!.async("nodebuffer");
  expect(sk.length, `${user}: secret key in the export bundle`).toBeGreaterThan(1000);
  return sk;
}

// ---------- plaintext money ----------

/** The plaintext spellings of an amount: 123456.78, 123456,78, 123.456,78, 123,456.78, cents, and the integer when whole. */
function moneySpellings(v: number): string[] {
  const abs = Math.abs(v);
  const [int, frac] = abs.toFixed(2).split(".");
  const grouped = int.replace(/\B(?=(\d{3})+(?!\d))/g, "#");
  const out = new Set([
    `${int}.${frac}`,
    `${int},${frac}`,
    `${grouped.replace(/#/g, ".")},${frac}`,
    `${grouped.replace(/#/g, ",")}.${frac}`,
    String(Math.round(abs * 100)), // cents
    String(abs), // JS number form, e.g. 123456.78
  ]);
  if (frac === "00") {
    out.add(int);
    out.add(grouped.replace(/#/g, "."));
    out.add(grouped.replace(/#/g, ","));
  }
  return [...out];
}

function moneyPattern(amounts: number[]): RegExp {
  const alts = [...new Set(amounts.flatMap(moneySpellings))]
    .sort((a, b) => b.length - a.length)
    .map((s) => s.replace(/[.,]/g, "\\$&"));
  return new RegExp(`(?<![0-9])(?:${alts.join("|")})(?![0-9])`);
}

const B64 = /^[A-Za-z0-9+/]+={0,2}$/;

/** A body with its Base64 blobs (ciphertexts, public keys) blanked, so their random digits cannot match. */
function withoutBlobs(body: Buffer, contentType: string | undefined): string {
  const text = body.toString("utf8");
  if (!contentType?.includes("json") || text === "") return text;
  return JSON.stringify(JSON.parse(text), (_k, v: unknown) =>
    typeof v === "string" && v.length >= 64 && B64.test(v) ? "<blob>" : v,
  );
}

// ---------- the test ----------

test("secret keys and plaintext money never cross the network (two users, interleaved)", async ({ page, context }, testInfo) => {
  const exchanges: Exchange[] = [];
  const seen: string[] = []; // every backend request the browser made, routed or not
  const isBackend = (u: URL) => u.port === String(SERVER_PORT);

  await context.route(isBackend, async (route: Route) => {
    const req = route.request();
    const reqBody = req.postDataBuffer() ?? Buffer.alloc(0);
    const res = await route.fetch();
    const resBody = await res.body();
    exchanges.push({
      ...classify(req.method(), new URL(req.url()).pathname, reqBody),
      method: req.method(),
      url: req.url(),
      reqHeaders: await req.allHeaders(),
      reqBody,
      status: res.status(),
      resHeaders: res.headers(),
      resBody,
    });
    await route.fulfill({ response: res, body: resBody });
  });
  context.on("request", (r) => {
    if (isBackend(new URL(r.url()))) seen.push(`${r.method()} ${r.url()}`);
  });

  // Every money value the session produces, to look for in plaintext.
  const money: number[] = [];
  const A = "sk_alice"; // profile p1
  const B = "sk_bob"; // profile p2

  await ready(page);
  await activate(page, A, "p1");
  await activate(page, B, "p2");

  await page.getByTestId(`user-${A}`).click();
  await topup(page, "123456.78");
  await expect(page.getByTestId("topup-balance-value")).toHaveText("Rp 123.456,78");
  money.push(123456.78);

  await page.getByTestId(`user-${B}`).click();
  await topup(page, "98765.43");
  await expect(page.getByTestId("topup-balance-value")).toHaveText("Rp 98.765,43");
  money.push(98765.43);

  await page.getByTestId(`user-${A}`).click();
  expect(await checkBalance(page)).toBe("Rp 123.456,78");

  await page.getByTestId(`user-${B}`).click();
  await transact(page, "P002", "3", "DISC10"); // 15000 x 3 x 0.9
  await expect(page.getByTestId("transact-total-value")).toHaveText("Rp 40.500,00");
  await expect(page.getByTestId("transact-balance-value")).toHaveText("Rp 58.265,43");
  money.push(40500, 58265.43);

  await page.getByTestId(`user-${A}`).click();
  await transact(page, "P001", "2", "COMBO"); // 12500 x 2 x 0.9 - 500
  await expect(page.getByTestId("transact-total-value")).toHaveText("Rp 22.000,00");
  await expect(page.getByTestId("transact-balance-value")).toHaveText("Rp 101.456,78");
  money.push(22000, 101456.78);

  await page.getByTestId(`user-${B}`).click();
  expect(await checkBalance(page)).toBe("Rp 58.265,43");
  await topup(page, "4321.09");
  await expect(page.getByTestId("topup-balance-value")).toHaveText("Rp 62.586,52");
  money.push(4321.09, 62586.52);

  await page.getByTestId(`user-${A}`).click();
  await loadHistory(page);
  await expect(page.getByTestId("history-row")).toHaveCount(1);
  await expect(page.getByTestId("history-row").first()).toContainText("Rp 22.000,00");

  await page.getByTestId(`user-${B}`).click();
  await loadHistory(page);
  await expect(page.getByTestId("history-row")).toHaveCount(1);
  await expect(page.getByTestId("history-row").first()).toContainText("Rp 40.500,00");
  expect(await checkBalance(page)).toBe("Rp 62.586,52");

  await page.getByTestId(`user-${A}`).click();
  expect(await checkBalance(page)).toBe("Rp 101.456,78");

  // The real secret keys, from the export bundles (export is local only).
  const skA = await exportSecretKey(page, A, testInfo);
  const skB = await exportSecretKey(page, B, testInfo);
  expect(skA.equals(skB)).toBe(false);
  const needles = [...secretNeedles(A, skA), ...secretNeedles(B, skB)];
  const moneyRe = moneyPattern(money);

  // The interception must have seen every backend request (worker ones included),
  // otherwise the checks below could pass without looking at anything.
  expect(exchanges.map((x) => `${x.method} ${x.url}`).sort()).toEqual([...seen].sort());
  for (const user of [A, B]) {
    for (const s of SERVICES) {
      const n = exchanges.filter((x) => x.user === user && x.service === s && x.status < 400).length;
      expect(n, `no successful ${s} of ${user} was intercepted`).toBeGreaterThan(0);
    }
  }

  for (const x of exchanges) {
    const where = `${x.service ?? "other"} (${x.user ?? "-"}) ${x.method} ${x.url}`;
    const url = Buffer.from(decodeURIComponent(x.url));

    // secret key: field names
    expect(SECRET_FIELD.test(new URL(x.url).search), `${where}: secret key in the query string`).toBe(false);
    for (const [dir, body, ct] of [
      ["request", x.reqBody, x.reqHeaders["content-type"]],
      ["response", x.resBody, x.resHeaders["content-type"]],
    ] as const) {
      if (body.length > 0 && ct?.includes("json")) {
        expect(secretFields(JSON.parse(body.toString("utf8"))), `${where}: secret key field in the ${dir} body`).toEqual([]);
      }
    }

    // secret key: actual bytes, anywhere
    const parts: [string, Buffer][] = [
      ["url", url],
      ["request headers", Buffer.from(JSON.stringify(x.reqHeaders))],
      ["request body", x.reqBody],
      ["response headers", Buffer.from(JSON.stringify(x.resHeaders))],
      ["response body", x.resBody],
    ];
    for (const n of needles) {
      for (const [part, bytes] of parts) {
        expect(bytes.includes(n.bytes), `${where}: secret key (${n.name}) found in the ${part}`).toBe(false);
      }
    }

    // plaintext money: only on the five services (the public catalog lists prices on purpose)
    if (x.service === null) continue;
    const headerText = (h: Record<string, string>) =>
      JSON.stringify(Object.fromEntries(Object.entries(h).filter(([k]) => k !== "content-length")));
    const texts: [string, string][] = [
      ["url", url.toString("utf8")],
      ["request headers", headerText(x.reqHeaders)],
      ["request body", withoutBlobs(x.reqBody, x.reqHeaders["content-type"])],
      ["response headers", headerText(x.resHeaders)],
      ["response body", withoutBlobs(x.resBody, x.resHeaders["content-type"])],
    ];
    for (const [part, text] of texts) {
      expect(text.match(moneyRe)?.[0] ?? null, `${where}: plaintext money in the ${part}`).toBeNull();
    }
  }
});
