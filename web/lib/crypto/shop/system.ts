import { DEFAULT_PROFILE, MAX_VALUE, TOLERANCE } from "./config";
import { rpc } from "./rpc";
import type { ShopConfig } from "./types";

/** Starts the crypto worker and loads the WASM bridge. */
export async function init(): Promise<void> {
  await rpc("init");
}

export async function getConfig(): Promise<ShopConfig> {
  const { version } = await rpc("init");
  const profiles = await rpc("profiles");
  return {
    profiles: profiles.map((p) => p.name),
    default_profile: DEFAULT_PROFILE,
    max_value: MAX_VALUE,
    tolerance: TOLERANCE,
    profile_info: profiles,
    bridge_version: version,
  };
}

/** Users that have keys stored in this browser. */
export async function listUsers(): Promise<{ user_id: string; profile: string }[]> {
  return rpc("listUsers");
}
