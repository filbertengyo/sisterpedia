import { fileURLToPath } from "node:url";
import { defineConfig } from "vitest/config";

export default defineConfig({
  resolve: {
    alias: { "@": fileURLToPath(new URL(".", import.meta.url)) },
  },
  test: {
    include: ["lib/**/*.test.ts"],
    environment: "node",
    // Several tests generate real CKKS keys inside the WASM bridge (seconds each).
    testTimeout: 60_000,
    hookTimeout: 60_000,
  },
});
