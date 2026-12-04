// Content-Security-Policy of the web app (applied by proxy.ts).
//
// Scripts: only this origin plus the inline bootstrap scripts Next.js renders
// with the per-request nonce. No 'unsafe-inline' (injected inline scripts are
// blocked), no 'strict-dynamic' and no other hosts (third-party scripts are
// blocked, even when a trusted script tries to load one).
// 'wasm-unsafe-eval' only allows compiling the CKKS WebAssembly bridge.

function originOf(url: string): string {
  try {
    return new URL(url).origin;
  } catch {
    return "";
  }
}

/** Address of the REST server as seen by the browser (same variable as lib/crypto/shop/config.ts). */
const SERVER_ORIGIN = originOf(process.env.NEXT_PUBLIC_SERVER_API ?? "http://localhost:8000");

/** A fresh, unguessable nonce for one response. */
export function createNonce(): string {
  const bytes = new Uint8Array(16);
  crypto.getRandomValues(bytes);
  return btoa(String.fromCharCode(...bytes));
}

export function buildCsp(nonce: string): string {
  return [
    "default-src 'self'",
    `script-src 'self' 'nonce-${nonce}' 'wasm-unsafe-eval'`,
    "script-src-attr 'none'",
    "worker-src 'self'",
    `connect-src 'self' ${SERVER_ORIGIN}`.trim(),
    "img-src 'self' https: data: blob:",
    "style-src 'self' 'unsafe-inline'",
    "font-src 'self'",
    "object-src 'none'",
    "base-uri 'self'",
    "form-action 'self'",
    "frame-ancestors 'none'",
  ].join("; ");
}
