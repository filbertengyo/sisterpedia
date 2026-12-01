import { server } from "../serverApi";
import type { Catalog } from "./types";

let catalogPromise: Promise<Catalog> | null = null;

/** Proxies server GET /catalog; cached for the life of the page. */
export function getCatalog(): Promise<Catalog> {
  catalogPromise ??= server<Catalog>("/catalog");
  catalogPromise.catch(() => {
    catalogPromise = null;
  });
  return catalogPromise;
}
