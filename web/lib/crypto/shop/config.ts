export const API_BASE_URL = (process.env.NEXT_PUBLIC_API_BASE_URL ?? "http://localhost:8000").replace(/\/+$/, "");
export const DEFAULT_PROFILE = process.env.NEXT_PUBLIC_CKKS_PROFILE ?? "p1";

/** Largest absolute value accepted for encryption */
export const MAX_VALUE = 500_000;
export const TOLERANCE = 1e-2;
export const PREVIEW_LENGTH = 60;
