import type { Metadata } from "next";
import { Caveat, Figtree, Geist_Mono, Rock_Salt } from "next/font/google";
import { connection } from "next/server";
import "./globals.css";

// the shop's sign
const logo = Rock_Salt({
  variable: "--font-logo",
  weight: "400",
  subsets: ["latin"],
});

// handwritten headings, notes and price tags
const hand = Caveat({
  variable: "--font-hand",
  subsets: ["latin"],
});

// everything that must be read quickly (body text, forms, buttons)
const body = Figtree({
  variable: "--font-body",
  subsets: ["latin"],
});

const mono = Geist_Mono({
  variable: "--font-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "Sisterpedia — Toko Saudari Anime",
  description: "Toko kakak dan adik perempuan anime dengan saldo dan transaksi terenkripsi homomorfik (CKKS, Lattigo WebAssembly).",
};

export default async function RootLayout({ children }: LayoutProps<"/">) {
  // Render per request so Next.js can put the CSP nonce (proxy.ts) on its inline scripts.
  await connection();
  return (
    <html lang="id" className={`${logo.variable} ${hand.variable} ${body.variable} ${mono.variable}`}>
      <body>
        <svg aria-hidden="true" width="0" height="0" style={{ position: "absolute" }}>
          <defs>
            <filter id="rough" x="-5%" y="-5%" width="110%" height="110%">
              <feTurbulence type="fractalNoise" baseFrequency="0.035" numOctaves="2" seed="7" result="noise" />
              <feDisplacementMap in="SourceGraphic" in2="noise" scale="3.5" xChannelSelector="R" yChannelSelector="G" />
            </filter>
          </defs>
        </svg>
        {children}
      </body>
    </html>
  );
}
