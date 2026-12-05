import fs from "node:fs";
import path from "node:path";
import { expect, test } from "@playwright/test";
import JSZip from "jszip";
import {
  activate,
  addToCart,
  assertOnlyCiphertext,
  capture,
  checkBalance,
  loadHistory,
  nav,
  ready,
  setCartDiscount,
  shot,
  switchUser,
  topup,
  transact,
} from "./helpers";

// Scenario 1: the five services end to end (activate -> balance -> topup ->
// transact -> history) with the spec's reference example 12500 x 2, COMBO
// (10% + 500) = 22000, and a check that only ciphertext crosses the network.
test("five services with ciphertext side by side", async ({ page, context }) => {
  const reqs = capture(context);
  await ready(page);

  await activate(page, "alice", "p1");
  await expect(page.getByTestId("activate-balance-value")).toHaveText("Rp 0,00");
  await expect(page.getByTestId("activate-ct-preview")).toContainText("...");
  await shot(page, "01-activate.png", page.getByTestId("panel-activate"));

  expect(await checkBalance(page)).toBe("Rp 0,00");
  await shot(page, "02-checkbalance.png", page.getByTestId("panel-balance"));

  await topup(page, "100000");
  await expect(page.getByTestId("topup-balance-value")).toHaveText("Rp 100.000,00");
  await topup(page, "2500,75");
  await expect(page.getByTestId("topup-balance-value")).toHaveText("Rp 102.500,75");
  await shot(page, "03-topup.png", page.getByTestId("panel-topup"));

  await transact(page, "P001", "2", "COMBO");
  await expect(page.getByTestId("transact-total-value")).toHaveText("Rp 22.000,00");
  await expect(page.getByTestId("transact-balance-value")).toHaveText("Rp 80.500,75");
  await expect(page.getByTestId("transact-total-ct-preview")).toContainText("...");
  await shot(page, "04-transact.png", page.getByTestId("panel-transact"));

  await transact(page, "P004", "3", "DISC10");
  await expect(page.getByTestId("transact-total-value")).toHaveText("Rp 24.300,00");

  await loadHistory(page);
  const rows = page.getByTestId("history-row");
  await expect(rows).toHaveCount(2);
  await expect(rows.nth(0)).toContainText("P001");
  await expect(rows.nth(0)).toContainText("COMBO");
  await expect(rows.nth(0)).toContainText("Rp 22.000,00");
  await expect(rows.nth(1)).toContainText("P004");
  await rows.nth(0).getByRole("button", { name: "Lihat" }).click();
  await shot(page, "05-gettransact.png", page.getByTestId("panel-history"));

  await shot(page, "06-request-log.png", page.getByTestId("panel-log"));

  assertOnlyCiphertext(reqs);
  // the worker's requests are captured as well (Activate, 2x Topup, 2x Transact)
  expect(reqs.filter((r) => r.method === "POST").length).toBeGreaterThanOrEqual(5);
});

// Scenario 2: two users with different keys, switching without reload, and
// the error messages (invalid id, double activation, unknown account,
// overflow guard) plus a negative balance after an over-limit purchase.
test("two users, errors and negative balance", async ({ page, context }) => {
  const reqs = capture(context);
  await ready(page);
  let navigations = 0;
  page.on("framenavigated", (f) => {
    if (f === page.mainFrame()) navigations++;
  });

  await activate(page, "bob", "p1");
  await topup(page, "10000");
  await activate(page, "carol", "p2");
  await topup(page, "250000.5");

  // switch users without reloading the page
  await switchUser(page, "bob");
  await expect(page.getByTestId("active-user")).toContainText("bob");
  expect(await checkBalance(page)).toBe("Rp 10.000,00");
  await switchUser(page, "carol");
  await expect(page.getByTestId("active-user")).toContainText("carol");
  expect(await checkBalance(page)).toBe("Rp 250.000,50");
  await shot(page, "07-two-users.png", [page.getByTestId("active-user"), page.getByTestId("panel-balance")]);
  expect(navigations).toBe(0);

  // U06: bill above the balance -> server still subtracts, client shows negative
  await switchUser(page, "bob");
  await transact(page, "P003", "1", "NONE");
  await expect(page.getByTestId("transact-balance-value")).toHaveText("-Rp 7.500,00");
  await expect(page.getByTestId("transact-balance-negative")).toContainText("Saldo tidak mencukupi");
  await shot(page, "08-negative-balance.png", [page.getByTestId("transact-status"), page.getByTestId("transact-balance")]);

  // invalid user id (client-side validation)
  await nav(page, "activate");
  await page.getByTestId("activate-user").fill("AB");
  await page.getByTestId("activate-submit").click();
  await expect(page.getByTestId("panel-activate")).toContainText("ID pengguna harus 3-32 karakter");
  await shot(page, "09-error-invalid-id.png", page.getByTestId("panel-activate"));

  // double activation in the same browser: the keys of "bob" are already stored locally
  await page.getByTestId("activate-user").fill("bob");
  await page.getByTestId("activate-profile").selectOption("p1");
  await page.getByTestId("activate-submit").click();
  await expect(page.getByTestId("error-banner").last()).toHaveAttribute("data-code", "user_exists_locally");

  // double activation from a browser that has no keys of "bob": the server answers 409 account_exists
  await switchUser(page, "bob");
  await nav(page, "keys");
  await page.getByTestId("keys-delete").click();
  await page.getByTestId("delete-confirm").click();
  await nav(page, "activate");
  await page.getByTestId("activate-user").fill("bob");
  await page.getByTestId("activate-profile").selectOption("p1");
  await page.getByTestId("activate-submit").click();
  await expect(page.getByTestId("error-banner").last()).toHaveAttribute("data-code", "account_exists");
  await shot(page, "10-error-account-exists.png", [page.getByTestId("error-banner").last(), page.getByTestId("panel-activate")]);

  // overflow guard: a topup that would take the balance beyond max_value is refused before encryption
  await switchUser(page, "carol");
  await nav(page, "topup");
  await page.getByTestId("topup-amount").fill("300000");
  await page.getByTestId("topup-submit").click();
  await expect(page.getByTestId("error-banner").last()).toHaveAttribute("data-code", "value_out_of_range");
  await shot(page, "11-error-overflow-guard.png", [page.getByTestId("error-banner").last(), page.getByTestId("panel-topup")]);

  assertOnlyCiphertext(reqs);
});

