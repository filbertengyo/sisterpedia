"use client";

import { useCallback, useEffect, useState } from "react";
import { getCartStore, getShop, MOCK, SERVER_API, serverApi } from "@/lib/api";
import { addLine, useCart } from "@/lib/cart";
import { describeError, type DisplayError } from "@/lib/errors";
import type { Catalog, LocalUser, Meta, RequestLog, ShopConfig } from "@/lib/types";
import { ActivateForm } from "./ActivateForm";
import { BalancePanel } from "./BalancePanel";
import { Cart } from "./Cart";
import { ErrorBanner } from "./ErrorBanner";
import { HistoryTable } from "./HistoryTable";
import { KeysPanel } from "./KeysPanel";
import { LogPanel, type LogEntry } from "./LogPanel";
import { DEV_KEY, DevContext, setPref, usePref } from "./prefs";
import { ProductDetail } from "./ProductDetail";
import type { Runner } from "./runner";
import s from "./shop.module.css";
import { Storefront } from "./Storefront";
import { TopupForm } from "./TopupForm";
import { UserSwitcher } from "./UserSwitcher";

const SECTIONS = [
  { id: "shop", label: "Katalog", testId: "nav-catalog" },
  { id: "orders", label: "Pesanan", testId: "nav-orders" },
  { id: "wallet", label: "Dompet", testId: "nav-wallet" },
  { id: "account", label: "Akun", testId: "nav-account" },
] as const;

type Section = (typeof SECTIONS)[number]["id"];

type Step = { name: "catalog" } | { name: "product"; id: string } | { name: "cart" };

const ACTIVE_KEY = "sisterpedia.activeUser";
const EMPTY_CATALOG: Catalog = { products: [], discounts: [] };

