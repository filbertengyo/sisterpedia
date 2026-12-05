import fs from "node:fs";
import path from "node:path";
import { expect, type BrowserContext, type Locator, type Page, type Request } from "@playwright/test";

export const SERVER_PORT = Number(process.env.PW_SERVER_PORT ?? 18000);
export const SHOTS = path.resolve(__dirname, "../../report/figures/gui");
fs.mkdirSync(SHOTS, { recursive: true });

/**
 * Report figure at the browser's screen size (no full-page stitching).
 * The page is scrolled so most or all of `focus` is in view.
 */
export async function shot(page: Page, name: string, focus: Locator | Locator[] = []) {
  // give catalog pictures a moment to arrive
  await page
    .waitForFunction(() => Array.from(document.images).every((i) => i.complete), null, { timeout: 15_000 })
    .catch(() => {});
  const boxes = await Promise.all(
    [focus].flat().map((l) =>
      l.first().evaluate((el) => {
        const r = el.getBoundingClientRect();
        return { top: r.top + window.scrollY, bottom: r.bottom + window.scrollY };
      }),
    ),
  );
  await page.evaluate((boxes) => {
    const margin = 24;
    let y = 0;
    if (boxes.length) {
      const top = Math.min(...boxes.map((b) => b.top)) - margin;
      const bottom = Math.max(...boxes.map((b) => b.bottom)) + margin;
      y = bottom - top <= window.innerHeight ? Math.min(top, Math.max(0, bottom - window.innerHeight)) : top;
    }
    window.scrollTo({ top: Math.max(0, y), behavior: "instant" });
  }, boxes);
  await page.evaluate(() => new Promise((r) => requestAnimationFrame(() => requestAnimationFrame(r))));
  await page.screenshot({ path: path.join(SHOTS, name) });
}

export interface Captured {
  url: string;
  method: string;
  body: string | null;
}

/** Records every request of the context, including those made by the crypto Web Worker. */
export function capture(context: BrowserContext): Captured[] {
  const out: Captured[] = [];
  context.on("request", (r: Request) => out.push({ url: r.url(), method: r.method(), body: r.postData() }));
  return out;
}

const B64 = /^[A-Za-z0-9+/]+={0,2}$/;

// Fields allowed in each request body (docs/API_CONTRACT.md); sensitive ones must be long Base64 strings.
// `profile` is the public name of the CKKS profile; public_key, relin_key and galois_keys are public artifacts (long Base64).
// cipherList fields are non-empty arrays of long Base64 strings.
const CONTRACT: Record<string, { plain: string[]; cipher: string[]; cipherList?: string[]; publicB64?: string[] }> = {
  "/accounts": { plain: ["user_id", "profile"], cipher: ["public_key", "relin_key", "enc_balance"], cipherList: ["galois_keys"] },
  topup: { plain: [], cipher: ["enc_amount"] },
  transactions: { plain: ["product_id", "discount_code"], cipher: ["enc_quantity", "enc_metadata"] },
  batch: { plain: ["items"], cipher: ["enc_quantities", "enc_metadata"] },
};

/** Asserts the trust-boundary rules on everything sent to the server. */
export function assertOnlyCiphertext(reqs: Captured[]) {
  expect(reqs.some((r) => r.url.includes(":8001"))).toBe(false); // no local client service anymore
  const posts = reqs.filter((r) => r.method === "POST" && r.url.includes(`:${SERVER_PORT}/`));
  expect(posts.length).toBeGreaterThan(0);
  for (const r of posts) {
    const p = new URL(r.url).pathname;
    const rule =
      p === "/accounts" ? CONTRACT["/accounts"] : p.endsWith("/topup") ? CONTRACT.topup : p.endsWith("/transactions/batch") ? CONTRACT.batch : CONTRACT.transactions;
    const body = JSON.parse(r.body ?? "{}") as Record<string, unknown>;
    const allowed = [...rule.plain, ...rule.cipher, ...(rule.cipherList ?? []), ...(rule.publicB64 ?? [])];
    expect(Object.keys(body).every((k) => allowed.includes(k)), `unexpected field in ${p}: ${Object.keys(body)}`).toBe(true);
    expect("secret_key" in body).toBe(false);
    for (const k of rule.cipher) {
      const v = body[k];
      expect(typeof v, `${p}.${k} must be a Base64 string`).toBe("string");
      expect((v as string).length).toBeGreaterThan(1000);
      expect(B64.test(v as string)).toBe(true);
    }
    for (const k of rule.cipherList ?? []) {
      const list = body[k];
      expect(Array.isArray(list) && list.length > 0, `${p}.${k} must be a non-empty array`).toBe(true);
      for (const v of list as unknown[]) {
        expect(typeof v, `${p}.${k}[] must be Base64 strings`).toBe("string");
        expect((v as string).length).toBeGreaterThan(1000);
        expect(B64.test(v as string)).toBe(true);
      }
    }
    for (const k of rule.publicB64 ?? []) expect(B64.test(String(body[k]))).toBe(true);
    for (const v of Object.values(body)) expect(typeof v).not.toBe("number"); // no plaintext numbers at all
    if (rule === CONTRACT.batch) {
      const items = body.items as Record<string, unknown>[];
      expect(Array.isArray(items) && items.length >= 2, `${p}.items must list the cart`).toBe(true);
      for (const it of items) {
        expect(Object.keys(it).every((k) => k === "product_id" || k === "discount_code"), `unexpected field in ${p}.items[]: ${Object.keys(it)}`).toBe(true);
        expect(typeof it.product_id).toBe("string");
        expect(it.discount_code === null || typeof it.discount_code === "string").toBe(true); // no quantity in the clear
      }
    }
  }
}

