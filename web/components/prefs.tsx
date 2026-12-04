"use client";

import { createContext, useContext, useSyncExternalStore } from "react";

const EVENT = "sisterpedia:prefs";

function subscribe(onChange: () => void) {
  window.addEventListener(EVENT, onChange);
  window.addEventListener("storage", onChange);
  return () => {
    window.removeEventListener(EVENT, onChange);
    window.removeEventListener("storage", onChange);
  };
}

/** Current value of a stored preference; null on the server and before it was set. */
export function usePref(key: string): string | null {
  return useSyncExternalStore(
    subscribe,
    () => localStorage.getItem(key),
    () => null,
  );
}

export function setPref(key: string, value: string) {
  localStorage.setItem(key, value);
  window.dispatchEvent(new Event(EVENT));
}

export const DEV_KEY = "sisterpedia.dev";

/** Whether technical details (ciphertexts, raw CKKS values, request log) are shown. */
export const DevContext = createContext(false);

export function useDev(): boolean {
  return useContext(DevContext);
}
