export interface CatalogProduct {
  product_id: string;
  numeric_id: number;
  name: string;
  base_price: number;
}

export interface CatalogDiscount {
  code: string;
  numeric_id: number;
  percent: number;
  fixed: number;
}

/** Access to the test users' keys, used to emulate homomorphic evaluation. */
export interface FakeServerCrypto {
  encryptScalar(userId: string, x: number): Promise<string>;
  decryptScalar(userId: string, ciphertext: string): Promise<number>;
}

interface Account {
  profile: string;
  publicKey: string;
  relinKey: string;
  encBalance: string;
  transactions: { transaction_id: string; enc_metadata: string; enc_total: string; created_at: string }[];
}

export interface RecordedRequest {
  method: string;
  path: string;
  body: unknown;
}

export const CATALOG = {
  products: [
    { product_id: "P001", numeric_id: 1, name: "Kue Coklat", base_price: 12500 },
    { product_id: "P002", numeric_id: 2, name: "Roti Keju", base_price: 9000 },
    { product_id: "P999", numeric_id: 99, name: "Lemari", base_price: 450000 },
  ] satisfies CatalogProduct[],
  discounts: [
    { code: "DISC10", numeric_id: 1, percent: 0.1, fixed: 0 },
    { code: "FLAT500", numeric_id: 2, percent: 0, fixed: 500 },
    { code: "COMBO", numeric_id: 3, percent: 0.1, fixed: 500 },
  ] satisfies CatalogDiscount[],
};

const ACTIVATE_FIELDS = ["user_id", "profile", "public_key", "relin_key", "enc_balance"];
const TRANSACT_FIELDS = ["product_id", "discount_code", "enc_quantity", "enc_metadata"];

type Handler = (body: Record<string, unknown>) => Promise<[number, unknown]>;

export class FakeServer {
  readonly accounts = new Map<string, Account>();
  readonly requests: RecordedRequest[] = [];
  allowedProfiles = ["p1", "p2"];
  /** When set, every request fails like an unreachable server. */
  unreachable = false;
  /** When set, the next request answers with this instead of being handled. */
  nextResponse: { status: number; body: string } | null = null;

  private txCounter = 0;

  constructor(private readonly crypto: FakeServerCrypto) {}

  /** A fetch implementation backed by this server. */
  readonly fetch = async (input: RequestInfo | URL, init?: RequestInit): Promise<Response> => {
    if (this.unreachable) throw new TypeError("fetch failed");

    const url = new URL(typeof input === "string" || input instanceof URL ? input : input.url);
    const method = (init?.method ?? "GET").toUpperCase();
    const body = init?.body ? JSON.parse(String(init.body)) : undefined;
    this.requests.push({ method, path: url.pathname, body });

    if (this.nextResponse) {
      const { status, body: text } = this.nextResponse;
      this.nextResponse = null;
      return new Response(text, { status });
    }

    const [status, payload] = await this.route(method, url.pathname, body ?? {});
    return Response.json(payload, { status });
  };

  /** Requests that reached the server, optionally filtered by method and path prefix. */
  requestsTo(method: string, pathPrefix: string): RecordedRequest[] {
    return this.requests.filter((r) => r.method === method && r.path.startsWith(pathPrefix));
  }

  private route(method: string, path: string, body: Record<string, unknown>): Promise<[number, unknown]> {
    if (method === "GET" && path === "/catalog") return Promise.resolve([200, CATALOG]);
    if (method === "POST" && path === "/accounts") return this.activate(body);

    const m = path.match(/^\/accounts\/([^/]+)\/(balance|topup|transactions)$/);
    if (m) {
      const userId = decodeURIComponent(m[1]);
      const account = this.accounts.get(userId);
      if (!account) return Promise.resolve(error(404, "account_not_found"));

      const handlers: Record<string, Handler | undefined> = {
        "GET balance": async () => [200, { user_id: userId, enc_balance: account.encBalance }],
        "POST topup": (b) => this.topup(userId, account, b),
        "POST transactions": (b) => this.transact(userId, account, b),
        "GET transactions": async () => [200, { user_id: userId, transactions: account.transactions }],
      };
      const handler = handlers[`${method} ${m[2]}`];
      if (handler) return handler(body);
    }

    return Promise.resolve(error(404, "not_found"));
  }

  private async activate(body: Record<string, unknown>): Promise<[number, unknown]> {
    if (!hasExactly(body, ACTIVATE_FIELDS)) return error(400, "invalid_json");
    const userId = body.user_id as string;
    if (this.accounts.has(userId)) return error(409, "account_exists");
    if (!this.allowedProfiles.includes(body.profile as string)) return error(400, "context_mismatch");

    this.accounts.set(userId, {
      profile: body.profile as string,
      publicKey: body.public_key as string,
      relinKey: body.relin_key as string,
      encBalance: body.enc_balance as string,
      transactions: [],
    });
    return [201, { status: "activated", user_id: userId, enc_balance: body.enc_balance }];
  }

  private async topup(userId: string, account: Account, body: Record<string, unknown>): Promise<[number, unknown]> {
    if (!hasExactly(body, ["enc_amount"])) return error(400, "invalid_json");
    const amount = await this.crypto.decryptScalar(userId, body.enc_amount as string);
    const balance = await this.crypto.decryptScalar(userId, account.encBalance);
    account.encBalance = await this.crypto.encryptScalar(userId, balance + amount);
    return [200, { user_id: userId, enc_balance: account.encBalance }];
  }

  private async transact(userId: string, account: Account, body: Record<string, unknown>): Promise<[number, unknown]> {
    if (!hasExactly(body, TRANSACT_FIELDS, ["discount_code"])) return error(400, "invalid_json");

    const product = CATALOG.products.find((p) => p.product_id === body.product_id);
    if (!product) return error(404, "product_not_found");
    const code = (body.discount_code as string | null | undefined) ?? "NONE";
    const discount =
      code === "NONE" ? { percent: 0, fixed: 0 } : CATALOG.discounts.find((d) => d.code === code);
    if (!discount) return error(404, "discount_not_found");

    // t = (p * q * (1 - d)) - k; c_b' = c_b - c_t
    const quantity = await this.crypto.decryptScalar(userId, body.enc_quantity as string);
    const total = product.base_price * quantity * (1 - discount.percent) - discount.fixed;
    const balance = await this.crypto.decryptScalar(userId, account.encBalance);

    const encTotal = await this.crypto.encryptScalar(userId, total);
    account.encBalance = await this.crypto.encryptScalar(userId, balance - total);

    const transaction = {
      transaction_id: `01TX${String(++this.txCounter).padStart(4, "0")}`,
      enc_metadata: body.enc_metadata as string,
      enc_total: encTotal,
      created_at: new Date(Date.UTC(2026, 11, 2, 10, 0, this.txCounter)).toISOString(),
    };
    account.transactions.push(transaction);

    return [201, { transaction_id: transaction.transaction_id, enc_total: encTotal, enc_balance: account.encBalance }];
  }
}

function error(status: number, code: string): [number, unknown] {
  return [status, { error: code, detail: `fake server: ${code}` }];
}

/** Unknown fields are rejected (400 invalid_json); optional fields may be missing. */
function hasExactly(body: Record<string, unknown>, fields: string[], optional: string[] = []): boolean {
  const keys = Object.keys(body);
  return (
    keys.every((k) => fields.includes(k)) &&
    fields.every((f) => optional.includes(f) || (typeof body[f] === "string" && body[f] !== ""))
  );
}
