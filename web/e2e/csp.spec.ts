import { expect, test } from "@playwright/test";
import { activate, checkBalance, ready, topup } from "./helpers";

// Content-Security-Policy (proxy.ts, lib/csp.ts): inline scripts run only with
// the per-request nonce Next.js puts on its own scripts, and no script may come
// from another origin. The app itself must keep working under the policy.

declare global {
  interface Window {
    __cspViolations: { directive: string; blocked: string }[];
    __pwned?: string;
  }
}

function directives(csp: string): Map<string, string[]> {
  return new Map(
    csp
      .split(";")
      .map((d) => d.trim().split(/\s+/))
      .filter((d) => d[0])
      .map(([name, ...values]) => [name, values]),
  );
}

test.beforeEach(async ({ context }) => {
  // Init scripts are injected by the browser tooling, not by the page, so the CSP does not apply to them.
  await context.addInitScript(() => {
    window.__cspViolations = [];
    document.addEventListener("securitypolicyviolation", (e) =>
      window.__cspViolations.push({ directive: e.effectiveDirective, blocked: e.blockedURI }),
    );
  });
});

test("the CSP header forbids inline and third-party scripts and every page script carries the nonce", async ({ page }) => {
  const nonces = new Set<string>();
  for (let i = 0; i < 2; i++) {
    const res = await page.goto("/");
    const csp = res!.headers()["content-security-policy"];
    expect(csp, "Content-Security-Policy header").toBeTruthy();
    const d = directives(csp);
    const scriptSrc = d.get("script-src")!;

    expect(scriptSrc).not.toContain("'unsafe-inline'");
    expect(scriptSrc).not.toContain("'unsafe-eval'");
    expect(scriptSrc).not.toContain("'strict-dynamic'"); // would let a trusted script load any origin
    const nonce = scriptSrc.find((v) => v.startsWith("'nonce-"));
    expect(nonce).toBeTruthy();
    expect(scriptSrc.filter((v) => v !== "'self'" && v !== nonce && v !== "'wasm-unsafe-eval'")).toEqual([]);
    expect(d.get("script-src-attr")).toEqual(["'none'"]);
    expect(d.get("worker-src")).toEqual(["'self'"]);
    expect(d.get("object-src")).toEqual(["'none'"]);
    expect(d.get("base-uri")).toEqual(["'self'"]);
    nonces.add(nonce!);

    // Every script the server rendered carries this response's nonce
    // (read from the HTML: browsers hide the nonce attribute from the DOM).
    const html = await res!.text();
    const tags = html.match(/<script\b[^>]*>/g) ?? [];
    expect(tags.length).toBeGreaterThan(0);
    const value = nonce!.slice("'nonce-".length, -1);
    expect(tags.filter((t) => !t.includes(`nonce="${value}"`)), "scripts without the nonce").toEqual([]);
  }
  expect(nonces.size, "a fresh nonce per response").toBe(2);
});

test("injected inline scripts, inline handlers and third-party scripts are blocked", async ({ page }) => {
  await ready(page);

  const result = await page.evaluate(async () => {
    const waitForViolation = (directive: string) =>
      new Promise<void>((resolve) => {
        const check = () =>
          window.__cspViolations.some((v) => v.directive === directive) ? resolve() : setTimeout(check, 20);
        check();
      });

    // inline <script> without the nonce
    const inline = document.createElement("script");
    inline.textContent = "window.__pwned = 'inline'";
    document.body.append(inline);

    // inline event handler attribute
    const img = document.createElement("img");
    img.setAttribute("onerror", "window.__pwned = 'handler'");
    img.src = "data:,broken";
    document.body.append(img);

    // a script from another origin (the violation fires before any network request)
    const external = document.createElement("script");
    external.src = "https://cdn.example.com/evil.js";
    document.body.append(external);

    // a module import from another origin
    const imported = await import("https://cdn.example.com/evil.mjs" as string)
      .then(() => "loaded")
      .catch(() => "blocked");

    await Promise.race([
      Promise.all([waitForViolation("script-src-elem"), waitForViolation("script-src-attr")]),
      new Promise((r) => setTimeout(r, 5000)),
    ]);
    return { pwned: window.__pwned ?? null, imported, violations: window.__cspViolations };
  });

  expect(result.pwned).toBeNull();
  expect(result.imported).toBe("blocked");
  expect(result.violations).toEqual(
    expect.arrayContaining([
      { directive: "script-src-elem", blocked: "inline" },
      { directive: "script-src-attr", blocked: "inline" },
      { directive: "script-src-elem", blocked: "https://cdn.example.com/evil.js" },
      { directive: "script-src-elem", blocked: "https://cdn.example.com/evil.mjs" },
    ]),
  );
});

test("the app works under the CSP without any violation", async ({ page }) => {
  const consoleCsp: string[] = [];
  page.on("console", (m) => {
    if (/Content.Security.Policy/i.test(m.text())) consoleCsp.push(m.text());
  });

  await ready(page); // loads the crypto worker, wasm_exec.js and compiles the WASM bridge
  await activate(page, "csp_user", "p1");
  await topup(page, "1000");
  expect(await checkBalance(page)).toBe("Rp 1.000,00");

  expect(await page.evaluate(() => window.__cspViolations)).toEqual([]);
  expect(consoleCsp).toEqual([]);
});