export async function ready(page: Page) {
  await page.addInitScript(() => localStorage.setItem("sisterpedia.dev", "1"));
  await page.goto("/");
  await expect(page.getByTestId("dev-toggle")).toHaveAttribute("aria-checked", "true");
  await expect(page.getByTestId("wasm-status")).toContainText("siap");
}

const SECTION = {
  transact: "nav-catalog",
  history: "nav-orders",
  balance: "nav-wallet",
  topup: "nav-wallet",
  activate: "nav-account",
  cart: "nav-cart",
  keys: "nav-account",
} as const;

/** Opens the section of the GUI that holds a service. */
export async function nav(page: Page, service: keyof typeof SECTION) {
  await page.getByTestId(SECTION[service]).click();
}

/** Switches the active user (account section). */
export async function switchUser(page: Page, userId: string) {
  await nav(page, "keys");
  await page.getByTestId(`user-${userId}`).click();
}

export async function activate(page: Page, userId: string, profile = "p1") {
  await nav(page, "activate");
  await page.getByTestId("activate-user").fill(userId);
  await page.getByTestId("activate-profile").selectOption(profile);
  await page.getByTestId("activate-submit").click();
  await expect(page.getByTestId("activate-status")).toContainText(userId);
  await expect(page.getByTestId("active-user")).toContainText(userId);
}

export async function checkBalance(page: Page): Promise<string> {
  await nav(page, "balance");
  const panel = page.getByTestId("panel-balance");
  const before = Number(await panel.getAttribute("data-checks"));
  await page.getByTestId("balance-check").click();
  await expect(panel).toHaveAttribute("data-checks", String(before + 1));
  const v = panel.getByTestId("balance-value");
  return (await v.count()) > 0 ? ((await v.textContent()) ?? "") : "";
}

export async function loadHistory(page: Page) {
  await nav(page, "history");
  const panel = page.getByTestId("panel-history");
  const before = Number(await panel.getAttribute("data-loads"));
  await page.getByTestId("history-load").click();
  await expect(panel).toHaveAttribute("data-loads", String(before + 1));
}

async function textIfPresent(page: Page, testId: string): Promise<string | null> {
  const loc = page.getByTestId(testId);
  return (await loc.count()) > 0 ? await loc.first().textContent() : null;
}

export async function topup(page: Page, amount: string) {
  await nav(page, "topup");
  const prev = await textIfPresent(page, "topup-balance-raw");
  await page.getByTestId("topup-amount").fill(amount);
  await page.getByTestId("topup-submit").click();
  const v = page.getByTestId("topup-balance-raw");
  await expect(v).toBeVisible();
  if (prev !== null) await expect(v).not.toHaveText(prev);
}

/** Catalog -> product page (quantity) -> add to cart. */
export async function addToCart(page: Page, product: string, qty: string) {
  await nav(page, "transact");
  await page.getByTestId(`product-${product}`).click();
  await page.getByTestId("transact-qty").fill(qty);
  await page.getByTestId("add-to-cart").click();
  await expect(page.getByTestId("cart-added")).toContainText("Dimasukkan ke keranjang");
}

/** Sets the discount of a cart line and waits until it is stored. */
export async function setCartDiscount(page: Page, product: string, discount: string) {
  const select = page.getByTestId(`cart-discount-${product}`);
  await select.selectOption(discount);
  await expect(select).toHaveValue(discount);
}

/** A one-product purchase: add to cart -> cart (discount) -> pay. */
export async function transact(page: Page, product: string, qty: string, discount: string) {
  await addToCart(page, product, qty);
  await nav(page, "cart");
  await setCartDiscount(page, product, discount);
  await page.getByTestId("transact-submit").click();
  await expect(page.getByTestId("transact-status")).toBeVisible();
  await expect(page.getByTestId("transact-total-value")).toBeVisible();
}