// Scenario 3 (U02 in the browser): keys survive a browser restart through
// IndexedDB, and an exported zip restores the account in a fresh browser
// profile without generating new keys. Also: the secret key never appears
// in any request, and an imported key for an unactivated id gives 404.
test("key export, browser restart and import", async ({ page, context, browser }, testInfo) => {
  const reqs = capture(context);
  await ready(page);
  await activate(page, "dave", "p1");
  await topup(page, "50000");
  await transact(page, "P002", "1", "DISC10"); // 13500
  await expect(page.getByTestId("transact-balance-value")).toHaveText("Rp 36.500,00");

  // export (warning modal first)
  await nav(page, "keys");
  await page.getByTestId("keys-export").click();
  await expect(page.getByTestId("export-modal")).toContainText("secret key");
  await shot(page, "12-export-warning.png");
  const [download] = await Promise.all([page.waitForEvent("download"), page.getByTestId("export-confirm").click()]);
  const zipPath = testInfo.outputPath("dave-keys.zip");
  await download.saveAs(zipPath);
  const zip = await JSZip.loadAsync(fs.readFileSync(zipPath));
  expect(Object.keys(zip.files).sort()).toEqual([
    "galois-0.key",
    "galois-1.key",
    "galois-2.key",
    "galois-3.key",
    "metadata.json",
    "public.key",
    "relin.key",
    "secret.key",
  ]);
  const skB64 = (await zip.file("secret.key")!.async("nodebuffer")).toString("base64");
  for (const r of reqs) expect(r.body?.includes(skB64.slice(0, 256)) ?? false).toBe(false);
  assertOnlyCiphertext(reqs);

  // browser restart: same storage (IndexedDB) -> balance still decrypts
  const state = await context.storageState({ indexedDB: true });
  await page.close();
  const restarted = await browser.newContext({ storageState: state, viewport: { width: 1400, height: 1000 } });
  const p2 = await restarted.newPage();
  await ready(p2);
  await switchUser(p2, "dave");
  expect(await checkBalance(p2)).toBe("Rp 36.500,00");
  await restarted.close();

  // fresh browser profile (empty IndexedDB) -> import the zip
  const fresh = await browser.newContext({ viewport: { width: 1400, height: 1000 } });
  const p3 = await fresh.newPage();
  await ready(p3);
  await expect(p3.getByTestId("user-list")).toHaveCount(0);
  await nav(p3, "keys");
  await p3.getByTestId("import-user").fill("dave");
  await p3.getByTestId("import-file").setInputFiles(zipPath);
  await p3.getByTestId("import-submit").click();
  await expect(p3.getByTestId("keys-message")).toContainText("berhasil diimpor");
  expect(await checkBalance(p3)).toBe("Rp 36.500,00");
  await loadHistory(p3);
  await expect(p3.getByTestId("history-row")).toHaveCount(1);
  await expect(p3.getByTestId("history-row").first()).toContainText("P002");
  await shot(p3, "13-import-restored.png", p3.getByTestId("panel-history"));

  // the same keys imported under an id that was never activated -> 404
  await nav(p3, "keys");
  await p3.getByTestId("import-user").fill("ghost");
  await p3.getByTestId("import-file").setInputFiles(zipPath);
  await p3.getByTestId("import-submit").click();
  await expect(p3.getByTestId("keys-message")).toContainText("ghost");
  await nav(p3, "balance");
  await p3.getByTestId("balance-check").click();
  await expect(p3.getByTestId("error-banner").last()).toHaveAttribute("data-code", "account_not_found");
  await shot(p3, "14-error-account-not-found.png", [p3.getByTestId("error-banner").last(), p3.getByTestId("panel-balance")]);

  // a corrupted zip is rejected
  const bad = testInfo.outputPath("bad.zip");
  fs.writeFileSync(bad, "not a zip");
  await nav(p3, "keys");
  await p3.getByTestId("import-user").fill("eve");
  await p3.getByTestId("import-file").setInputFiles(bad);
  await p3.getByTestId("import-submit").click();
  await expect(p3.getByTestId("error-banner").last()).toHaveAttribute("data-code", "keys_corrupt");
  await fresh.close();
  expect(path.basename(zipPath)).toBe("dave-keys.zip");
});

