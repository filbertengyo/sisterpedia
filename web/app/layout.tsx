import type { Metadata } from "next";
import { Geist, Geist_Mono } from "next/font/google";
import { connection } from "next/server";
import "./globals.css";

const geistSans = Geist({
  variable: "--font-geist-sans",
  subsets: ["latin"],
});

const geistMono = Geist_Mono({
  variable: "--font-geist-mono",
  subsets: ["latin"],
});

export const metadata: Metadata = {
  title: "Sisterpedia — Toko Daring FHE (CKKS)",
  description: "Toko daring dengan saldo dan transaksi terenkripsi homomorfik (CKKS, Lattigo WebAssembly).",
};

export default async function RootLayout({ children }: LayoutProps<"/">) {
  // Render per request so Next.js can put the CSP nonce (proxy.ts) on its inline scripts.
  await connection();
  return (
    <html lang="id" className={`${geistSans.variable} ${geistMono.variable}`}>
      <body>{children}</body>
    </html>
  );
}
