import JSZip from "jszip";
import { ShopError } from "../protocol";
import { b64ToBytes, bytesToB64 } from "./base64";
import type { KeyRecord, StoredKeyset } from "./keystore";

const MAX_BUNDLE_BYTES = 16 << 20;
const BUNDLE_FORMAT = "sisterpedia-keys";
const BUNDLE_VERSION = 1;
const BUNDLE_FILES = ["metadata.json", "secret.key", "public.key", "relin.key"] as const;

export function createBundle(record: KeyRecord): Promise<Blob> {
  const metadata = {
    format: BUNDLE_FORMAT,
    version: BUNDLE_VERSION,
    user_id: record.user_id,
    profile: record.keyset.profile,
    created_at: record.created_at,
  };

  const zip = new JSZip();
  zip.file("metadata.json", JSON.stringify(metadata, null, 2));
  zip.file("secret.key", b64ToBytes(record.keyset.sk));
  zip.file("public.key", b64ToBytes(record.keyset.pk));
  zip.file("relin.key", b64ToBytes(record.keyset.rlk));

  return zip.generateAsync({ type: "blob", compression: "STORE" });
}

/**
 * Reads an uploaded bundle into a keyset. The keys themselves are not
 * validated here, loading them into the bridge does that.
 */
export async function parseBundle(file: Blob): Promise<{ keyset: StoredKeyset; createdAt?: string }> {
  if (file.size > MAX_BUNDLE_BYTES) throw new ShopError("invalid_input", "key bundle is larger than 16 MiB");

  const files = await readBundle(file);

  let metadata: { format?: unknown; version?: unknown; profile?: unknown; created_at?: unknown };
  try {
    metadata = JSON.parse(new TextDecoder().decode(files.get("metadata.json")));
  } catch {
    throw new ShopError("keys_corrupt", "metadata.json is not valid JSON");
  }
  if (metadata.format !== BUNDLE_FORMAT || metadata.version !== BUNDLE_VERSION || typeof metadata.profile !== "string") {
    throw new ShopError("keys_corrupt", "metadata.json is not a supported key bundle");
  }

  return {
    keyset: {
      profile: metadata.profile,
      sk: bytesToB64(files.get("secret.key")!),
      pk: bytesToB64(files.get("public.key")!),
      rlk: bytesToB64(files.get("relin.key")!),
    },
    createdAt: typeof metadata.created_at === "string" ? metadata.created_at : undefined,
  };
}

async function readBundle(file: Blob): Promise<Map<string, Uint8Array>> {
  let zip: JSZip;
  try {
    zip = await JSZip.loadAsync(await file.arrayBuffer());
  } catch {
    throw new ShopError("keys_corrupt", "key bundle is not a valid zip archive");
  }

  const entries = Object.values(zip.files);
  if (
    entries.length !== BUNDLE_FILES.length ||
    entries.some((e) => e.dir || !(BUNDLE_FILES as readonly string[]).includes(e.name))
  ) {
    throw new ShopError("keys_corrupt", `key bundle must contain exactly ${BUNDLE_FILES.join(", ")}`);
  }

  const files = new Map<string, Uint8Array>();
  for (const entry of entries) {
    files.set(entry.name, await readEntry(entry, MAX_BUNDLE_BYTES));
  }
  return files;
}

interface StreamableZipObject {
  internalStream(type: "uint8array"): JSZip.JSZipStreamHelper<Uint8Array>;
}

function readEntry(entry: JSZip.JSZipObject, maxBytes: number): Promise<Uint8Array> {
  return new Promise((resolve, reject) => {
    const chunks: Uint8Array[] = [];
    let total = 0;
    const stream = (entry as unknown as StreamableZipObject).internalStream("uint8array");
    stream
      .on("data", (chunk) => {
        total += chunk.length;
        if (total > maxBytes) {
          stream.pause();
          reject(new ShopError("keys_corrupt", `${entry.name} is larger than 16 MiB`));
          return;
        }
        chunks.push(chunk);
      })
      .on("error", () => reject(new ShopError("keys_corrupt", `${entry.name} could not be read`)))
      .on("end", () => {
        const data = new Uint8Array(total);
        let offset = 0;
        for (const c of chunks) {
          data.set(c, offset);
          offset += c.length;
        }
        resolve(data);
      })
      .resume();
  });
}