export function ShopApp() {
  const [config, setConfig] = useState<ShopConfig | null>(null);
  const [catalog, setCatalog] = useState<Catalog>(EMPTY_CATALOG);
  const [users, setUsers] = useState<LocalUser[]>([]);
  const [active, setActive] = useState("");
  const [section, setSection] = useState<Section>("shop");
  const [step, setStep] = useState<Step>({ name: "catalog" });
  const [qtyText, setQtyText] = useState("1");
  const [error, setError] = useState<(DisplayError & { action?: string }) | null>(null);
  const [logs, setLogs] = useState<LogEntry[]>([]);
  const [online, setOnline] = useState<boolean | null>(null);
  const [initError, setInitError] = useState<DisplayError | null>(null);
  const dev = usePref(DEV_KEY) === "1";
  const cartStore = getCartStore();
  const cart = useCart(cartStore, active);
  const activeProfile = users.find((u) => u.user_id === active)?.profile;
  const cartLimit =
    config?.profiles.find((p) => p.name === activeProfile)?.maxCartItems ?? Math.max(1, ...(config?.profiles.map((p) => p.maxCartItems) ?? [1]));

  const addLogs = useCallback((action: string, user: string, requests: RequestLog[] | undefined) => {
    if (!requests?.length) return;
    const at = new Date().toLocaleTimeString("id-ID");
    setLogs((prev) => [...requests.map((r) => ({ ...r, at, action, user })), ...prev].slice(0, 200));
  }, []);

  const refreshUsers = useCallback(async (select?: string) => {
    const list = await getShop().listUsers();
    setUsers(list);
    setActive((cur) => {
      const want = select ?? cur;
      const next = list.some((u) => u.user_id === want) ? want : (list[0]?.user_id ?? "");
      if (next) localStorage.setItem(ACTIVE_KEY, next);
      else localStorage.removeItem(ACTIVE_KEY);
      return next;
    });
  }, []);

  const loadCatalog = useCallback(async () => {
    try {
      setCatalog(await serverApi.getCatalog());
      setOnline(true);
    } catch {
      setOnline(false);
    }
  }, []);

  useEffect(() => {
    let cancelled = false;
    (async () => {
      try {
        const shop = getShop();
        await shop.init();
        const cfg = await shop.getConfig();
        if (cancelled) return;
        setConfig(cfg);
        const saved = localStorage.getItem(ACTIVE_KEY) ?? undefined;
        await refreshUsers(saved);
      } catch (err) {
        if (!cancelled) setInitError(describeError(err));
      }
      await loadCatalog();
    })();
    const timer = setInterval(async () => setOnline(await serverApi.health()), 10000);
    return () => {
      cancelled = true;
      clearInterval(timer);
    };
  }, [refreshUsers, loadCatalog]);

  const run: Runner = useCallback(
    async (action, f) => {
      setError(null);
      try {
        const r = await f();
        const meta = (r as { meta?: Meta } | undefined)?.meta;
        addLogs(action, active, meta?.requests);
        setOnline(true);
        return r;
      } catch (err) {
        const log = (err as { log?: RequestLog }).log;
        addLogs(action, active, log ? [log] : undefined);
        const d = describeError(err);
        if (d.code === "server_unreachable") setOnline(false);
        setError({ ...d, action });
        return undefined;
      }
    },
    [active, addLogs],
  );

  function selectUser(id: string) {
    setActive(id);
    localStorage.setItem(ACTIVE_KEY, id);
    setError(null);
  }

  function go(next: Section) {
    setSection(next);
    setError(null);
    if (next === "shop") setStep({ name: "catalog" });
    window.scrollTo({ top: 0 });
  }

  function openProduct(id: string) {
    if (step.name !== "product" || step.id !== id) setQtyText("1");
    setStep({ name: "product", id });
    window.scrollTo({ top: 0 });
  }

  function openCart() {
    setSection("shop");
    setError(null);
    setStep({ name: "cart" });
    window.scrollTo({ top: 0 });
  }

  async function addToCart(productId: string, quantity: number): Promise<boolean> {
    const r = await run("Masukkan ke keranjang", () => cartStore.change(active, (l) => addLine(l, { productId, quantity }, cartLimit)));
    return r !== undefined;
  }

  const product = step.name !== "product" ? undefined : catalog.products.find((p) => p.product_id === step.id);

  return (
    <DevContext.Provider value={dev}>
      <div className={s.app}>
        <div className={s.awning} aria-hidden="true" />
        <header className={s.header}>
          <button type="button" className={s.brand} onClick={() => go("shop")} aria-label="Sisterpedia, ke katalog">
            <span className={s.brandName}>Sisterpedia</span>
            <svg className={s.scribble} viewBox="0 0 300 24" preserveAspectRatio="none" aria-hidden="true">
              <path d="M4 16 C 60 6, 110 20, 170 10 S 260 6, 296 14" />
              <path d="M30 21 C 90 14, 160 22, 240 15" />
            </svg>
            <span className={s.stamp} aria-hidden="true">
              <span className={s.stampBig}>100%</span>
              Home
              <br />
              Grown
            </span>
          </button>
          <nav className={s.nav} aria-label="Menu utama">
            {SECTIONS.map((n) => (
              <button
                key={n.id}
                type="button"
                className={`${s.navLink} ${section === n.id ? s.navActive : ""}`}
                aria-current={section === n.id ? "page" : undefined}
                onClick={() => go(n.id)}
                data-testid={n.testId}
              >
                {n.label}
              </button>
            ))}
          </nav>
          <div className={s.headerRight}>
            <button
              type="button"
              className={s.cartTag}
              onClick={openCart}
              aria-label={active ? `Keranjang, ${cart.length} produk` : "Keranjang"}
              aria-current={section === "shop" && step.name === "cart" ? "page" : undefined}
              data-testid="nav-cart"
            >
              <svg className={s.cartIcon} viewBox="0 0 44 36" aria-hidden="true">
                <path d="M13 15 C13 4, 31 4, 31 15" />
                <path d="M4 15 H40 L35.5 32 H8.5 Z" />
                <path d="M15.5 19.5 L16.5 28 M22 19.5 V28 M28.5 19.5 L27.5 28" />
              </svg>
              {active && (
                <span className={s.cartCount} data-testid="cart-count">
                  {cart.length}
                </span>
              )}
            </button>
            <button type="button" className={s.wallet} onClick={() => go("account")} data-testid="active-user">
              <span className={s.walletLabel}>{active ? "Halo, saya" : "Belum punya akun?"}</span>
              <b className={s.walletName}>{active || "Buat akun"}</b>
            </button>
            <button type="button" role="switch" aria-checked={dev} className={s.devSwitch} onClick={() => setPref(DEV_KEY, dev ? "0" : "1")} data-testid="dev-toggle">
              <span className={s.devTrack} aria-hidden="true" />
              Detail teknis
            </button>
          </div>
        </header>

        <div className={s.bannerArea}>
          {initError && <ErrorBanner error={{ ...initError, action: "Inisialisasi" }} onClose={() => setInitError(null)} />}
          {online === false && !error && (
            <ErrorBanner error={{ code: "server_unreachable", message: "Toko sedang tidak dapat dihubungi. Coba lagi sebentar lagi.", action: "Koneksi" }} onClose={() => setOnline(null)} />
          )}
          <ErrorBanner error={error} onClose={() => setError(null)} />
        </div>

        <main className={s.main}>
          {/* Shop: catalog -> product -> cart (checkout) */}
          <div hidden={section !== "shop"}>
            {step.name === "cart" && (
              <nav aria-label="Breadcrumb" className={s.crumbs}>
                <ol>
                  <li>
                    <button type="button" onClick={() => setStep({ name: "catalog" })} data-testid="crumb-catalog">
                      Katalog
                    </button>
                  </li>
                  <li>
                    <span aria-current="page">Keranjang</span>
                  </li>
                </ol>
              </nav>
            )}
            {step.name === "product" && product && (
              <nav aria-label="Breadcrumb" className={s.crumbs}>
                <ol>
                  <li>
                    <button type="button" onClick={() => setStep({ name: "catalog" })} data-testid="crumb-catalog">
                      Katalog
                    </button>
                  </li>
                  <li>
                    <span aria-current="page">{product.name}</span>
                  </li>
                </ol>
              </nav>
            )}

            {step.name === "catalog" && (
              <div className={s.page}>
                <div className={s.pageHead}>
                  <h2>Katalog</h2>
                  <p className={s.hint}>Kakak dan adik perempuan dari anime favorit Anda. Pilih produk untuk melihat detailnya.</p>
                </div>
                {catalog.products.length > 0 ? (
                  <Storefront products={catalog.products} onOpen={openProduct} />
                ) : (
                  <div className={s.notice}>{online === false ? "Katalog belum dapat dimuat. Periksa koneksi lalu muat ulang halaman." : "Memuat katalog..."}</div>
                )}
              </div>
            )}

            {step.name === "product" && product && (
              <ProductDetail
                product={product}
                others={catalog.products.filter((p) => p.product_id !== product.product_id)}
                qtyText={qtyText}
                inCart={cart.find((l) => l.productId === product.product_id)?.quantity ?? 0}
                hasAccount={active !== ""}
                onQtyChange={setQtyText}
                onOpen={openProduct}
                onAdd={(q) => addToCart(product.product_id, q)}
                onOpenCart={openCart}
                onNeedAccount={() => go("account")}
              />
            )}

            {step.name === "cart" && (
              <Cart
                key={`cart-${active}`}
                userId={active}
                lines={cart}
                limit={cartLimit}
                catalog={catalog}
                store={cartStore}
                run={run}
                onShop={() => go("shop")}
                onOrders={() => go("orders")}
                onNeedAccount={() => go("account")}
              />
            )}
          </div>

          {/* Orders */}
          <div hidden={section !== "orders"} className={s.page}>
            {active ? <HistoryTable key={`h-${active}`} userId={active} catalog={catalog} run={run} /> : <NeedAccount onCreate={() => go("account")} />}
          </div>

          {/* Wallet: balance, then topping it up */}
          <div hidden={section !== "wallet"} className={s.page}>
            {active && config ? (
              <>
                <BalancePanel key={`b-${active}`} userId={active} run={run} />
                <TopupForm key={`t-${active}`} userId={active} maxValue={config.max_value} run={run} />
              </>
            ) : (
              <NeedAccount onCreate={() => go("account")} />
            )}
          </div>

          {/* Account: who is signed in, new accounts, key backup */}
          <div hidden={section !== "account"} className={s.page}>
            <div className={s.card}>
              <UserSwitcher users={users} active={active} onSelect={selectUser} />
            </div>
            {config && (
              <>
                <ActivateForm profiles={config.profiles} defaultProfile={config.default_profile} run={run} onActivated={(id) => void refreshUsers(id)} />
                <KeysPanel userId={active} run={run} onChanged={(id) => void refreshUsers(id)} />
              </>
            )}
          </div>

          {!config && !initError && <p className={s.hint}>Menyiapkan enkripsi di browser Anda...</p>}

          {dev && (
            <section className={s.devPanel} data-testid="dev-panel">
              <h2>Detail teknis</h2>
              <div className={s.row}>
                <span className={`${s.badge} ${online === false ? s.badgeBad : online ? s.badgeOk : ""}`} data-testid="server-status">
                  Server {MOCK ? "mock" : SERVER_API}: {online === null ? "…" : online ? "online" : "offline"}
                </span>
                <span className={`${s.badge} ${config ? s.badgeOk : initError ? s.badgeBad : ""}`} data-testid="wasm-status">
                  {config ? `Kripto WASM siap (${config.bridge_version.split(" ")[0]})` : initError ? "Kripto WASM gagal" : "Memuat kripto WASM…"}
                </span>
              </div>
              {config && (
                <dl className={s.kv}>
                  <dt>Pustaka</dt>
                  <dd>Lattigo v6 (WASM)</dd>
                  <dt>Profil</dt>
                  <dd>{config.profiles.map((p) => p.name).join(", ")}</dd>
                  <dt>Batas nilai</dt>
                  <dd>±{config.max_value.toLocaleString("id-ID")}</dd>
                </dl>
              )}
              <LogPanel entries={logs} />
            </section>
          )}
        </main>

        <footer className={s.footer}>
          <span>Saldo dan pesanan Anda dienkripsi di browser ini; toko hanya menghitung angka yang tidak bisa dibacanya.</span>
        </footer>
      </div>
    </DevContext.Provider>
  );
}

function NeedAccount({ onCreate }: { onCreate: () => void }) {
  return (
    <div className={s.notice}>
      Belum ada akun di browser ini.{" "}
      <button type="button" className={s.linkButton} onClick={onCreate}>
        Buat akun
      </button>{" "}
      atau pulihkan dari berkas cadangan untuk melanjutkan.
    </div>
  );
}