// Scenario 4: the shopper's view (technical details off) through every screen
// of the shop flow, the account and wallet pages, and the phone layout. Also checks that catalog images (image_url) load and are framed by zoom/pan.
test("shopper screens and phone layout", async ({ page }) => {
  await ready(page);
  await page.getByTestId("dev-toggle").click();
  await expect(page.getByTestId("dev-toggle")).toHaveAttribute("aria-checked", "false");
  await expect(page.getByTestId("dev-panel")).toHaveCount(0);

  // catalog, before any account exists
  await expect(page.getByTestId("storefront")).toBeVisible();
  const img = page.getByTestId("product-image-P001");
  await expect(img).toBeVisible();
  await expect.poll(() => img.evaluate((el: HTMLImageElement) => el.complete && el.naturalWidth > 0), { timeout: 15_000 }).toBe(true);
  // zoom/pan from the catalog (P001: zoom 1, pan 0.5, 0) frame the picture
  await expect(img).toHaveCSS("object-position", "50% 0%");
  await expect(img).toHaveCSS("object-fit", "cover");
  await shot(page, "15-catalog.png");

  // product page: quantity stepper and subtotal
  await page.getByTestId("product-P003").click();
  await page.getByRole("button", { name: "Tambah" }).click();
  await expect(page.getByTestId("transact-qty")).toHaveValue("2");
  await expect(page.getByTestId("product-detail")).toContainText("Rp 35.000,00");
  // without an account there is no cart: the product page points to account creation
  await expect(page.getByTestId("add-to-cart")).toHaveCount(0);
  await expect(page.getByTestId("cart-need-account")).toContainText("perlu akun");
  await shot(page, "16-product-detail.png", [page.getByTestId("crumb-catalog"), page.getByTestId("cart-need-account")]);
  await nav(page, "cart");
  await expect(page.getByTestId("panel-transact")).toContainText("perlu akun");
  await shot(page, "17-checkout-no-account.png", page.getByTestId("panel-transact"));

  // account page (shopper view: no parameter profile, default is used)
  await nav(page, "activate");
  await expect(page.getByTestId("activate-profile")).toBeHidden();
  await page.getByTestId("activate-user").fill("frida");
  await page.getByTestId("activate-submit").click();
  await expect(page.getByTestId("activate-status")).toContainText("frida");
  await shot(page, "18-account.png", page.getByTestId("panel-activate"));

  // wallet: top up, then look at the balance
  await nav(page, "topup");
  await page.getByTestId("topup-amount").fill("100000");
  await page.getByTestId("topup-submit").click();
  await expect(page.getByTestId("topup-balance-value")).toHaveText("Rp 100.000,00");
  await page.getByTestId("balance-check").click();
  await expect(page.getByTestId("balance-value")).toHaveText("Rp 100.000,00");
  await shot(page, "19-wallet.png", [page.getByTestId("panel-topup"), page.getByTestId("panel-balance")]);

  // empty cart, then catalog -> product -> cart with a discount code -> receipt
  await nav(page, "cart");
  await expect(page.getByTestId("panel-transact")).toContainText("Keranjang masih kosong");
  await addToCart(page, "P003", "2");
  await expect(page.getByTestId("cart-count")).toHaveText("1");
  await page.getByTestId("go-cart").click();
  await setCartDiscount(page, "P003", "COMBO");
  await expect(page.getByTestId("panel-transact")).toContainText("Rp 31.000,00"); // local estimate
  await shot(page, "20-checkout.png", page.getByTestId("panel-transact"));
  await page.getByTestId("transact-submit").click();
  await expect(page.getByTestId("transact-total-value")).toHaveText("Rp 31.000,00");
  await expect(page.getByTestId("transact-balance-value")).toHaveText("Rp 69.000,00");
  await expect(page.getByTestId("transact-total-ct")).toHaveCount(0); // ciphertexts hidden
  await shot(page, "21-receipt.png", page.getByTestId("panel-transact"));

  // orders
  await loadHistory(page);
  await expect(page.getByTestId("history-row")).toHaveCount(1);
  await shot(page, "22-orders.png", page.getByTestId("panel-history"));

  // phone layout
  await page.setViewportSize({ width: 390, height: 844 });
  await nav(page, "transact");
  await shot(page, "23-phone-catalog.png");
  await page.getByTestId("product-P001").click();
  await shot(page, "24-phone-product.png", page.getByTestId("add-to-cart"));
  await page.getByTestId("add-to-cart").click();
  await addToCart(page, "P004", "1");
  await nav(page, "cart");
  await expect(page.getByTestId("cart-line-P004")).toBeVisible();
  await shot(page, "25-phone-checkout.png", page.getByTestId("panel-transact"));
});

