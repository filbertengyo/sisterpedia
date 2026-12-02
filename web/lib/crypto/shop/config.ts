// Same variable as the Docker build, Compose, next.config.ts (CSP) and Playwright.
export const API_BASE_URL = (process.env.NEXT_PUBLIC_SERVER_API ?? "http://localhost:8000").replace(/\/+$/, "");
export const DEFAULT_PROFILE = process.env.NEXT_PUBLIC_DEFAULT_PROFILE ?? "p1";

/** Largest absolute value accepted for encryption */
export const MAX_VALUE = 500_000;
export const TOLERANCE = 1e-2;
export const PREVIEW_LENGTH = 60;
