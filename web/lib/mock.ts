// Mock shop (NEXT_PUBLIC_MOCK=1): same interface as the real shop module but
// with fake ciphertext previews and in-memory state, so the GUI can be
// developed and demoed without the server or the WASM bundle. No crypto.
import { checkoutWith } from "./checkout";
import { checkCartLines, readCartLines } from "./crypto/cart";
import { apply as auditApply, newLedger, toReport, type Ledger } from "./crypto/shop/audit/engine";
import type { Operation } from "./crypto/shop/operations";
import { round2 } from "./format";
import {
  ShopError,
  type ActivateResult,
  type BalanceView,
  type CartItem,
  type Catalog,
  type CipherView,
  type HistoryItem,
  type HistoryResult,
  type ImportResult,
  type LocalUser,
  type Meta,
  type Shop,
  type ShopConfig,
  type TransactBatchResult,
  type TransactResult,
} from "./types";
import { checkBillBound, checkCartBound, checkTopupBound, DEFAULT_MAX_VALUE, validateAmount, validateQuantity, validateUserId } from "./validate";

const CATALOG: Catalog = {
  products: [
    { product_id: "P001", numeric_id: 1, name: "Nezuko Kamado", base_price: 12500, image_url: "https://static.wikia.nocookie.net/kimetsu-no-yaiba-fanon/images/3/3b/Nezuko_Kamado_%28The_Next_Generation%29.jpg/revision/latest?cb=20250222220947", zoom: 1.0, pan_x: 0.5, pan_y: 0.0 },
    { product_id: "P002", numeric_id: 2, name: "Rem", base_price: 15000, image_url: "https://preview.redd.it/character-analysis-rem-makes-up-the-heart-of-rezero-v0-jayjusbyuocf1.jpeg?auto=webp&s=9daef29c3e390cfefdc0c18ff2550890d7e6c93a", zoom: 1.0, pan_x: 0.5, pan_y: 0.5 },
    { product_id: "P003", numeric_id: 3, name: "Ram", base_price: 17500, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcS0piwLX0QfW9n1UXEB61f7FTtan6c3uoxxzNhWxy-GvYreLNY8gWKdam9J&s=10", zoom: 1.0, pan_x: 0.5, pan_y: 0.0 },
    { product_id: "P004", numeric_id: 4, name: "Ichika Nakano", base_price: 9000, image_url: "https://i.ebayimg.com/images/g/28QAAOSwoNJmeAe~/s-l1200.jpg", zoom: 1.0, pan_x: 0.5, pan_y: 0.5 },
    { product_id: "P005", numeric_id: 5, name: "Nino Nakano", base_price: 5000, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcQB-pv0yv8xOUPLn9p5czBb3SDN9FnvsSSkjLYykLkhcQ&s=10", zoom: 1.0, pan_x: 0.5, pan_y: 0.0 },
    { product_id: "P006", numeric_id: 6, name: "Miku Nakano", base_price: 35000, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcQQlo3fqeYB9AexYTwT4dpXhytTRVQrPVybJPLUnWJNl8LYJXuQinyfrWQ&s=10", zoom: 1.0, pan_x: 1.0, pan_y: 0.571 },
    { product_id: "P007", numeric_id: 7, name: "Yotsuba Nakano", base_price: 20000, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcQWIbrbwci8sjqc0tmfvJiaK3dhqGq6ogw7OsJyYRAVzA&s=10", zoom: 1.0, pan_x: 0.5, pan_y: 0.161 },
    { product_id: "P008", numeric_id: 8, name: "Itsuki Nakano", base_price: 25000, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcR24wjmlk_knP3ioHHBI0Pr9QwHstYJ85rP1lbBj_2tcw&s=10", zoom: 1.162, pan_x: 0.528, pan_y: 0.245 },
    { product_id: "P009", numeric_id: 9, name: "Yui Hirasawa", base_price: 27500, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcTU0_Vw5PhPrR5t5r_HgE9B_5kB5Jjv-IFExb_Se8PK2JMaJdWZ0sbiylPp&s=10", zoom: 1.0, pan_x: 0.5, pan_y: 0.186 },
    { product_id: "P010", numeric_id: 10, name: "Ui Hirasawa", base_price: 30000, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcSbxVwYK3u8eZXYrqr4ksd_smf4XF0MJd4t9G4zfu3VeA&s=10", zoom: 1.0, pan_x: 0.5, pan_y: 0.0 },
    { product_id: "P011", numeric_id: 11, name: "Satsuki Kiryuin", base_price: 22500, image_url: "https://davedalessiowrites.wordpress.com/wp-content/uploads/2023/04/satsuki-kiryuin.png", zoom: 1.0, pan_x: 0.5, pan_y: 0.5 },
    { product_id: "P012", numeric_id: 12, name: "Ryuko Matoi", base_price: 32500, image_url: "https://thevaultpublication.com/wp-content/uploads/2015/03/kill_la_kill__matoi_ryuko_by_randyhuang-d6twp3i.jpg?w=640", zoom: 1.0, pan_x: 0.5, pan_y: 0.5 },
    { product_id: "P013", numeric_id: 13, name: "Rin Tohsaka", base_price: 35000, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcTOHdBp9hsyI_QuuD55Pfr4FnbcmFxP8Qcm4lurCY3nYng8fhAbVfoGGHZ4&s=10", zoom: 1.162, pan_x: 0.831, pan_y: 0.309 },
    { product_id: "P014", numeric_id: 14, name: "Sakura Matou", base_price: 20000, image_url: "https://www.fiheroe.com/cdn/shop/files/fate-stay-night-sakura-matou-silver-anime-jewelry-lucky-stone-dark-sakura-heart-pendant-silver-chain-22in-27463826866229_1280x.jpg?v=1764910281", zoom: 1.568, pan_x: 0.42, pan_y: 0.273 },
    { product_id: "P015", numeric_id: 15, name: "Kagami Hiiragi", base_price: 25000, image_url: "https://static.wikia.nocookie.net/yuripedia/images/c/c3/B1ce938296deb_00.jpg/revision/latest?cb=20181220155351", zoom: 1.0, pan_x: 0.5, pan_y: 0.5 },
    { product_id: "P016", numeric_id: 16, name: "Tsukasa Hiiragi", base_price: 27500, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRuWAsxeTPXXVOj6WO8KJxsOT61f8Nfyd6awtfE5cipyw&s=10", zoom: 1.0, pan_x: 0.5, pan_y: 0.443 },
    { product_id: "P017", numeric_id: 17, name: "Karen Araragi", base_price: 30000, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRFbkhGL1YaL8WuD12rga9rmq0EAuBa2fTn9SsB0sz3zA&s=10", zoom: 1.0, pan_x: 0.465, pan_y: 0.5 },
    { product_id: "P018", numeric_id: 18, name: "Tsukihi Araragi", base_price: 22500, image_url: "https://a.storyblok.com/f/178900/1200x675/b976399780/nisemonogatari-tsukihi-poking-tounge-out.jpg/m/1200x0/filters:quality(95)format(webp)", zoom: 1.0, pan_x: 0.821, pan_y: 0.5 },
    { product_id: "P019", numeric_id: 19, name: "Shiro", base_price: 32500, image_url: "https://thicc.mywaifulist.moe/waifus/364/af966b6c6d0123979d780ead03556754482b5e4da4d268917f6c55cb62872394_thumb.jpg", zoom: 1.0, pan_x: 0.5, pan_y: 0.5 },
    { product_id: "P020", numeric_id: 20, name: "Kirino Kousaka", base_price: 35000, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcQJ5gU4l994tQEq2s2-85_PHwizKk4CmJYM0bRquosTyIAeQtCn2r4wEqY-&s=10", zoom: 1.0, pan_x: 0.619, pan_y: 0.5 },
    { product_id: "P021", numeric_id: 21, name: "Kotori Itsuka", base_price: 20000, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcSvxmDsC2_MCeNtM895x0TLgKKFOR0n4OgXgAl8ubmMbmumVXfILfVUg9BB&s=10", zoom: 1.0, pan_x: 0.5, pan_y: 0.5 },
    { product_id: "P022", numeric_id: 22, name: "Ruby Hoshino", base_price: 25000, image_url: "https://www.instagram.com/p/DWbnpaeFcAV/media/?size=l", zoom: 1.0, pan_x: 0.5, pan_y: 0.0 },
    { product_id: "P023", numeric_id: 23, name: "Hitori Gotou", base_price: 27500, image_url: "https://s.pacn.ws/1/p/1dx/bocchi-the-rock-tsuchinoko-bocchi-arm-pillow-cushion-898723.4.webp?v=t5c46z", zoom: 1.0, pan_x: 0.95, pan_y: 0.5 },
    { product_id: "P024", numeric_id: 24, name: "Futari Gotou", base_price: 30000, image_url: "https://i.pinimg.com/736x/67/11/40/6711402a6674a5d1763a62c7b82e2e25.jpg", zoom: 1.0, pan_x: 0.5, pan_y: 0.5 },
    { product_id: "P025", numeric_id: 25, name: "Nijika Ijichi", base_price: 22500, image_url: "https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcRbEwW2jJR5jDbKowZ6NFQipERhm7Lv8Elh6GMcsKUfwQ&s=10", zoom: 1.0, pan_x: 0.5, pan_y: 0.5 },
    { product_id: "P026", numeric_id: 26, name: "Seika Ijichi", base_price: 32500, image_url: "https://i.pinimg.com/originals/0a/b6/32/0ab6323ab31dd2cfc18d9c2d4a788933.jpg", zoom: 1.35, pan_x: 0.488, pan_y: 0.0 },
  ],
  discounts: [
    { code: "NONE", numeric_id: 0, percent: 0, fixed: 0 },
    { code: "DISC10", numeric_id: 1, percent: 0.1, fixed: 0 },
    { code: "FLAT500", numeric_id: 2, percent: 0, fixed: 500 },
    { code: "COMBO", numeric_id: 3, percent: 0.1, fixed: 500 },
  ],
};

const PROFILES = [
  { name: "p1", logN: 13, maxLevel: 2, slots: 4096, logDefaultScale: 40, logQP: 201, maxValue: 524287, maxCartItems: 16 },
  { name: "p2", logN: 14, maxLevel: 3, slots: 8192, logDefaultScale: 40, logQP: 241, maxValue: 524287, maxCartItems: 16 },
];

// binary sizes measured for the real profiles (per level)
const CT_BYTES: Record<string, number[]> = { p1: [131_390, 262_478, 393_566], p2: [262_462, 524_622, 786_782, 1_048_942] };

const B64 = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/";

function fakeB64(n = 80): string {
  let s = "";
  for (let i = 0; i < n; i++) s += B64[Math.floor(Math.random() * 64)];
  return s;
}

interface MockAccount {
  profile: string;
  balance: number;
  history: {
    id: string;
    created_at: string;
    lines: { product_id: string; quantity: number; discount_code: string }[];
    total: number;
  }[];
}

export function createMockShop(): Shop {
  const catalog = CATALOG;
  const local = new Map<string, LocalUser>();
  const carts = new Map<string, CartItem[]>();
  const server = new Map<string, MockAccount>();
  const cts = new Map<string, string>();
  const ledgers = new Map<string, Ledger>();
  const audited = (operation: Operation) => {
    const ledger = ledgers.get(operation.userId);
    if (ledger) auditApply(ledger, operation);
  };
  let seq = 0;

  const delay = (ms = 120) => new Promise((r) => setTimeout(r, ms));
  const meta = (path: string, method = "GET", status = 200): Meta => ({
    requests: [{ method, path, status, ms: 42, request_bytes: method === "POST" ? 524_000 : 0, response_bytes: 524_000 }],
    timings: { encrypt_ms: 9, decrypt_ms: 3, total_ms: 60 },
  });
  const ct = (profile: string, level: number): CipherView => {
    const b64 = fakeB64(4000);
    const ref = `mock-${++seq}`;
    cts.set(ref, b64);
    return { preview: b64.slice(0, 60) + "...", preview_body: "..." + b64.slice(2000, 2060) + "...", bytes: CT_BYTES[profile][level], b64_length: Math.ceil(CT_BYTES[profile][level] / 3) * 4, ref, level, log2_scale: 40 };
  };
  const noise = () => (Math.random() - 0.5) * 2e-5;

  function need(userId: string): MockAccount {
    if (!local.has(userId)) throw new ShopError("keys_not_found", `no local keys for ${userId}`);
    const a = server.get(userId);
    if (!a) throw new ShopError("account_not_found", `account ${userId} is not activated`, 404);
    return a;
  }

  function bv(userId: string, a: MockAccount, path: string, method = "GET"): BalanceView {
    const maxL = a.profile === "p1" ? 2 : 3;
    const level = a.history.length > 0 ? maxL - 2 : maxL;
    const raw = a.balance + noise();
    return { user_id: userId, balance: round2(raw), balance_raw: raw, negative: round2(raw) < 0, enc_balance: ct(a.profile, level), meta: meta(path, method) };
  }

  const shop: Shop = {
    async init() {},
    async getConfig(): Promise<ShopConfig> {
      return { profiles: PROFILES, default_profile: "p1", max_value: DEFAULT_MAX_VALUE, tolerance: 0.25, server_api: "mock", mock: true, bridge_version: "mock" };
    },
    async listUsers() {
      return [...local.values()];
    },
    async getCatalog() {
      return catalog;
    },
    async activate(userId, profile): Promise<ActivateResult> {
      const v = validateUserId(userId);
      if (!v.ok) throw new ShopError("invalid_input", v.message);
      await delay(400);
      if (server.has(userId)) throw new ShopError("account_exists", `account ${userId} exists`, 409);
      local.set(userId, { user_id: userId, profile });
      const a: MockAccount = { profile, balance: 0, history: [] };
      server.set(userId, a);
      const big = profile === "p1";
      const b = bv(userId, a, "/accounts", "POST");
      audited({ op: "activate", userId, profile, balanceRaw: b.balance_raw });
      return {
        ...b,
        status: "activated",
        profile,
        artifact_bytes: {
          public_key: big ? 524_350 : 1_310_830,
          relin_key: big ? 1_573_150 : 5_243_170,
          galois_keys: big ? 4 * 1_573_150 : 4 * 5_243_170,
        },
      };
    },
    async getBalance(userId) {
      const a = need(userId);
      await delay();
      const b = bv(userId, a, `/accounts/${userId}/balance`);
      audited({ op: "balance", userId, balanceRaw: b.balance_raw });
      return b;
    },
    async topup(userId, amount) {
      const a = need(userId);
      const v = validateAmount(amount);
      if (!v.ok) throw new ShopError("invalid_input", v.message);
      const g = checkTopupBound(a.balance, amount);
      if (!g.ok) throw new ShopError("value_out_of_range", g.message);
      await delay();
      a.balance += amount;
      const b = bv(userId, a, `/accounts/${userId}/topup`, "POST");
      audited({ op: "topup", userId, amount, balanceRaw: b.balance_raw });
      return b;
    },
    async transact(userId, productId, quantity, discountCode): Promise<TransactResult> {
      const a = need(userId);
      const vq = validateQuantity(quantity);
      if (!vq.ok) throw new ShopError("invalid_input", vq.message);
      const p = catalog.products.find((x) => x.product_id === productId);
      if (!p) throw new ShopError("product_not_found", productId, 404);
      const code = discountCode || "NONE";
      const d = catalog.discounts.find((x) => x.code === code);
      if (!d) throw new ShopError("discount_not_found", code, 404);
      const g = checkBillBound(p.base_price, quantity, a.balance);
      if (!g.ok) throw new ShopError("value_out_of_range", g.message);
      await delay(200);
      const total = p.base_price * quantity * (1 - d.percent) - d.fixed;
      a.balance -= total;
      const id = `MOCK${Date.now()}${++seq}`;
      a.history.push({ id, created_at: new Date().toISOString(), lines: [{ product_id: productId, quantity, discount_code: code }], total });
      const b = bv(userId, a, `/accounts/${userId}/transactions`, "POST");
      const maxL = a.profile === "p1" ? 2 : 3;
      const raw = total + noise();
      audited({
        op: "transact",
        userId,
        transactionId: id,
        lines: [
          { productId, quantity, basePrice: p.base_price, discount: { code: d.code, percent: d.percent, fixed: d.fixed } },
        ],
        totalRaw: raw,
        balanceRaw: b.balance_raw,
      });
      return {
        ...b,
        transaction_id: id,
        product_id: productId,
        quantity,
        discount_code: code,
        total: round2(raw),
        total_raw: raw,
        enc_total: ct(a.profile, maxL - 2),
        enc_quantity: ct(a.profile, maxL),
        enc_metadata: ct(a.profile, maxL),
        warnings: b.negative ? ["insufficient_balance"] : [],
      };
    },
    checkout: (userId, items) => checkoutWith(shop, userId, items),

    async transactBatch(userId, items): Promise<TransactBatchResult> {
      const a = need(userId);
      const limit = PROFILES.find((p) => p.name === a.profile)!.maxCartItems;
      if (!Array.isArray(items) || items.length === 0) throw new ShopError("invalid_input", "the cart is empty");
      if (items.length > limit) {
        throw new ShopError("invalid_input", `the cart holds at most ${limit} items, got ${items.length}`);
      }
      const seen = new Set<string>();
      const lines = items.map((it, i) => {
        const vq = validateQuantity(it.quantity);
        if (!vq.ok) throw new ShopError("invalid_input", `items[${i}]: ${vq.message}`);
        const p = catalog.products.find((x) => x.product_id === it.productId);
        if (!p) throw new ShopError("product_not_found", `items[${i}]: unknown product ${it.productId}`, 404);
        if (seen.has(p.product_id)) {
          throw new ShopError("invalid_input", `items[${i}]: product ${p.product_id} is already in the cart`);
        }
        seen.add(p.product_id);
        const code = it.discountCode || "NONE";
        const d = catalog.discounts.find((x) => x.code === code);
        if (!d) throw new ShopError("discount_not_found", `items[${i}]: unknown discount ${code}`, 404);
        return { p, d, quantity: it.quantity };
      });
      const g = checkCartBound(lines.map((l) => ({ price: l.p.base_price, quantity: l.quantity })), a.balance);
      if (!g.ok) throw new ShopError("value_out_of_range", g.message);
      await delay(250);
      const total = lines.reduce((sum, l) => sum + l.p.base_price * l.quantity * (1 - l.d.percent) - l.d.fixed, 0);
      a.balance -= total;
      const id = `MOCK${Date.now()}${++seq}`;
      const bought = lines.map((l) => ({ product_id: l.p.product_id, quantity: l.quantity, discount_code: l.d.code }));
      a.history.push({ id, created_at: new Date().toISOString(), lines: bought, total });
      const b = bv(userId, a, `/accounts/${userId}/transactions/batch`, "POST");
      const maxL = a.profile === "p1" ? 2 : 3;
      const raw = total + noise();
      audited({
        op: "transact",
        userId,
        transactionId: id,
        lines: lines.map((l) => ({
          productId: l.p.product_id,
          quantity: l.quantity,
          basePrice: l.p.base_price,
          discount: { code: l.d.code, percent: l.d.percent, fixed: l.d.fixed },
        })),
        totalRaw: raw,
        balanceRaw: b.balance_raw,
      });
      return {
        ...b,
        transaction_id: id,
        lines: bought,
        total: round2(raw),
        total_raw: raw,
        enc_total: ct(a.profile, maxL - 2),
        enc_quantities: ct(a.profile, maxL),
        enc_metadata: ct(a.profile, maxL),
        warnings: b.negative ? ["insufficient_balance"] : [],
      };
    },
    async getHistory(userId): Promise<HistoryResult> {
      const a = need(userId);
      await delay();
      const maxL = a.profile === "p1" ? 2 : 3;
      const items: HistoryItem[] = a.history.map((h) => {
        const raw = h.total + noise();
        return {
          transaction_id: h.id,
          created_at: h.created_at,
          lines: h.lines,
          total: round2(raw),
          total_raw: raw,
          enc_total: ct(a.profile, maxL - 2),
          enc_metadata: ct(a.profile, maxL),
          warning: null,
        };
      });
      audited({
        op: "history",
        userId,
        items: items.map((it) => ({
          transactionId: it.transaction_id,
          createdAt: it.created_at,
          lines: it.lines.map((l) => ({ productId: l.product_id, quantity: l.quantity, discountCode: l.discount_code })),
          totalRaw: it.total_raw,
        })),
      });
      return { user_id: userId, items, meta: meta(`/accounts/${userId}/transactions`) };
    },
    async exportKeys(userId) {
      if (!local.has(userId)) throw new ShopError("keys_not_found", userId);
      return new Blob([`mock key bundle for ${userId} (no real keys in mock mode)`], { type: "application/zip" });
    },
    async importKeys(userId): Promise<ImportResult> {
      if (local.has(userId)) throw new ShopError("user_exists_locally", userId);
      const profile = server.get(userId)?.profile ?? "p1";
      local.set(userId, { user_id: userId, profile });
      return { status: "imported", user_id: userId, profile };
    },
    async deleteLocalKeys(userId) {
      local.delete(userId);
      carts.delete(userId);
      ledgers.delete(userId);
    },
    async getCart(userId) {
      if (!local.has(userId)) throw new ShopError("keys_not_found", `no local keys for ${userId}`);
      return readCartLines(carts.get(userId));
    },
    async saveCart(userId, items) {
      const user = local.get(userId);
      if (!user) throw new ShopError("keys_not_found", `no local keys for ${userId}`);
      const limit = PROFILES.find((p) => p.name === user.profile)!.maxCartItems;
      const cart = checkCartLines(items, limit);
      carts.set(userId, cart);
      return readCartLines(cart);
    },
    async getCiphertext(ref) {
      const v = cts.get(ref);
      if (!v) throw new ShopError("invalid_input", "ciphertext no longer cached");
      return v;
    },
    audit: {
      async activate(userId, options = {}) {
        const v = validateUserId(userId);
        if (!v.ok) throw new ShopError("invalid_input", v.message);
        if (ledgers.has(userId)) throw new ShopError("invalid_input", `audit mode is already on for ${userId}; deactivate it first`);
        let ledger: Ledger;
        if (options.balance !== undefined) {
          ledger = newLedger(userId, { balance: options.balance });
        } else {
          const a = need(userId);
          ledger = newLedger(userId, { raw: a.balance + noise(), baseline: a.history.map((h) => h.id) });
        }
        ledgers.set(userId, ledger);
        return toReport(ledger);
      },
      async deactivate(userId) {
        ledgers.delete(userId);
      },
      async isActive(userId) {
        return ledgers.has(userId);
      },
      async report(userId) {
        const ledger = ledgers.get(userId);
        return ledger ? toReport(structuredClone(ledger)) : null;
      },
    },
  };
  return shop;
}