// Scenario 5: the cart. One line per product (adding again adds to it), a
// discount per line, editing and removing lines; checkout of a cart of several
// products uses /transactions/batch and one of a single product /transactions.
// The cart is kept with the user's keys (survives a reload, one per user).
test("cart checkout picks the endpoint", async ({ page, context }) => {
  const reqs = capture(context);
  await ready(page);
  await activate(page, "gina", "p1");
  await topup(page, "200000");

  await addToCart(page, "P001", "2");
  await addToCart(page, "P004", "1");
  await addToCart(page, "P002", "1");
  await addToCart(page, "P001", "1"); // same product: 3 in one line
  await expect(page.getByTestId("cart-count")).toHaveText("3");

  // kept with the keys: still there after a reload, and only for this user
  await page.reload();
  await expect(page.getByTestId("wasm-status")).toContainText("siap");
  await expect(page.getByTestId("cart-count")).toHaveText("3");
  await activate(page, "hana", "p1");
  await expect(page.getByTestId("cart-count")).toHaveText("0");
  await switchUser(page, "gina");
  await expect(page.getByTestId("cart-count")).toHaveText("3");

  await nav(page, "cart");
  await expect(page.getByTestId("cart-qty-P001")).toHaveValue("3");
  await expect(page.getByTestId("cart-capacity")).toHaveText("3 dari 16 produk");
  await setCartDiscount(page, "P001", "COMBO");
  await page.getByRole("button", { name: /^Tambah .*/ }).nth(1).click(); // P004: 1 -> 2
  await expect(page.getByTestId("cart-qty-P004")).toHaveValue("2");
  await page.getByTestId("cart-remove-P002").click();
  await expect(page.getByTestId("cart-line-P002")).toHaveCount(0);
  // P001 3 x 12500 with COMBO (10% + 500) = 33250, P004 2 x 9000 = 18000
  await expect(page.getByTestId("cart-estimate")).toHaveText("Rp 51.250,00");
  await shot(page, "26-cart.png");

  await page.getByTestId("transact-submit").click();
  await expect(page.getByTestId("transact-endpoint")).toContainText("/transactions/batch");
  await expect(page.getByTestId("transact-total-value")).toHaveText("Rp 51.250,00");
  await expect(page.getByTestId("transact-balance-value")).toHaveText("Rp 148.750,00");
  await expect(page.getByTestId("receipt-lines")).toContainText("P001");
  await expect(page.getByTestId("receipt-lines")).toContainText("P004");
  await expect(page.getByTestId("cart-count")).toHaveText("0");
  await shot(page, "27-cart-receipt.png", page.getByTestId("panel-transact"));

  const batch = reqs.filter((r) => r.method === "POST" && r.url.endsWith("/accounts/gina/transactions/batch"));
  expect(batch).toHaveLength(1);
  expect(JSON.parse(batch[0].body!).items).toEqual([{ product_id: "P001", discount_code: "COMBO" }, { product_id: "P004", discount_code: null }]);

  // a cart of one product goes through the single endpoint
  await transact(page, "P002", "1", "DISC10");
  await expect(page.getByTestId("transact-endpoint")).toContainText("/transactions:");
  await expect(page.getByTestId("transact-total-value")).toHaveText("Rp 13.500,00");
  await expect(page.getByTestId("transact-balance-value")).toHaveText("Rp 135.250,00");
  expect(reqs.filter((r) => r.method === "POST" && r.url.endsWith("/accounts/gina/transactions"))).toHaveLength(1);

  await loadHistory(page);
  const rows = page.getByTestId("history-row");
  await expect(rows).toHaveCount(2);
  await expect(page.getByTestId("history-line")).toHaveCount(3);

  assertOnlyCiphertext(reqs);
});
