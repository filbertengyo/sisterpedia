import type { NextConfig } from "next";

const nextConfig: NextConfig = {
  output: "standalone", // untuk image Docker
  async headers() {
    const common = [
      { key: "X-Content-Type-Options", value: "nosniff" },
      { key: "Referrer-Policy", value: "no-referrer" },
      { key: "Cross-Origin-Opener-Policy", value: "same-origin" },
      { key: "X-Frame-Options", value: "DENY" },
    ];
    // Content-Security-Policy is set per request (with a nonce) in proxy.ts.
    return [{ source: "/:path*", headers: common }];
  },
};

export default nextConfig;
