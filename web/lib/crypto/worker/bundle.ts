import JSZip from "jszip";
import { ShopError } from "../protocol";
import { b64ToBytes, bytesToB64 } from "./base64";
import type { KeyRecord, StoredKeyset } from "./keystore";

// A p2 bundle (sk, pk, rlk and four full-level galois keys) is about 27 MiB.
const MAX_BUNDLE_BYTES = 48 << 20;
const MAX_BUNDLE_MIB = MAX_BUNDLE_BYTES >> 20;
const BUNDLE_FORMAT = "sisterpedia-keys";
const BUNDLE_VERSION = 2;
const BUNDLE_FILES = ["metadata.json", "secret.key", "public.key", "relin.key"] as const;
const GALOIS_FILE = /^galois-(0|[1-9][0-9]?)\.key$/;

function galoisFile(index: number): string {
  return `galois-${index}.key`;
}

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
  record.keyset.gks.forEach((gk, i) => zip.file(galoisFile(i), b64ToBytes(gk)));

  return zip.generateAsync({ type: "blob", compression: "STORE" });
}

/**
 * Reads an uploaded bundle into a keyset. The keys themselves are not
 * validated here, loading them into the bridge does that.
 */
export async function parseBundle(file: Blob): Promise<{ keyset: StoredKeyset; createdAt?: string }> {
  if (file.size > MAX_BUNDLE_BYTES) throw new ShopError("invalid_input", `key bundle is larger than ${MAX_BUNDLE_MIB} MiB`);

  const { files, galoisCount } = await readBundle(file);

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
      gks: Array.from({ length: galoisCount }, (_, i) => bytesToB64(files.get(galoisFile(i))!)),
    },
    createdAt: typeof metadata.created_at === "string" ? metadata.created_at : undefined,
  };
}

async function readBundle(file: Blob): Promise<{ files: Map<string, Uint8Array>; galoisCount: number }> {
  let zip: JSZip;
  try {
    zip = await JSZip.loadAsync(await file.arrayBuffer());
  } catch {
    throw new ShopError("keys_corrupt", "key bundle is not a valid zip archive");
  }

  const entries = Object.values(zip.files);
  const names = new Set(entries.map((e) => e.name));
  const galoisCount = entries.filter((e) => GALOIS_FILE.test(e.name)).length;
  const expected = [...BUNDLE_FILES, ...Array.from({ length: galoisCount }, (_, i) => galoisFile(i))];
  if (
    galoisCount === 0 ||
    entries.some((e) => e.dir) ||
    entries.length !== expected.length ||
    names.size !== expected.length ||
    expected.some((name) => !names.has(name))
  ) {
    throw new ShopError(
      "keys_corrupt",
      `key bundle must contain exactly ${BUNDLE_FILES.join(", ")} and galois-0.key ... galois-n.key`,
    );
  }

  const files = new Map<string, Uint8Array>();
  for (const entry of entries) {
    files.set(entry.name, await readEntry(entry, MAX_BUNDLE_BYTES));
  }
  return { files, galoisCount };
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
          reject(new ShopError("keys_corrupt", `${entry.name} is larger than ${MAX_BUNDLE_MIB} MiB`));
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
